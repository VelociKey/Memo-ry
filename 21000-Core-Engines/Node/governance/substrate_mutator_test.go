package governance_test

import (
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/governance"
)

func TestSubstrateMutator_Lifecycle(t *testing.T) {
	mutator := governance.NewSubstrateMutator()
	graphID := "graph-A"
	code := []byte("wasm-bytecode-dummy")

	// Test SpinUp
	mutator.SpinUp(graphID, code)
	if _, ok := mutator.ActiveGraphs[graphID]; !ok {
		t.Fatal("graph should be active after SpinUp")
	}

	if mutator.ActiveGraphs[graphID].Status != "RUNNING" {
		t.Errorf("got status %s, want RUNNING", mutator.ActiveGraphs[graphID].Status)
	}

	// Test MonitorLoad (coverage)
	mutator.MonitorLoad()

	// Test TearDown
	mutator.TearDown(graphID)
	if _, ok := mutator.ActiveGraphs[graphID]; ok {
		t.Fatal("graph should be inactive after TearDown")
	}

	// Test TearDown non-existent
	mutator.TearDown("unknown-graph") // should not panic
}

