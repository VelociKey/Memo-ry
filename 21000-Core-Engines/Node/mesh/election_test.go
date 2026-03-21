package mesh

import (
        "context"
        "testing"
        "time"

        "olympus.fleet/00SDLC/OlympusFabric/A2A/transport"
)

func TestSupernodeElection(t *testing.T) {
        nodeID := "node-1"
        e := NewSupernodeElection(nodeID, nil)

        if e.NodeID != nodeID {		t.Errorf("expected NodeID %s, got %s", nodeID, e.NodeID)
	}

	if e.CurrentRole != RoleFollower {
		t.Errorf("expected initial role %s, got %s", RoleFollower, e.CurrentRole)
	}

	if e.GetWANRequestPermission() {
		t.Error("follower should not have WAN permission")
	}

	// Test Heartbeat
	e.HandleHeartbeat("primary-1")
	if e.PrimaryID != "primary-1" {
		t.Errorf("expected PrimaryID primary-1, got %s", e.PrimaryID)
	}
	
	// Handle same heartbeat again
	e.HandleHeartbeat("primary-1")
	if e.PrimaryID != "primary-1" {
		t.Errorf("expected PrimaryID primary-1, got %s", e.PrimaryID)
	}

	// Test Failover - should not failover if not Shadow
	if e.CheckFailover() {
		t.Error("follower should not failover")
	}

	// Promote to Shadow manually for test
	e.mu.Lock()
	e.CurrentRole = RoleShadow
	e.lastHeartbeat = time.Now()
	e.mu.Unlock()

	// Should not failover yet (heartbeat is fresh)
	if e.CheckFailover() {
		t.Error("Shadow should not failover when heartbeat is fresh")
	}

	// Wait for timeout
	time.Sleep(1100 * time.Millisecond)
	if !e.CheckFailover() {
		t.Error("Shadow should have promoted to Primary after timeout")
	}

	if e.CurrentRole != RolePrimary {
		t.Errorf("expected role %s, got %s", RolePrimary, e.CurrentRole)
	}

	if !e.GetWANRequestPermission() {
		t.Error("Primary should have WAN permission")
	}
}

func TestStartElection(t *testing.T) {
    e := NewSupernodeElection("node-1", nil)
    // Currently StartElection only logs, so we just call it to ensure no panic
    ctx := context.Background()
    e.StartElection(ctx)
}

func TestSupernodeElection_BroadcastError(t *testing.T) {
	dialer := &transport.Dialer{TLSConfig: transport.GenerateInsecureClientTLSConfig()}
	e := NewSupernodeElection("node-a", dialer)
	e.Peers = []string{"invalid-addr:9999"}
	e.CurrentRole = RolePrimary

	// This should log errors but not panic
	e.broadcastHeartbeat(context.Background())
	
	// Give some time for the goroutine to run and fail
	time.Sleep(100 * time.Millisecond)
}
