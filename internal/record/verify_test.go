package record

import (
	"io"
	"testing"
)

type countingCloser struct {
	onClose func()
}

func (c *countingCloser) Write(p []byte) (int, error) {
	return len(p), nil
}

func (c *countingCloser) Close() error {
	if c.onClose != nil {
		c.onClose()
	}
	return nil
}

func TestRecordHandleReleasedAfterWrite(t *testing.T) {
	opens := 0
	closes := 0
	opener := func(name string) (io.WriteCloser, error) {
		opens++
		return &countingCloser{onClose: func() { closes++ }}, nil
	}
	r := &Recorder{
		dir:      "records",
		openFn:   opener,
		chains:   make(map[string][]string),
		states:   make(map[string]string),
		archived: make(map[string]bool),
	}
	for i := 0; i < 3; i++ {
		err := r.Append("B1", Entry{BatchID: "B1", Unit: "tank-a", Step: "rinse", State: "completed"})
		if err != nil {
			t.Fatalf("append failed: %v", err)
		}
	}
	if opens != 3 {
		t.Fatalf("expected 3 file opens, got %d", opens)
	}
	if closes != 3 {
		t.Fatalf("record handle must be released after each write, got %d closes", closes)
	}
}
