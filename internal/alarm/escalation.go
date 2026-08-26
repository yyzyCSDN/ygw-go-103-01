package alarm

func (m *Manager) Escalate(id string) Severity {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.alarms[id]
	if !ok {
		return SeverityInfo
	}
	if entry.Count >= 3 && entry.Severity < SeverityFatal {
		entry.Severity = SeverityFatal
	} else if entry.Count >= 2 && entry.Severity < SeverityCritical {
		entry.Severity = SeverityCritical
	}
	return entry.Severity
}

func (m *Manager) ResolveAll(unit string) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	count := 0
	for _, entry := range m.alarms {
		if entry.Unit == unit && entry.Active {
			entry.Active = false
			count++
		}
	}
	return count
}

func (m *Manager) Summary() map[Severity]int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := map[Severity]int{}
	for _, entry := range m.alarms {
		if entry.Active {
			out[entry.Severity]++
		}
	}
	return out
}
