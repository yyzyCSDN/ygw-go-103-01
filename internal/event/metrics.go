package event

type Metrics struct {
	Total       int            `json:"total"`
	ByType      map[string]int `json:"by_type"`
	LastType    string         `json:"last_type"`
	BufferLimit int            `json:"buffer_limit"`
}

func (b *Bus) Metrics() Metrics {
	b.mu.RLock()
	defer b.mu.RUnlock()
	byType := make(map[string]int, 8)
	for _, ev := range b.history {
		byType[ev.Type]++
	}
	metrics := Metrics{
		Total:       len(b.history),
		ByType:      byType,
		BufferLimit: 200,
	}
	if len(b.history) > 0 {
		metrics.LastType = b.history[len(b.history)-1].Type
	}
	return metrics
}
