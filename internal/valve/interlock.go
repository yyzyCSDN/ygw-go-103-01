package valve

import (
	"fmt"
	"sync"
)

type Interlock struct {
	mu        sync.Mutex
	segmentOf map[string]string
	openIn    map[string]string
}

func NewInterlock() *Interlock {
	return &Interlock{
		segmentOf: make(map[string]string),
		openIn:    make(map[string]string),
	}
}

func (i *Interlock) Bind(valveID string, segment string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	i.segmentOf[valveID] = segment
}

func (i *Interlock) Acquire(valveID string) error {
	i.mu.Lock()
	defer i.mu.Unlock()
	segment := i.segmentOf[valveID]
	if segment == "" {
		return fmt.Errorf("valve %s has no interlock segment", valveID)
	}
	if holder, ok := i.openIn[segment]; ok && holder != valveID {
		return fmt.Errorf("interlock segment %s already held by %s", segment, holder)
	}
	i.openIn[segment] = valveID
	return nil
}

func (i *Interlock) Release(valveID string) {
	i.mu.Lock()
	defer i.mu.Unlock()
	segment := i.segmentOf[valveID]
	if segment == "" {
		return
	}
	if holder, ok := i.openIn[segment]; ok && holder == valveID {
		delete(i.openIn, segment)
	}
}

func (i *Interlock) Segments() map[string]string {
	i.mu.Lock()
	defer i.mu.Unlock()
	out := make(map[string]string, len(i.openIn))
	for segment, valveID := range i.openIn {
		out[segment] = valveID
	}
	return out
}
