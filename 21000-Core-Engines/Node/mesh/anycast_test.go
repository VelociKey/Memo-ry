package mesh

import (
	"testing"
)

func TestAnycastMesh(t *testing.T) {
	nodeID := "node-anycast-1"
	m := NewAnycastMesh(nodeID)

	if m.LocalNodeID != nodeID {
		t.Errorf("expected LocalNodeID %s, got %s", nodeID, m.LocalNodeID)
	}

	// DiscoverPeers currently only logs
	m.DiscoverPeers()
}
