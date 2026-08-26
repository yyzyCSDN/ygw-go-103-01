package event

import "sync"

type Bus struct {
	mu      sync.RWMutex
	subs    map[string][]chan Event
	all     []chan Event
	history []Event
	closed  bool
}

func NewBus() *Bus {
	return &Bus{subs: make(map[string][]chan Event)}
}

func (b *Bus) Subscribe(topic string, size int) <-chan Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan Event, size)
	b.subs[topic] = append(b.subs[topic], ch)
	return ch
}

func (b *Bus) SubscribeAll(size int) <-chan Event {
	b.mu.Lock()
	defer b.mu.Unlock()
	ch := make(chan Event, size)
	b.all = append(b.all, ch)
	return ch
}

func (b *Bus) Publish(topic string, ev Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.closed {
		return
	}
	b.history = append(b.history, ev)
	if len(b.history) > 200 {
		b.history = b.history[len(b.history)-200:]
	}
	for _, ch := range b.subs[topic] {
		select {
		case ch <- ev:
		default:
		}
	}
	for _, ch := range b.all {
		select {
		case ch <- ev:
		default:
		}
	}
}

func (b *Bus) Replay() []Event {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]Event, len(b.history))
	copy(out, b.history)
	return out
}
