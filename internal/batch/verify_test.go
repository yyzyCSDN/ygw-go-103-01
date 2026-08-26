package batch

import (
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

func TestRecoveryRebuildsFromLiveBatchState(t *testing.T) {
	bus := event.NewBus()
	valves := valve.NewManager()
	journal := valve.NewJournal()
	tempMon := temp.NewMonitor(5*time.Millisecond, 2)
	rec := record.New("")
	alarms := alarm.NewManager()
	dispatch := alarm.NewDispatcher(alarms, bus)
	cipUnit := cip.New("cip-1", valves, nil, tempMon, rec, dispatch, bus, journal)
	registry := NewRegistry()
	cfg := &config.Config{StepTimeout: 2 * time.Second, StableTolerance: 0.5, StableWindow: 2, PollInterval: 5 * time.Millisecond}
	flow := NewFlow(registry, cipUnit, rec, dispatch, bus, cfg)
	b1 := &Batch{ID: "B1", Tank: "tank-a", RecipeName: "standard", State: StateRunning, Executed: map[string]bool{}, StepStates: map[string]string{}}
	registry.Register(b1)
	flow.CaptureCheckpoint()
	if err := rec.Append("B1", record.Entry{BatchID: "B1", Unit: "tank-a", Step: "batch", State: StateCompleted, Message: "done"}); err != nil {
		t.Fatalf("append record failed: %v", err)
	}
	if err := flow.Recover(); err != nil {
		t.Fatalf("recover failed: %v", err)
	}
	b1, _ = registry.Get("B1")
	if b1.State != StateCompleted {
		t.Fatalf("recovered batch must use live record state, got %s", b1.State)
	}
}
