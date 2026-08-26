package batch

import (
	"errors"
	"testing"
	"time"

	"pharmacipsip/internal/config"
	"pharmacipsip/internal/event"
	"pharmacipsip/internal/record"
)

// newTestFlow builds a Flow wired to a single registered batch with the given
// sterile flag, without needing a running CIP/temp subsystem.
func newTestFlow(t *testing.T, sterile bool) (*Flow, *Batch) {
	registry := NewRegistry()
	b := &Batch{
		ID:         "B-tank-a",
		Tank:       "tank-a",
		RecipeName: "default",
		State:      StateRunning,
		Sterile:    sterile,
		Executed:    make(map[string]bool),
		StepStates: make(map[string]string),
	}
	registry.Register(b)
	flow := &Flow{
		Registry: registry,
		Records:  record.New(t.TempDir()),
		Bus:      event.NewBus(),
		Cfg:      &config.Config{StableTolerance: 0.5, StepTimeout: time.Second},
	}
	return flow, b
}

// TestUnload_BlockedWhenNotSterile is the core regression: a batch that has not
// completed sterilization must be refused at the unload gate. Before the fix,
// Flow.Unload unconditionally reset state to idle and returned nil, releasing
// contaminated product.
func TestUnload_BlockedWhenNotSterile(t *testing.T) {
	flow, b := newTestFlow(t, false /* not sterilized */)

	if err := flow.Unload(b.ID); !errors.Is(err, ErrNotSterile) {
		t.Fatalf("unload of non-sterile batch: want ErrNotSterile, got %v", err)
	}

	// State must be untouched by a refused unload.
	if b.State != StateRunning {
		t.Fatalf("refused unload mutated state: want %q, got %q", StateRunning, b.State)
	}
	if b.Sterile {
		t.Fatalf("refused unload should not mark batch sterile")
	}
}

// TestUnload_AllowedWhenSterile verifies that once sterilization has succeeded,
// the gate releases the batch.
func TestUnload_AllowedWhenSterile(t *testing.T) {
	flow, b := newTestFlow(t, true /* sterilized */)

	if err := flow.Unload(b.ID); err != nil {
		t.Fatalf("unload of sterile batch: want nil, got %v", err)
	}
	if b.State != StateIdle {
		t.Fatalf("post-unload state: want %q, got %q", StateIdle, b.State)
	}
}

// TestUnload_ResetsSterileFlag guards the per-cycle interlock: a successful
// unload must clear the sterile flag so the gate stays closed for the next
// cycle. Without this, one successful sterilization would permanently prop the
// gate open for all subsequent batches in the same tank.
func TestUnload_ResetsSterileFlag(t *testing.T) {
	flow, b := newTestFlow(t, true)

	if err := flow.Unload(b.ID); err != nil {
		t.Fatalf("first unload: %v", err)
	}
	if b.Sterile {
		t.Fatal("sterile flag must reset after unload so the next cycle re-locks the gate")
	}

	// Second unload in the same cycle must now be blocked until sterilization
	// is performed again.
	if err := flow.Unload(b.ID); !errors.Is(err, ErrNotSterile) {
		t.Fatalf("second unload after reset: want ErrNotSterile, got %v", err)
	}
}

// TestCanUnload_DoesNotMutate pins down that the read path used by the status
// indicator is non-destructive. Before the fix, Gate.Blocked called the mutating
// Flow.Unload on every poll, which silently performed the unload as a side
// effect of rendering the status page and also always reported "not blocked".
func TestCanUnload_DoesNotMutate(t *testing.T) {
	flow, b := newTestFlow(t, false)

	// Poll the gate many times, mimicking status/SSE refresh cadence.
	for i := 0; i < 25; i++ {
		if err := flow.CanUnload(b.ID); !errors.Is(err, ErrNotSterile) {
			t.Fatalf("poll %d: want ErrNotSterile, got %v", i, err)
		}
	}

	if b.State != StateRunning {
		t.Fatalf("CanUnload must not mutate state: want %q, got %q", StateRunning, b.State)
	}
	if b.Sterile {
		t.Fatalf("CanUnload must not mark the batch sterile")
	}
}

// TestCanUnload_UnknownBatch ensures the gate rejects unknown batches rather
// than silently treating them as releasable.
func TestCanUnload_UnknownBatch(t *testing.T) {
	flow, _ := newTestFlow(t, true)

	if err := flow.CanUnload("does-not-exist"); !errors.Is(err, ErrBatchNotFound) {
		t.Fatalf("unknown batch: want ErrBatchNotFound, got %v", err)
	}
}
