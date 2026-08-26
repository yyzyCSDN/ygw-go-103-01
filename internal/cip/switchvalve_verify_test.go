package cip

import (
	"context"
	"testing"
	"time"

	"pharmacipsip/internal/alarm"
	"pharmacipsip/internal/event"
	"pharmacipsip/internal/record"
	"pharmacipsip/internal/temp"
	"pharmacipsip/internal/valve"
)

// Reproduces the reported CIP defect: a blocked inlet valve must not be
// reported as switched, the step must fail, and the operator must be able
// to re-issue the switch after the block is cleared.
func TestSwitchValveFailureNotReportedAsOK(t *testing.T) {
	valves := valve.NewManager()
	journal := valve.NewJournal()
	v := valve.New("valve-in-tank-a")
	valves.Register(v)
	interlock := valve.NewInterlock()
	interlock.Bind("valve-in-tank-a", "inlet")
	alarms := alarm.NewDispatcher(alarm.NewManager(), event.NewBus())
	bus := event.NewBus()
	tmp := temp.NewMonitor(10*time.Millisecond, 3)
	tmp.Register(&temp.Sensor{ID: "temp-tank-a", Target: 60, Tolerance: 0.5})
	rec := record.New(t.TempDir())
	c := New("cip-test", valves, interlock, tmp, rec, alarms, bus, journal)

	v.Blocked = true // valve mechanically blocked — Switch must refuse

	step := Step{
		Name: "rinse", ValveID: "valve-in-tank-a", ValveTarget: valve.StateOpen,
		TempSensorID: "temp-tank-a", TargetTemp: 60, Tolerance: 0.5,
	}
	err := c.RunStep(context.Background(), "tank-a", step, 100*time.Millisecond)
	if err == nil {
		t.Fatal("expected RunStep to fail when valve is blocked")
	}

	// Journal / UI must reflect the real failed action, not "switched".
	items := journal.Items()
	if len(items) != 1 || items[0].OK {
		t.Fatalf("journal should record a failed action (OK=false), got %+v", items)
	}

	st := c.Unit("tank-a")
	if st.StepStates["rinse"] != StepFailed {
		t.Fatalf("step should be marked failed, got %q", st.StepStates["rinse"])
	}
	if st.Executed["rinse"] {
		t.Fatal("step must NOT be marked executed so it can be re-issued")
	}

	// After clearing the block, re-issuing must succeed.
	v.Blocked = false
	tmp.SetReading("temp-tank-a", 60)
	tmp.Record("temp-tank-a", 60)
	if err := c.RunStep(context.Background(), "tank-a", step, 200*time.Millisecond); err != nil {
		t.Fatalf("retry after clearing block should succeed, got %v", err)
	}
	if !c.Unit("tank-a").Executed["rinse"] {
		t.Fatal("step should be executed after a successful retry")
	}
}
