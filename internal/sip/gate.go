package sip

import "pharmacipsip/internal/batch"

type Gate struct {
	Flow *batch.Flow
}

func NewGate(flow *batch.Flow) *Gate {
	return &Gate{Flow: flow}
}

// Unload releases batchID from the tank. It is the only mutating entry point:
// it enforces the sterilization interlock (ErrNotSterile) and, on success,
// resets the per-batch sterile flag so the gate stays closed for the next
// cycle until sterilization is performed again.
func (g *Gate) Unload(batchID string) error {
	return g.Flow.Unload(batchID)
}

// Blocked reports whether the unload gate would reject batchID. It must be a
// pure read: the status path polls it on every refresh and every SSE tick, so
// calling the mutating Unload here would (a) silently perform the unload as a
// side effect of polling and (b) always return false once a batch exists,
// making the interlock indicator permanently lie. Use the non-destructive
// CanUnload predicate instead.
func (g *Gate) Blocked(batchID string) bool {
	return g.Flow.CanUnload(batchID) != nil
}
