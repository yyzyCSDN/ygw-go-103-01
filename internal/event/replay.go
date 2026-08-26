package event

func (b *Bus) CountByType(eventType string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	count := 0
	for _, ev := range b.history {
		if ev.Type == eventType {
			count++
		}
	}
	return count
}
