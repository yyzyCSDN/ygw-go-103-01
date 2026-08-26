package valve

import (
	"sync"
	"time"
)

type Action struct {
	ValveID string    `json:"valve_id"`
	Target  State     `json:"target"`
	OK      bool      `json:"ok"`
	At      time.Time `json:"at"`
}

type Journal struct {
	mu    sync.Mutex
	items []Action
}

func NewJournal() *Journal {
	return &Journal{}
}

func (j *Journal) Record(action Action) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.items = append(j.items, action)
}

func (j *Journal) Items() []Action {
	j.mu.Lock()
	defer j.mu.Unlock()
	out := make([]Action, len(j.items))
	copy(out, j.items)
	return out
}
