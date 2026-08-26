package temp

type Trend int

const (
	TrendFlat Trend = iota
	TrendRising
	TrendFalling
	TrendUnknown
)

func (t Trend) String() string {
	switch t {
	case TrendFlat:
		return "flat"
	case TrendRising:
		return "rising"
	case TrendFalling:
		return "falling"
	default:
		return "unknown"
	}
}

func (m *Monitor) Trend(id string, tolerance float64) Trend {
	samples := m.History(id)
	if len(samples) < 3 {
		return TrendUnknown
	}
	first := samples[len(samples)-3].Value
	mid := samples[len(samples)-2].Value
	last := samples[len(samples)-1].Value
	if absDelta(first, mid) <= tolerance && absDelta(mid, last) <= tolerance {
		return TrendFlat
	}
	if last > mid && mid >= first {
		return TrendRising
	}
	if last < mid && mid <= first {
		return TrendFalling
	}
	return TrendUnknown
}

func absDelta(a float64, b float64) float64 {
	if a > b {
		return a - b
	}
	return b - a
}
