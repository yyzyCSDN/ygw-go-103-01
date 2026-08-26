package cip

import "pharmacipsip/internal/valve"

type Recipe struct {
	Name  string
	Steps []Step
}

func StandardRecipe(unit string) Recipe {
	return Recipe{
		Name: "standard",
		Steps: []Step{
			{
				Name:         "rinse",
				Phase:        PhaseRinse,
				ValveID:      "valve-in-" + unit,
				ValveTarget:  valve.StateOpen,
				TempSensorID: "temp-" + unit,
				TargetTemp:   60,
				Tolerance:    0.5,
				PumpID:       "pump-" + unit,
			},
			{
				Name:         "alkali",
				Phase:        PhaseAlkali,
				ValveID:      "valve-in-" + unit,
				ValveTarget:  valve.StateOpen,
				TempSensorID: "temp-" + unit,
				TargetTemp:   75,
				Tolerance:    0.5,
				DrainAfter:   true,
				PumpID:       "pump-" + unit,
			},
			{
				Name:         "acid",
				Phase:        PhaseAcid,
				ValveID:      "valve-in-" + unit,
				ValveTarget:  valve.StateOpen,
				TempSensorID: "temp-" + unit,
				TargetTemp:   70,
				Tolerance:    0.5,
				DrainAfter:   true,
				PumpID:       "pump-" + unit,
			},
			{
				Name:         "wash",
				Phase:        PhaseWash,
				ValveID:      "valve-in-" + unit,
				ValveTarget:  valve.StateOpen,
				TempSensorID: "temp-" + unit,
				TargetTemp:   65,
				Tolerance:    0.5,
				DrainAfter:   true,
				PumpID:       "pump-" + unit,
			},
		},
	}
}

func RecipeFor(name string, unit string) Recipe {
	if name == "" || name == "standard" {
		return StandardRecipe(unit)
	}
	return Recipe{Name: name, Steps: []Step{
		{
			Name:         "rinse",
			Phase:        PhaseRinse,
			ValveID:      "valve-in-" + unit,
			ValveTarget:  valve.StateOpen,
			TempSensorID: "temp-" + unit,
			TargetTemp:   60,
			Tolerance:    0.5,
			PumpID:       "pump-" + unit,
		},
	}}
}
