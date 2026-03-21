package governance

import (
	"log/slog"
)

// Pathfinder monitors the local environment to decide on role autonomy.
type Pathfinder struct {
	NodeID      string
	HubVisible  bool
	PeerCount   int
	DiskFreeMB  int64
}

func NewPathfinder(nodeID string) *Pathfinder {
	return &Pathfinder{NodeID: nodeID}
}

// Evaluate performs environmental awareness checks.
func (p *Pathfinder) Evaluate() string {
	slog.Info("Evaluating environment", "component", "Pathfinder", "node_id", p.NodeID)
	slog.Info("Pathfinder environment status", "component", "Pathfinder", "hub_visible", p.HubVisible, "peers", p.PeerCount, "disk_free_mb", p.DiskFreeMB)

	// Step 11.2 Self-Promotion Logic:
	// If many peers are visible but the Hub is gone, and we have space, become a Relay.
	if !p.HubVisible && p.PeerCount > 2 && p.DiskFreeMB > 1024 {
		slog.Error("Hub-Dark cluster detected with high peer density", "component", "Pathfinder")
		slog.Info("Promoting self to TEMPORARY RELAY", "component", "Pathfinder")
		return "Relay"
	}

	return "" // Maintain current roles
}
func (p *Pathfinder) UpdateHeartbeat(hubOnline bool, peers int, disk int64) {
	p.HubVisible = hubOnline
	p.PeerCount = peers
	p.DiskFreeMB = disk
}
