package temp

import "time"

type Sample struct {
	Value float64   `json:"value"`
	At    time.Time `json:"at"`
}

func (m *Monitor) Record(id string, value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry := m.history[id]
	entry = append(entry, Sample{Value: value, At: time.Now()})
	if len(entry) > 120 {
		entry = entry[len(entry)-120:]
	}
	m.history[id] = entry
}

func (m *Monitor) History(id string) []Sample {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Sample, len(m.history[id]))
	copy(out, m.history[id])
	return out
}

func (m *Monitor) Average(id string, span int) (float64, bool) {
	samples := m.History(id)
	if len(samples) == 0 {
		return 0, false
	}
	if span <= 0 || span > len(samples) {
		span = len(samples)
	}
	window := samples[len(samples)-span:]
	sum := 0.0
	for _, sample := range window {
		sum += sample.Value
	}
	return sum / float64(len(window)), true
}

func (m *Monitor) Delta(id string) (float64, bool) {
	samples := m.History(id)
	if len(samples) < 2 {
		return 0, false
	}
	latest := samples[len(samples)-1].Value
	previous := samples[len(samples)-2].Value
	return latest - previous, true
}

func (m *Monitor) MaxDeviation(id string, target float64) (float64, bool) {
	samples := m.History(id)
	if len(samples) == 0 {
		return 0, false
	}
	maxDelta := 0.0
	for _, sample := range samples {
		delta := sample.Value - target
		if delta < 0 {
			delta = -delta
		}
		if delta > maxDelta {
			maxDelta = delta
		}
	}
	return maxDelta, true
}
