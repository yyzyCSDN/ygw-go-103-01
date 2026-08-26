package sip

type Snapshot struct {
	Unit      string `json:"unit"`
	HoldState string `json:"hold_state"`
	Sterile   bool   `json:"sterile"`
}

func (s *Service) Snapshot(unit string) Snapshot {
	return Snapshot{
		Unit:      unit,
		HoldState: s.HoldState(unit),
		Sterile:   s.Sterile(unit),
	}
}

func (s *Service) Units(units []string) []Snapshot {
	out := make([]Snapshot, 0, len(units))
	for _, unit := range units {
		out = append(out, s.Snapshot(unit))
	}
	return out
}
