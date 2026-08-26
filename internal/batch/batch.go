package batch

import (
	"context"
	"errors"
	"sync"
	"time"

	"pharmacipsip/internal/alarm"
	"pharmacipsip/internal/cip"
	"pharmacipsip/internal/config"
	"pharmacipsip/internal/event"
	"pharmacipsip/internal/record"
)

const (
	StateIdle      = "idle"
	StateRunning   = "running"
	StatePaused    = "paused"
	StateCompleted = "completed"
)

var (
	ErrBatchNotFound = errors.New("batch not found")
	ErrLocalSampling = errors.New("local sampling active, auto flow paused")
	ErrNotSterile    = errors.New("sterilize must complete before unload")
)

type Batch struct {
	ID          string
	Tank        string
	RecipeName  string
	State       string
	LocalActive bool
	Sterile     bool
	Executed    map[string]bool
	StepStates  map[string]string

	mu sync.RWMutex
}

type Registry struct {
	mu      sync.RWMutex
	batches map[string]*Batch
	states  map[string]map[string]string
}

func NewRegistry() *Registry {
	return &Registry{
		batches: make(map[string]*Batch),
		states:  make(map[string]map[string]string),
	}
}

func (r *Registry) Register(b *Batch) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.batches[b.ID] = b
	r.states[b.ID] = make(map[string]string)
}

func (r *Registry) Get(id string) (*Batch, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.batches[id]
	return b, ok
}

func (r *Registry) UpdateSteps(id string, updates map[string]string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	states := r.states[id]
	if states == nil {
		states = make(map[string]string)
		r.states[id] = states
	}
	for key, value := range updates {
		states[key] = value
	}
}

func (r *Registry) Snapshot() map[string]map[string]string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make(map[string]map[string]string, len(r.states))
	for id, states := range r.states {
		copied := make(map[string]string, len(states))
		for key, value := range states {
			copied[key] = value
		}
		out[id] = copied
	}
	return out
}

type Flow struct {
	Registry   *Registry
	CIP        *cip.CIP
	Records    *record.Recorder
	Alarms     *alarm.Dispatcher
	Bus        *event.Bus
	Cfg        *config.Config
	checkpoint map[string]string
}

func NewFlow(
	registry *Registry,
	cipUnit *cip.CIP,
	records *record.Recorder,
	alarms *alarm.Dispatcher,
	bus *event.Bus,
	cfg *config.Config,
) *Flow {
	return &Flow{
		Registry:   registry,
		CIP:        cipUnit,
		Records:    records,
		Alarms:     alarms,
		Bus:        bus,
		Cfg:        cfg,
		checkpoint: make(map[string]string),
	}
}

func (f *Flow) CaptureCheckpoint() {
	f.Registry.mu.RLock()
	defer f.Registry.mu.RUnlock()
	cp := make(map[string]string, len(f.Registry.batches))
	for id, b := range f.Registry.batches {
		b.mu.RLock()
		cp[id] = b.State
		b.mu.RUnlock()
	}
	f.checkpoint = cp
}

func (f *Flow) Advance(ctx context.Context, id string) error {
	b, ok := f.Registry.Get(id)
	if !ok {
		return ErrBatchNotFound
	}
	if f.CIP.LocalActive(b.Tank) {
		f.Bus.Publish(event.TypeLocalSampling, event.Event{
			Type:    event.TypeLocalSampling,
			BatchID: id,
			Unit:    b.Tank,
			Message: "auto flow paused for local sampling",
		})
		return ErrLocalSampling
	}
	recipe := cip.RecipeFor(b.RecipeName, b.Tank)
	for _, step := range recipe.Steps {
		b.mu.RLock()
		executed := b.Executed[step.Name]
		b.mu.RUnlock()
		if executed {
			continue
		}
		b.mu.Lock()
		b.State = StateRunning
		b.mu.Unlock()
		if err := f.CIP.RunStep(ctx, b.Tank, step, f.Cfg.StepTimeout); err != nil {
			return err
		}
		f.markStepDone(b, step.Name)
		f.Registry.UpdateSteps(id, map[string]string{step.Name: cip.StepCompleted})
		return nil
	}
	return f.Complete(id)
}

func (f *Flow) markStepDone(b *Batch, stepName string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.Executed == nil {
		b.Executed = make(map[string]bool)
	}
	if b.StepStates == nil {
		b.StepStates = make(map[string]string)
	}
	b.Executed[stepName] = true
	b.StepStates[stepName] = cip.StepCompleted
}

