package alarm

import (
	"sync"
)

type Manager struct {
	mu     sync.RWMutex
	alarms map[string]*Alarm
}

func NewManager() *Manager {
	return &Manager{alarms: make(map[string]*Alarm)}
}

func (m *Manager) Raise(id string, unit string, severity Severity, message string) *Alarm {
	m.mu.Lock()
	defer m.mu.Unlock()
	existing, ok := m.alarms[id]
	if ok {
		existing.Active = true
		existing.Count++
		existing.Message = message
		return existing
	}
	entry := &Alarm{
		ID:       id,
		Unit:     unit,
		Severity: severity,
		Message:  message,
		Active:   true,
		Count:    1,
	}
	m.alarms[id] = entry
	return entry
}

func (m *Manager) Active() []Alarm {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Alarm, 0, len(m.alarms))
	for _, entry := range m.alarms {
		if entry.Active {
			out = append(out, *entry)
		}
	}
	return out
}

func (m *Manager) Count(severity Severity) int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	count := 0
	for _, entry := range m.alarms {
		if entry.Active && entry.Severity == severity {
			count++
		}
	}
	return count
}

func (m *Manager) Evaluate(unit string, code int, message string) Severity {
	if code >= 500 {
		return SeverityFatal
	}
	if code >= 400 {
		return SeverityCritical
	}
	if code >= 300 {
		return SeverityWarning
	}
	return SeverityInfo
}
