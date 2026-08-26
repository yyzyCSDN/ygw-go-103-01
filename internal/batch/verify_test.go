package batch

import (
	"context"
	"testing"
	"time"

	"pharmacipsip/internal/alarm"
	"pharmacipsip/internal/cip"
	"pharmacipsip/internal/config"
	"pharmacipsip/internal/event"
	"pharmacipsip/internal/record"
	"pharmacipsip/internal/temp"
	"pharmacipsip/internal/valve"
)

func TestDuplicateCipStepIgnored(t *testing.T) {
	bus := event.NewBus()
	valves := valve.NewManager()
	journal := valve.NewJournal()
	tempMon := temp.NewMonitor(5*time.Millisecond, 2)
	rec := record.New("")
	alarms := alarm.NewManager()
	dispatch := alarm.NewDispatcher(alarms, bus)
	cipUnit := cip.New("cip-1", valves, nil, tempMon, rec, dispatch, bus, journal)
	valves.Register(valve.New("valve-in-tank-a"))
	tempMon.Register(&temp.Sensor{ID: "temp-tank-a", Target: 60, Tolerance: 0.5})
	registry := NewRegistry()
	cfg := &config.Config{StepTimeout: 2 * time.Second, StableTolerance: 0.5, StableWindow: 2, PollInterval: 5 * time.Millisecond}
	flow := NewFlow(registry, cipUnit, rec, dispatch, bus, cfg)
	b := &Batch{ID: "B1", Tank: "tank-a", RecipeName: "single", State: StateIdle, Executed: map[string]bool{}, StepStates: map[string]string{}}
	registry.Register(b)
	ctx := context.Background()
	if err := flow.Advance(ctx, "B1"); err != nil {
		t.Fatalf("first advance failed: %v", err)
	}
	if err := flow.Advance(ctx, "B1"); err != nil {
		t.Fatalf("second advance failed: %v", err)
	}
	opens := 0
	for _, action := range journal.Items() {
		if action.ValveID == "valve-in-tank-a" && action.Target == valve.StateOpen && action.OK {
			opens++
		}
	}
	if opens != 1 {
		t.Fatalf("duplicate step signal must not re-execute, got %d valve opens", opens)
	}
	b, _ = registry.Get("B1")
	if b.State != StateCompleted {
		t.Fatalf("single-step batch must complete after two advance calls, got %s", b.State)
	}
}