func (f *Flow) SetLocal(id string, active bool) error {
	b, ok := f.Registry.Get(id)
	if !ok {
		return ErrBatchNotFound
	}
	b.mu.Lock()
	b.LocalActive = active
	b.mu.Unlock()
	f.CIP.SetLocal(b.Tank, active)
	f.Bus.Publish(event.TypeLocalSampling, event.Event{
		Type:    event.TypeLocalSampling,
		BatchID: id,
		Unit:    b.Tank,
		Message: "local sampling state changed",
	})
	return nil
}

func (f *Flow) Sterilize(ctx context.Context, id string, target float64, timeout time.Duration) error {
	b, ok := f.Registry.Get(id)
	if !ok {
		return ErrBatchNotFound
	}
	if err := f.CIP.HoldSterilize(ctx, b.Tank, target, f.Cfg.StableTolerance, timeout); err != nil {
		b.mu.Lock()
		b.State = StatePaused
		b.mu.Unlock()
		return err
	}
	b.mu.Lock()
	b.State = StateRunning
	b.Sterile = true
	b.mu.Unlock()
	return nil
}

// CanUnload reports whether the unload gate would release batch id, without
// mutating any state. It is the non-destructive counterpart to Unload and is
// safe to call from read paths (e.g. status polling).
func (f *Flow) CanUnload(id string) error {
	b, ok := f.Registry.Get(id)
	if !ok {
		return ErrBatchNotFound
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	if !b.Sterile {
		return ErrNotSterile
	}
	return nil
}

func (f *Flow) Unload(id string) error {
	b, ok := f.Registry.Get(id)
	if !ok {
		return ErrBatchNotFound
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.Sterile {
		return ErrNotSterile
	}
	b.State = StateIdle
	// 出罐即开罐，无菌状态不再成立；复位后下一周期必须重新灭菌才能再次出罐，
	// 避免一次灭菌成功后同罐后续批次绕过门禁。
	b.Sterile = false
	return nil
}

func (f *Flow) Complete(id string) error {
	b, ok := f.Registry.Get(id)
	if !ok {
		return ErrBatchNotFound
	}
	b.mu.Lock()
	b.State = StateCompleted
	b.mu.Unlock()
	entry := record.Entry{
		BatchID: id,
		Unit:    b.Tank,
		Step:    "batch",
		State:   StateCompleted,
		Message: "batch completed",
	}
	if err := f.Records.Append(id, entry); err != nil {
		return err
	}
	if err := f.Records.Finalize(id); err != nil {
		return err
	}
	f.Bus.Publish(event.TypeBatchCompleted, event.Event{
		Type:    event.TypeBatchCompleted,
		BatchID: id,
		Unit:    b.Tank,
		Message: "batch completed",
	})
	return nil
}

func (f *Flow) CompletePhase(id string, updates map[string]string, validate func(map[string]string) error) error {
	b, ok := f.Registry.Get(id)
	if !ok {
		return ErrBatchNotFound
	}
	if err := f.CIP.ApplyStepStates(b.Tank, updates, validate); err != nil {
		return err
	}
	f.Registry.UpdateSteps(id, updates)
	for step := range updates {
		f.markStepDone(b, step)
	}
	return nil
}

func (f *Flow) Recover() error {
	for id := range f.Registry.Snapshot() {
		state, ok := f.Records.LatestState(id)
		if !ok {
			continue
		}
		b, ok := f.Registry.Get(id)
		if !ok {
			continue
		}
		b.mu.Lock()
		b.State = state
		if state == StateCompleted {
			b.Sterile = true
		}
		b.mu.Unlock()
		f.Bus.Publish(event.TypeRecovered, event.Event{
			Type:    event.TypeRecovered,
			BatchID: id,
			Message: "state recovered from record",
		})
	}
	return nil
}

func (f *Flow) Status(id string) map[string]any {
	b, ok := f.Registry.Get(id)
	if !ok {
		return nil
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	return map[string]any{
		"id":          b.ID,
		"tank":        b.Tank,
		"recipe":      b.RecipeName,
		"state":       b.State,
		"local":       b.LocalActive,
		"sterile":     b.Sterile,
		"executed":    b.Executed,
		"step_states": b.StepStates,
	}
}
