package cip

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"pharmacipsip/internal/alarm"
	"pharmacipsip/internal/event"
	"pharmacipsip/internal/record"
	"pharmacipsip/internal/temp"
	"pharmacipsip/internal/valve"
)

type Phase string

const (
	PhaseRinse  Phase = "rinse"
	PhaseWash   Phase = "wash"
	PhaseAlkali Phase = "alkali"
	PhaseAcid   Phase = "acid"
)

type Step struct {
	Name         string
	Phase        Phase
	ValveID      string
	ValveTarget  valve.State
	TempSensorID string
	TargetTemp   float64
	Tolerance    float64
	DrainAfter   bool
	PumpID       string
}

const (
	StepPending   = "pending"
	StepRunning   = "running"
	StepCompleted = "completed"
	StepFailed    = "failed"
)

const (
	HoldIdle    = "idle"
	HoldHeating = "heating"
	HoldHolding = "holding"
	HoldDone    = "done"
)

type UnitState struct {
	Unit        string
	StepStates  map[string]string
	Executed    map[string]bool
	HoldState   string
	Sterile     bool
	LocalActive bool
	Drained     bool
}

type CIP struct {
	ID          string
	Valves      *valve.Manager
	Interlock   *valve.Interlock
	Temp        *temp.Monitor
	Records     *record.Recorder
	Alarms      *alarm.Dispatcher
	Bus         *event.Bus
	Journal     *valve.Journal
	LevelReader func(unit string) (float64, error)

	mu    sync.RWMutex
	units map[string]*UnitState
}

func New(
	id string,
	valves *valve.Manager,
	interlock *valve.Interlock,
	tempMonitor *temp.Monitor,
	recorder *record.Recorder,
	dispatcher *alarm.Dispatcher,
	bus *event.Bus,
	journal *valve.Journal,
) *CIP {
	return &CIP{
		ID:        id,
		Valves:    valves,
		Interlock: interlock,
		Temp:      tempMonitor,
		Records:   recorder,
		Alarms:    dispatcher,
		Bus:       bus,
		Journal:   journal,
		units:     make(map[string]*UnitState),
	}
}

func (c *CIP) Unit(unit string) *UnitState {
	c.mu.Lock()
	defer c.mu.Unlock()
	state, ok := c.units[unit]
	if !ok {
		state = &UnitState{
			Unit:       unit,
			StepStates: make(map[string]string),
			Executed:   make(map[string]bool),
			HoldState:  HoldIdle,
		}
		c.units[unit] = state
	}
	return state
}

func (c *CIP) switchValve(step Step) error {
	target := step.ValveTarget
	if target == "" {
		target = valve.StateOpen
	}
	if c.Interlock != nil && target == valve.StateOpen {
		if err := c.Interlock.Acquire(step.ValveID); err != nil {
			c.Journal.Record(valve.Action{
				ValveID: step.ValveID,
				Target:  target,
				OK:      false,
				At:      time.Now(),
			})
			return fmt.Errorf("cip valve interlock failed: %w", err)
		}
		defer c.Interlock.Release(step.ValveID)
	}
	err := c.Valves.Switch(step.ValveID, target)
	c.Journal.Record(valve.Action{
		ValveID: step.ValveID,
		Target:  target,
		OK:      err == nil,
		At:      time.Now(),
	})
	if err != nil {
		return fmt.Errorf("cip valve switch failed: %w", err)
	}
	return c.Valves.Confirm(step.ValveID)
}

func (c *CIP) failStep(unit string, stepName string, cause error) {
	state := c.Unit(unit)
	c.mu.Lock()
	state.StepStates[stepName] = StepFailed
	c.mu.Unlock()
	c.Alarms.Dispatch(unit, 500, "step "+stepName+" failed: "+cause.Error())
	c.Bus.Publish(event.TypeStepFailed, event.Event{
		Type:    event.TypeStepFailed,
		Unit:    unit,
		Step:    stepName,
		Message: cause.Error(),
		Code:    500,
	})
}

