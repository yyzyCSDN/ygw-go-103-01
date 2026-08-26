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

func TestValveSwitchFailureNotShownAsSuccess(t *testing.T) {
	bus := event.NewBus()
	valves := valve.NewManager()
	journal := valve.NewJournal()
	tempMon := temp.NewMonitor(5*time.Millisecond, 2)
	rec := record.New("")
	alarms := alarm.NewManager()
	dispatch := alarm.NewDispatcher(alarms, bus)
	cipUnit := cip.New("cip-1", valves, nil, tempMon, rec, dispatch, bus, journal)
	valves.Register(&valve.Valve{ID: "valve-in-tank-a", Position: valve.StateClosed, Blocked: true})
	tempMon.Register(&temp.Sensor{ID: "temp-tank-a", Target: 60, Tolerance: 0.5})
	registry := NewRegistry()
	cfg := &config.Config{StepTimeout: 2 * time.Second, StableTolerance: 0.5, StableWindow: 2, PollInterval: 5 * time.Millisecond}
	flow := NewFlow(registry, cipUnit, rec, dispatch, bus, cfg)
	b := &Batch{ID: "B1", Tank: "tank-a", RecipeName: "standard", State: StateIdle, Executed: map[string]bool{}, StepStates: map[string]string{}}
	registry.Register(b)
	err := flow.Advance(context.Background(), "B1")
	if err == nil {
		t.Fatalf("expected valve switch failure error, got nil")
	}
	if b.Executed["rinse"] {
		t.Fatalf("step must not be marked executed when valve switch failed")
	}
	if snap := registry.Snapshot(); snap["B1"]["rinse"] == cip.StepCompleted {
		t.Fatalf("step must not be recorded completed when valve switch failed")
	}
	v, ok := valves.Get("valve-in-tank-a")
	if !ok {
		t.Fatalf("valve missing")
	}
	if v.Position != valve.StateClosed {
		t.Fatalf("valve must stay closed after failed switch, got %s", v.Position)
	}
}
