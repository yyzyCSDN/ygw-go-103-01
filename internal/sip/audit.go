package sip

import (
	"context"
	"time"
)

type Cycle struct {
	Unit       string    `json:"unit"`
	StartedAt  time.Time `json:"started_at"`
	FinishedAt time.Time `json:"finished_at"`
	Target     float64   `json:"target"`
	OK         bool      `json:"ok"`
	Error      string    `json:"error,omitempty"`
}

func (s *Service) SterilizeAudited(ctx context.Context, batchID string, target float64, timeout time.Duration) error {
	unit := ""
	if b, ok := s.Flow.Registry.Get(batchID); ok {
		unit = b.Tank
	}
	started := time.Now()
	err := s.Sterilize(ctx, batchID, target, timeout)
	if s.auditMu != nil {
		s.auditMu.Lock()
		cycle := Cycle{
			Unit:       unit,
			StartedAt:  started,
			FinishedAt: time.Now(),
			Target:     target,
			OK:         err == nil,
		}
		if err != nil {
			cycle.Error = err.Error()
		}
		s.cycles[unit] = append(s.cycles[unit], cycle)
		s.auditMu.Unlock()
	}
	return err
}

func (s *Service) Cycles(unit string) []Cycle {
	if s.auditMu == nil {
		return nil
	}
	s.auditMu.Lock()
	defer s.auditMu.Unlock()
	out := make([]Cycle, len(s.cycles[unit]))
	copy(out, s.cycles[unit])
	return out
}
