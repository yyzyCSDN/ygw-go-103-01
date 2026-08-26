package batch

import (
	"errors"
	"testing"
	"time"

	"pharmacipsip/internal/alarm"
	"pharmacipsip/internal/cip"
	"pharmacipsip/internal/event"
	"pharmacipsip/internal/record"
	"pharmacipsip/internal/temp"
	"pharmacipsip/internal/valve"
)

func TestCipStepStateUpdateAtomic(t *testing.T) {
	bus := event.NewBus()
	valves := valve.NewManager()
	journal := valve.NewJournal()
	tempMon := temp.NewMonitor(5*time.Millisecond, 2)
	rec := record.New("")
	alarms := alarm.NewManager()
	dispatch := alarm.NewDispatcher(alarms, bus)
	cipUnit := cip.New("cip-1", valves, nil, tempMon, rec, dispatch, bus, journal)
	state := cipUnit.Unit("tank-a")
	state.StepStates["rinse"] = cip.StepPending
	state.StepStates["alkali"] = cip.StepPending
	state.StepStates["acid"] = cip.StepPending
	validate := func(next map[string]string) error {
		if next["acid"] == cip.StepCompleted {
			return errors.New("acid validation failed")
		}
		return nil
	}
	updates := map[string]string{
		"rinse": cip.StepCompleted,
		"acid":  cip.StepCompleted,
	}
	err := cipUnit.ApplyStepStates("tank-a", updates, validate)
	if err == nil {
		t.Fatalf("expected validation error")
	}
	current := cipUnit.Unit("tank-a")
	if current.StepStates["rinse"] != cip.StepPending {
		t.Fatalf("rinse must not be committed when update fails, got %s", current.StepStates["rinse"])
	}
	if current.StepStates["acid"] != cip.StepPending {
		t.Fatalf("acid must not be committed when update fails, got %s", current.StepStates["acid"])
	}
}
