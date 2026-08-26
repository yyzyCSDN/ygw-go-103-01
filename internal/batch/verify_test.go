package batch

import (
	"sync"
	"testing"

	"pharmacipsip/internal/cip"
)

func TestBatchStateConcurrentNoOverwrite(t *testing.T) {
	registry := NewRegistry()
	registry.Register(&Batch{ID: "A", Tank: "tank-a", RecipeName: "standard", State: StateRunning})
	registry.Register(&Batch{ID: "B", Tank: "tank-b", RecipeName: "standard", State: StateRunning})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			registry.UpdateSteps("A", map[string]string{"rinse": cip.StepCompleted})
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 50; i++ {
			registry.UpdateSteps("B", map[string]string{"rinse": cip.StepRunning})
		}
	}()
	wg.Wait()
	snap := registry.Snapshot()
	if snap["A"]["rinse"] != cip.StepCompleted {
		t.Fatalf("batch A rinse state overwritten, got %q", snap["A"]["rinse"])
	}
	if snap["B"]["rinse"] != cip.StepRunning {
		t.Fatalf("batch B rinse state overwritten, got %q", snap["B"]["rinse"])
	}
}
