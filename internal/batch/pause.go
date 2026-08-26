package batch

import (
	"errors"

	"pharmacipsip/internal/event"
)

var ErrNotRunning = errors.New("batch is not running")

func (f *Flow) Pause(id string) error {
	b, ok := f.Registry.Get(id)
	if !ok {
		return ErrBatchNotFound
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.State != StateRunning {
		return ErrNotRunning
	}
	b.State = StatePaused
	f.Bus.Publish(event.TypeBatchPaused, event.Event{
		Type:    event.TypeBatchPaused,
		BatchID: id,
		Unit:    b.Tank,
		Message: "batch paused by operator",
	})
	return nil
}

func (f *Flow) Resume(id string) error {
	b, ok := f.Registry.Get(id)
	if !ok {
		return ErrBatchNotFound
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.State != StatePaused {
		return ErrNotRunning
	}
	b.State = StateRunning
	f.Bus.Publish(event.TypeBatchResumed, event.Event{
		Type:    event.TypeBatchResumed,
		BatchID: id,
		Unit:    b.Tank,
		Message: "batch resumed by operator",
	})
	return nil
}
