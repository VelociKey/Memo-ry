package mesh

import (
        "log/slog"
        "sync"
        "time"
)

// NodeRole represents the functional role of a MEMO-Node in the global mesh.
type NodeRole string

const (
        RoleEndpoint NodeRole = "Endpoint"
        RoleRelay    NodeRole = "Relay"
        RoleHub      NodeRole = "Hub"
)

// MeshDensityProbe gauges the local environment to inform role evolution.
type MeshDensityProbe struct {
        mu           sync.Mutex
        PeerCount    int
        AvgLatencyMS float64
        BandwidthKB  int
}

func NewMeshDensityProbe() *MeshDensityProbe {
        return &MeshDensityProbe{
                PeerCount:    0,
                AvgLatencyMS: 0,
                BandwidthKB:  0,
        }
}

// UpdateMetrics simulates periodic mesh discovery.
func (p *MeshDensityProbe) UpdateMetrics(peers int, latency float64, bandwidth int) {
        p.mu.Lock()
        defer p.mu.Unlock()
        p.PeerCount = peers
        p.AvgLatencyMS = latency
        p.BandwidthKB = bandwidth
}

// PromotionEngine manages the autonomous evolution of a node's functional role.
type PromotionEngine struct {
        NodeID       string
        CurrentRole  NodeRole
        Probe        *MeshDensityProbe
        mu           sync.Mutex
        lastCheck    time.Time
}

func NewPromotionEngine(nodeID string, initialRole NodeRole, probe *MeshDensityProbe) *PromotionEngine {
        return &PromotionEngine{
                NodeID:      nodeID,
                CurrentRole: initialRole,
                Probe:       probe,
                lastCheck:   time.Now(),
        }
}

// EvaluatePromotion (Step 169.0.2) checks if the node should promote its role.
func (e *PromotionEngine) EvaluatePromotion() (bool, NodeRole) {
        e.mu.Lock()
        defer e.mu.Unlock()

        e.Probe.mu.Lock()
        defer e.Probe.mu.Unlock()

        oldRole := e.CurrentRole
        changed := false

        // Rule: If an Endpoint has >10 peers and bandwidth >100MB/s, promote to Relay.
        if e.CurrentRole == RoleEndpoint && e.Probe.PeerCount > 10 && e.Probe.BandwidthKB > 102400 {
                slog.Info("promoting to RELAY", "component", "PromotionEngine", "nodeID", e.NodeID, "density", e.Probe.PeerCount, "bw", e.Probe.BandwidthKB)
                e.CurrentRole = RoleRelay
                changed = true
        }

        // Rule: If a Relay has >50 peers and ultra-low latency, consider Hub promotion (Simulated).
        if e.CurrentRole == RoleRelay && e.Probe.PeerCount > 50 && e.Probe.AvgLatencyMS < 5 {
                slog.Info("promoting to HUB", "component", "PromotionEngine", "nodeID", e.NodeID, "density", e.Probe.PeerCount, "latency", e.Probe.AvgLatencyMS)
                e.CurrentRole = RoleHub
                changed = true
        }

        // Demotion Rule: If a Relay has <3 peers, demote back to Endpoint to save resources.
        if e.CurrentRole == RoleRelay && e.Probe.PeerCount < 3 {
                slog.Info("demoting to ENDPOINT", "component", "PromotionEngine", "nodeID", e.NodeID, "density", e.Probe.PeerCount)
                e.CurrentRole = RoleEndpoint
                changed = true
        }

        return changed, oldRole
}
func (e *PromotionEngine) GetRole() NodeRole {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.CurrentRole
}
