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

func TestSterilizeCompleteRequiredBeforeUnload(t *testing.T) {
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
	b := &Batch{ID: "B1", Tank: "tank-a", RecipeName: "standard", State: StateIdle, Executed: map[string]bool{}, StepStates: map[string]string{}}
	registry.Register(b)
	err := flow.Unload("B1")
	if err != ErrNotSterile {
		t.Fatalf("expected ErrNotSterile when sterilize incomplete, got %v", err)
	}
	b, _ = registry.Get("B1")
	if b.State != StateIdle {
		t.Fatalf("batch must not leave idle when unload is blocked, got %s", b.State)
	}
}
