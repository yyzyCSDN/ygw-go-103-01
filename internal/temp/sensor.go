package temp

import (
	"fmt"
	"sync"
	"time"
)

type Sensor struct {
	ID        string
	Target    float64
	Tolerance float64
	Reader    func() (float64, error)
}

type Monitor struct {
	mu           sync.RWMutex
	sensors      map[string]*Sensor
	latest       map[string]float64
	history      map[string][]Sample
	pollInterval time.Duration
	window       int
}

func NewMonitor(pollInterval time.Duration, window int) *Monitor {
	return &Monitor{
		sensors:      make(map[string]*Sensor),
		latest:       make(map[string]float64),
		history:      make(map[string][]Sample),
		pollInterval: pollInterval,
		window:       window,
	}
}

func (m *Monitor) Register(s *Sensor) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sensors[s.ID] = s
}

func (m *Monitor) SetReading(id string, value float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.latest[id] = value
}

func (m *Monitor) Read(id string) (float64, error) {
	m.mu.RLock()
	sensor, ok := m.sensors[id]
	value, has := m.latest[id]
	m.mu.RUnlock()
	if !ok {
		return 0, fmt.Errorf("sensor %s not registered", id)
	}
	if sensor.Reader != nil {
		return sensor.Reader()
	}
	if !has {
		return 0, fmt.Errorf("sensor %s has no reading yet", id)
	}
	return value, nil
}

func (m *Monitor) Tick() {
	m.mu.RLock()
	readers := make(map[string]func() (float64, error), len(m.sensors))
	for id, s := range m.sensors {
		readers[id] = s.Reader
	}
	m.mu.RUnlock()
	for id, reader := range readers {
		if reader == nil {
			continue
		}
		value, err := reader()
		if err == nil {
			m.SetReading(id, value)
			m.Record(id, value)
		}
	}
}
