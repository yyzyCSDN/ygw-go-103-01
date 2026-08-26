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

func TestDrainTimeoutNotTreatedAsEmpty(t *testing.T) {
	bus := event.NewBus()
	valves := valve.NewManager()
	journal := valve.NewJournal()
	tempMon := temp.NewMonitor(5*time.Millisecond, 2)
	rec := record.New("")
	alarms := alarm.NewManager()
	dispatch := alarm.NewDispatcher(alarms, bus)
	cipUnit := cip.New("cip-1", valves, nil, tempMon, rec, dispatch, bus, journal)
	cipUnit.LevelReader = func(string) (float64, error) { return 5, nil }
	valves.Register(valve.New("valve-in-tank-a"))
	tempMon.Register(&temp.Sensor{ID: "temp-tank-a", Target: 75, Tolerance: 0.5})
	registry := NewRegistry()
	cfg := &config.Config{StepTimeout: 100 * time.Millisecond, StableTolerance: 0.5, StableWindow: 2, PollInterval: 5 * time.Millisecond}
	flow := NewFlow(registry, cipUnit, rec, dispatch, bus, cfg)
	b := &Batch{ID: "B1", Tank: "tank-a", RecipeName: "standard", State: StateIdle, Executed: map[string]bool{}, StepStates: map[string]string{}}
	registry.Register(b)
	ctx := context.Background()
	if err := flow.Advance(ctx, "B1"); err != nil {
		t.Fatalf("rinse step failed: %v", err)
	}
	err := flow.Advance(ctx, "B1")
	if err == nil {
		t.Fatalf("drain timeout must not be treated as drained")
	}
	b, _ = registry.Get("B1")
	if b.Executed["alkali"] {
		t.Fatalf("alkali must not be marked executed when drain timed out")
	}
}
