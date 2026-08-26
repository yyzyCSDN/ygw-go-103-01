package main

import (
	"pharmacipsip/internal/batch"
	"pharmacipsip/internal/cip"
	"pharmacipsip/internal/temp"
	"pharmacipsip/internal/valve"
)

func registerEquipment(valves *valve.Manager, interlock *valve.Interlock, tempMonitor *temp.Monitor, cipUnit *cip.CIP, registry *batch.Registry) {
	for _, unit := range []string{"tank-a", "tank-b", "tank-c"} {
		valves.Register(valve.New("valve-in-" + unit))
		valves.Register(valve.New("valve-drain-" + unit))
		valves.Register(valve.New("valve-steam-" + unit))
		valves.Register(valve.New("valve-sample-" + unit))
		interlock.Bind("valve-in-"+unit, "inlet")
		interlock.Bind("valve-drain-"+unit, "drain")
		interlock.Bind("valve-steam-"+unit, "steam")
		interlock.Bind("valve-sample-"+unit, "sample")
		tempMonitor.Register(&temp.Sensor{
			ID:        "temp-" + unit,
			Target:    121,
			Tolerance: 0.5,
		})
		tempMonitor.SetReading("temp-"+unit, 25)
		tempMonitor.Register(&temp.Sensor{
			ID:        "level-" + unit,
			Target:    0,
			Tolerance: 0.001,
			Reader: func() (float64, error) {
				return 0, nil
			},
		})
		cipUnit.SetLocal(unit, false)
		registry.Register(&batch.Batch{
			ID:         "B-" + unit,
			Tank:       unit,
			RecipeName: "standard",
			State:      batch.StateIdle,
			Executed:   make(map[string]bool),
			StepStates: make(map[string]string),
		})
	}
}
