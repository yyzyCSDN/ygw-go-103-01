package sip

import (
	"context"
	"sync"
	"time"

	"pharmacipsip/internal/batch"
	"pharmacipsip/internal/cip"
)

type Service struct {
	CIP  *cip.CIP
	Flow *batch.Flow

	auditMu *sync.Mutex
	cycles  map[string][]Cycle
}

func NewAudited(c *cip.CIP, flow *batch.Flow) *Service {
	return &Service{CIP: c, Flow: flow, auditMu: &sync.Mutex{}, cycles: make(map[string][]Cycle)}
}

func (s *Service) Sterilize(ctx context.Context, batchID string, target float64, timeout time.Duration) error {
	return s.Flow.Sterilize(ctx, batchID, target, timeout)
}

func (s *Service) HoldState(unit string) string {
	return s.CIP.HoldState(unit)
}

func (s *Service) Sterile(unit string) bool {
	return s.CIP.Sterile(unit)
}

func (s *Service) Reset(unit string) {
	s.CIP.ResetHold(unit)
}
