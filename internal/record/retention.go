package record

func (r *Recorder) Trim(batchID string, keep int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	chain := r.chains[batchID]
	if keep <= 0 {
		keep = 1
	}
	if len(chain) <= keep {
		return 0
	}
	removed := len(chain) - keep
	r.chains[batchID] = append([]string(nil), chain[len(chain)-keep:]...)
	return removed
}

func (r *Recorder) Retention(batchID string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.chains[batchID])
}
