package record

import "sort"

type BatchSummary struct {
	BatchID  string `json:"batch_id"`
	Entries  int    `json:"entries"`
	State    string `json:"state"`
	Archived bool   `json:"archived"`
}

func (r *Recorder) Archive(batchID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.chains[batchID]; !ok {
		return false
	}
	r.archived[batchID] = true
	return true
}

func (r *Recorder) List() []BatchSummary {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]BatchSummary, 0, len(r.chains))
	for batchID, chain := range r.chains {
		out = append(out, BatchSummary{
			BatchID:  batchID,
			Entries:  len(chain),
			State:    r.states[batchID],
			Archived: r.archived[batchID],
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].BatchID < out[j].BatchID })
	return out
}

func (r *Recorder) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.chains)
}
