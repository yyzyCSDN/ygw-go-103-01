package valve

import "sync"

type Snapshot struct {
	ID        string `json:"id"`
	Position  State  `json:"position"`
	Confirmed bool   `json:"confirmed"`
	Actions   int    `json:"actions"`
}

type SwitchError struct {
	ID       string
	Position State
}

func (e *SwitchError) Error() string {
	return "valve " + e.ID + " is blocked at " + string(e.Position)
}

type Manager struct {
	mu     sync.RWMutex
	valves map[string]*Valve
}

func NewManager() *Manager {
	return &Manager{valves: make(map[string]*Valve)}
}

func (m *Manager) Register(v *Valve) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.valves[v.ID] = v
}

func (m *Manager) Get(id string) (*Valve, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	v, ok := m.valves[id]
	return v, ok
}

func (m *Manager) Switch(id string, target State) error {
	m.mu.RLock()
	v, ok := m.valves[id]
	m.mu.RUnlock()
	if !ok {
		return &UnknownValveError{ID: id}
	}
	return v.Switch(target)
}

func (m *Manager) Confirm(id string) error {
	m.mu.RLock()
	v, ok := m.valves[id]
	m.mu.RUnlock()
	if !ok {
		return &UnknownValveError{ID: id}
	}
	return v.Confirm()
}

func (m *Manager) MarkBlocked(id string, blocked bool) error {
	m.mu.RLock()
	v, ok := m.valves[id]
	m.mu.RUnlock()
	if !ok {
		return &UnknownValveError{ID: id}
	}
	v.Blocked = blocked
	if blocked {
		v.Position = StateFault
	}
	return nil
}

func (m *Manager) Snapshot() map[string]Snapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make(map[string]Snapshot, len(m.valves))
	for id, v := range m.valves {
		out[id] = v.Snapshot()
	}
	return out
}

type UnknownValveError struct {
	ID string
}

func (e *UnknownValveError) Error() string {
	return "unknown valve " + e.ID
}
