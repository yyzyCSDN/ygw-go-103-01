package record

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

type Entry struct {
	BatchID string `json:"batch_id"`
	Unit    string `json:"unit"`
	Step    string `json:"step"`
	Message string `json:"message"`
	State   string `json:"state"`
}

type Recorder struct {
	mu       sync.Mutex
	dir      string
	openFn   func(name string) (io.WriteCloser, error)
	chains   map[string][]string
	states   map[string]string
	archived map[string]bool
}

func New(dir string) *Recorder {
	return &Recorder{
		dir: dir,
		openFn: func(name string) (io.WriteCloser, error) {
			return os.OpenFile(name, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		},
		chains:   make(map[string][]string),
		states:   make(map[string]string),
		archived: make(map[string]bool),
	}
}

func (r *Recorder) Append(batchID string, entry Entry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if entry.BatchID == "" {
		entry.BatchID = batchID
	}
	line := fmt.Sprintf("%s|%s|%s|%s|%s", entry.BatchID, entry.Unit, entry.Step, entry.State, entry.Message)
	if err := r.writeLine(batchID, line); err != nil {
		return err
	}
	previous := ""
	if chain := r.chains[batchID]; len(chain) > 0 {
		previous = chain[len(chain)-1]
	}
	fingerprint := Fingerprint(previous, line)
	r.chains[batchID] = append(r.chains[batchID], fingerprint)
	r.states[batchID] = entry.State
	return nil
}

func (r *Recorder) writeLine(batchID string, line string) error {
	if r.dir == "" {
		return nil
	}
	path := filepath.Join(r.dir, "batch-"+batchID+".log")
	handle, err := r.openFn(path)
	if err != nil {
		return err
	}
	if _, err := handle.Write([]byte(line + "\n")); err != nil {
		handle.Close()
		return err
	}
	handle.Close()
	return nil
}

func (r *Recorder) Chain(batchID string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, 0, len(r.chains[batchID]))
	out = append(out, r.chains[batchID]...)
	return out
}

func (r *Recorder) LatestState(batchID string) (string, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.states[batchID]
	if !ok {
		return "", false
	}
	return state, true
}

func (r *Recorder) Finalize(batchID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.dir == "" {
		return nil
	}
	path := filepath.Join(r.dir, "batch-"+batchID+".log")
	handle, err := r.openFn(path)
	if err != nil {
		return err
	}
	if _, err := handle.Write([]byte("finalized\n")); err != nil {
		handle.Close()
		return err
	}
	handle.Close()
	return nil
}