func (c *CIP) RunStep(ctx context.Context, unit string, step Step, timeout time.Duration) error {
	state := c.Unit(unit)
	c.mu.Lock()
	// 同一段清洗只执行一次：已执行或正在执行时，抖动/重复信号不再触发阀门与泵动作。
	// 失败的段允许重试，故 StepFailed 不在此拦截。
	if state.Executed[step.Name] || state.StepStates[step.Name] == StepRunning || state.StepStates[step.Name] == StepCompleted {
		c.mu.Unlock()
		return nil
	}
	state.StepStates[step.Name] = StepRunning
	c.mu.Unlock()

	c.Bus.Publish(event.TypeStepStarted, event.Event{
		Type: event.TypeStepStarted,
		Unit: unit,
		Step: step.Name,
	})

	if err := c.switchValve(step); err != nil {
		c.failStep(unit, step.Name, err)
		return err
	}

	sensorID := step.TempSensorID
	if sensorID == "" {
		sensorID = "temp-" + unit
	}
	c.Temp.SetReading(sensorID, step.TargetTemp)
	if err := c.Temp.WaitStable(ctx, sensorID, step.TargetTemp, step.Tolerance, timeout); err != nil {
		c.failStep(unit, step.Name, err)
		return err
	}

	if step.DrainAfter {
		if err := c.Drain(ctx, unit, timeout); err != nil {
			c.failStep(unit, step.Name, err)
			return err
		}
	}

	entry := record.Entry{
		BatchID: unit,
		Unit:    unit,
		Step:    step.Name,
		State:   StepCompleted,
		Message: "cleaning step completed",
	}
	if err := c.Records.Append(unit, entry); err != nil {
		c.failStep(unit, step.Name, err)
		return err
	}

	c.mu.Lock()
	state.Executed[step.Name] = true
	state.StepStates[step.Name] = StepCompleted
	state.Drained = true
	c.mu.Unlock()

	c.Bus.Publish(event.TypeStepCompleted, event.Event{
		Type:    event.TypeStepCompleted,
		Unit:    unit,
		Step:    step.Name,
		Message: "cleaning step completed",
	})
	return nil
}

var ErrDrainTimeout = errors.New("drain level confirmation timed out")

func (c *CIP) Drain(ctx context.Context, unit string, timeout time.Duration) error {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	reader := c.LevelReader
	if reader == nil {
		reader = func(string) (float64, error) { return 0, nil }
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return ErrDrainTimeout
		case <-ticker.C:
			level, err := reader(unit)
			if err != nil {
				return err
			}
			if level <= 0.001 {
				c.mu.Lock()
				state := c.Unit(unit)
				state.Drained = true
				c.mu.Unlock()
				return nil
			}
		}
	}
}

var ErrHoldTimeout = errors.New("sterilize hold confirmation timed out")

func (c *CIP) HoldSterilize(ctx context.Context, unit string, target float64, tolerance float64, timeout time.Duration) error {
	state := c.Unit(unit)
	c.mu.Lock()
	state.HoldState = HoldHeating
	c.mu.Unlock()

	sensorID := "temp-" + unit
	c.Temp.SetReading(sensorID, target)
	err := c.Temp.ConfirmHold(ctx, sensorID, target, tolerance, timeout)
	if err != nil {
		c.mu.Lock()
		state.HoldState = HoldIdle
		c.mu.Unlock()
		return fmt.Errorf("%w: %v", ErrHoldTimeout, err)
	}

	c.mu.Lock()
	state.HoldState = HoldHolding
	c.mu.Unlock()

	c.Bus.Publish(event.TypeHoldConfirmed, event.Event{
		Type:    event.TypeHoldConfirmed,
		Unit:    unit,
		Message: fmt.Sprintf("hold stable at %.2f", target),
	})

	c.mu.Lock()
	state.HoldState = HoldDone
	state.Sterile = true
	c.mu.Unlock()

	c.Bus.Publish(event.TypeSterilizeDone, event.Event{
		Type:    event.TypeSterilizeDone,
		Unit:    unit,
		Message: "sterilize completed",
	})
	return nil
}

func (c *CIP) HoldState(unit string) string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	state, ok := c.units[unit]
	if !ok {
		return HoldIdle
	}
	return state.HoldState
}

func (c *CIP) Sterile(unit string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	state, ok := c.units[unit]
	if !ok {
		return false
	}
	return state.Sterile
}

func (c *CIP) ApplyStepStates(unit string, updates map[string]string, validate func(map[string]string) error) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	state := c.Unit(unit)
	next := make(map[string]string, len(state.StepStates))
	for key, value := range state.StepStates {
		next[key] = value
	}
	for key, value := range updates {
		next[key] = value
	}
	if validate != nil {
		if err := validate(next); err != nil {
			return err
		}
	}
	for key, value := range next {
		state.StepStates[key] = value
	}
	return nil
}

func (c *CIP) SetLocal(unit string, active bool) {
	state := c.Unit(unit)
	c.mu.Lock()
	state.LocalActive = active
	c.mu.Unlock()
}

func (c *CIP) LocalActive(unit string) bool {
	state := c.Unit(unit)
	c.mu.RLock()
	defer c.mu.RUnlock()
	return state.LocalActive
}

func (c *CIP) ResetHold(unit string) {
	state := c.Unit(unit)
	c.mu.Lock()
	state.HoldState = HoldIdle
	state.Sterile = false
	c.mu.Unlock()
}
