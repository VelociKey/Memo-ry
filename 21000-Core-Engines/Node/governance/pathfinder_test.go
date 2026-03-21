package governance_test

import (
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/governance"
)

func TestPathfinder_Evaluate(t *testing.T) {
	nodeID := "node-xyz"
	p := governance.NewPathfinder(nodeID)

	// Test Case 1: Normal operations (Hub is visible)
	p.UpdateHeartbeat(true, 5, 2048)
	role := p.Evaluate()
	if role != "" {
		t.Errorf("expected no role change when hub is visible, got %s", role)
	}

	// Test Case 2: Hub gone, but not enough peers
	p.UpdateHeartbeat(false, 1, 2048)
	role = p.Evaluate()
	if role != "" {
		t.Errorf("expected no role change with only 1 peer, got %s", role)
	}

	// Test Case 3: Hub gone, enough peers, enough disk space -> Self-Promotion
	p.UpdateHeartbeat(false, 3, 2048)
	role = p.Evaluate()
	if role != "Relay" {
		t.Errorf("expected promotion to Relay, got %s", role)
	}

	// Test Case 4: Hub gone, enough peers, but NO disk space
	p.UpdateHeartbeat(false, 5, 512)
	role = p.Evaluate()
	if role != "" {
		t.Errorf("expected no role change due to low disk, got %s", role)
	}
}

