package valve

type Diagnostics struct {
	Total     int `json:"total"`
	Open      int `json:"open"`
	Closed    int `json:"closed"`
	Fault     int `json:"fault"`
	Confirmed int `json:"confirmed"`
	Pending   int `json:"pending_confirm"`
}

func Diagnose(m *Manager) Diagnostics {
	snapshot := m.Snapshot()
	out := Diagnostics{Total: len(snapshot)}
	for _, item := range snapshot {
		switch item.Position {
		case StateOpen:
			out.Open++
		case StateFault:
			out.Fault++
		default:
			out.Closed++
		}
		if item.Confirmed {
			out.Confirmed++
		} else {
			out.Pending++
		}
	}
	return out
}
