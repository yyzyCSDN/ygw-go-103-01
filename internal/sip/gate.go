package sip

import "pharmacipsip/internal/batch"

type Gate struct {
	Flow *batch.Flow
}

func NewGate(flow *batch.Flow) *Gate {
	return &Gate{Flow: flow}
}

func (g *Gate) Unload(batchID string) error {
	return g.Flow.Unload(batchID)
}

func (g *Gate) Blocked(batchID string) bool {
	return g.Flow.Unload(batchID) != nil
}
