package temp

import (
	"context"
	"fmt"
	"time"
)

type TimeoutError struct {
	SensorID string
	Target   float64
}

func (e *TimeoutError) Error() string {
	return "sensor " + e.SensorID + " never reached " + fmt.Sprintf("%.2f", e.Target)
}

func (m *Monitor) WaitStable(ctx context.Context, id string, target float64, tolerance float64, timeout time.Duration) error {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	interval := m.pollInterval
	if interval <= 0 {
		interval = 200 * time.Millisecond
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	stable := 0
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return &TimeoutError{SensorID: id, Target: target}
		case <-ticker.C:
			value, err := m.Read(id)
			if err != nil {
				return err
			}
			delta := value - target
			if delta < 0 {
				delta = -delta
			}
			if delta <= tolerance {
				stable++
				window := m.window
				if window <= 0 {
					window = 3
				}
				if stable >= window {
					return nil
				}
			} else {
				stable = 0
			}
		}
	}
}

func (m *Monitor) ConfirmHold(ctx context.Context, id string, target float64, tolerance float64, timeout time.Duration) error {
	return m.WaitStable(ctx, id, target, tolerance, timeout)
}
