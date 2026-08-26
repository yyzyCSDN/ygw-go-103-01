package cip

type MonitorStatus struct {
	Unit       string            `json:"unit"`
	StepStates map[string]string `json:"step_states"`
	Executed   map[string]bool   `json:"executed"`
	HoldState  string            `json:"hold_state"`
	Sterile    bool              `json:"sterile"`
	Drained    bool              `json:"drained"`
	Local      bool              `json:"local_sampling"`
}

func (c *CIP) MonitorStatus(unit string) MonitorStatus {
	state := c.Unit(unit)
	c.mu.RLock()
	defer c.mu.RUnlock()
	steps := make(map[string]string, len(state.StepStates))
	for key, value := range state.StepStates {
		steps[key] = value
	}
	executed := make(map[string]bool, len(state.Executed))
	for key, value := range state.Executed {
		executed[key] = value
	}
	return MonitorStatus{
		Unit:       unit,
		StepStates: steps,
		Executed:   executed,
		HoldState:  state.HoldState,
		Sterile:    state.Sterile,
		Drained:    state.Drained,
		Local:      state.LocalActive,
	}
}

func (c *CIP) AllStatus(units []string) []MonitorStatus {
	out := make([]MonitorStatus, 0, len(units))
	for _, unit := range units {
		out = append(out, c.MonitorStatus(unit))
	}
	return out
}
