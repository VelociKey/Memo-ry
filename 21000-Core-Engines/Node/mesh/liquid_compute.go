package mesh

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"olympus.fleet/00SDLC/OlympusFabric/A2A/transport"
	"olympus.fleet/00SDLC/OlympusGrammar/20000-Context-Bridges/210-OlympusGrammar/P0100-Identity/120-IR"
)

// WorkFraction represents a piece of a larger computational task distributed to the mesh.
type WorkFraction struct {
	TaskID      string
	Payload     []byte
	Result      string
	ProcessedBy string
	Verified    bool
}

// LiquidWorkpool (Step 171.0) orchestrates distributed computation across nodes.
type LiquidWorkpool struct {
	mu          sync.Mutex
	ActiveTasks map[string]*WorkFraction
	PeerMesh    []string // Known peer node IDs
}

func NewLiquidWorkpool() *LiquidWorkpool {
	return &LiquidWorkpool{
		ActiveTasks: make(map[string]*WorkFraction),
		PeerMesh:    []string{},
	}
}

// DelegateWork (Step 171.0.1) fractions a task and assigns it to a remote peer.
func (w *LiquidWorkpool) DelegateWork(taskID string, data []byte, peerID string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	fraction := &WorkFraction{
		TaskID:  taskID,
		Payload: data,
	}
	w.ActiveTasks[taskID] = fraction

	slog.Info("DELEGATING Task", "component", "LiquidWorkpool", "taskID", taskID, "peerID", peerID, "agent", "Synthesis Agent active")
}

// CommitWork (Step 171.0.3) verifies the remote result before merging it into the local state.
func (w *LiquidWorkpool) CommitWork(taskID string, result string, peerID string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()

	fraction, ok := w.ActiveTasks[taskID]
	if !ok {
		return false
	}

	// ExecutionEquivalence Verification: Recalculate hash of payload (Mock SNARK)
	h := sha256.Sum256(fraction.Payload)
	expected := hex.EncodeToString(h[:])

	if result == expected {
		fraction.Result = result
		fraction.ProcessedBy = peerID
		fraction.Verified = true
		slog.Info("VERIFIED: Result EQUIVALENT", "component", "LiquidWorkpool", "taskID", taskID, "peerID", peerID)
		return true
	}

	slog.Info("REJECTED: Result failed equivalence check", "component", "LiquidWorkpool", "taskID", taskID, "peerID", peerID)
	return false
}

// MeshMemoryRegistry (Step 171.1) manages transient RAM-backed storage sharing.
type MeshMemoryRegistry struct {
	mu          sync.Mutex
	Storage     map[string][]byte
	Expirations map[string]time.Time
}

func NewMeshMemoryRegistry() *MeshMemoryRegistry {
	return &MeshMemoryRegistry{
		Storage:     make(map[string][]byte),
		Expirations: make(map[string]time.Time),
	}
}

// BorrowMemory (Step 171.1.1) allows a node to offload state to this relay.
func (r *MeshMemoryRegistry) BorrowMemory(key string, data []byte, ttl time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.Storage[key] = data
	r.Expirations[key] = time.Now().Add(ttl)
	slog.Info("ALLOCATED bytes", "component", "MeshMemory", "bytes", len(data), "key", key, "ttl", ttl)
}

// GossipLearner (Step 171.2) shares execution anomaly thresholds between peers.
type GossipLearner struct {
	mu                sync.Mutex
	LatencyThresholds map[string]time.Duration // map[RegionID]Threshold
	Dialer            *transport.Dialer
	Peers             []string
}

func NewGossipLearner(d *transport.Dialer) *GossipLearner {
	return &GossipLearner{
		LatencyThresholds: make(map[string]time.Duration),
		Dialer:            d,
		Peers:             []string{},
	}
}

// GossipThreshold (Step 171.2.1) pushes local findings to the peer mesh.
func (l *GossipLearner) GossipThreshold(ctx context.Context, regionID string, threshold time.Duration) {
	l.mu.Lock()
	l.LatencyThresholds[regionID] = threshold
	l.mu.Unlock()

	slog.Info("BROADCAST: Region anomaly threshold updated", "component", "GossipLearner", "regionID", regionID, "threshold", threshold, "method", "peer-training")

	// QUIC Broadcast
	for _, peer := range l.Peers {
	        go func(addr string) {
	                slog.Debug("GossipLearner: Dialing peer", "addr", addr)
	                sess, err := l.Dialer.Dial(ctx, addr)
	                if err != nil {
	                        slog.Error("GossipLearner: Failed to dial peer", "addr", addr, "error", err)
	                        return
	                }
	                defer sess.CloseWithError(0, "")    

	                str, err := sess.OpenStream(ctx)    
	                if err != nil {
	                        slog.Error("GossipLearner: Failed to open stream", "addr", addr, "error", err)
	                        return
	                }
	                defer str.Close()

	                node := ir.NewNode(ir.NodeAttribute)
	                node.SetAttribute("name", "Gossip") 

	                rNode := ir.NewNode(ir.NodeAttribute)
	                rNode.SetAttribute("name", "RegionID")
	                rv := ir.NewNode(ir.NodeValue)      
	                rv.SetAttribute("value", regionID)  
	                rNode.AddChild(rv)

	                tNode := ir.NewNode(ir.NodeAttribute)
	                tNode.SetAttribute("name", "Threshold")
	                tv := ir.NewNode(ir.NodeValue)      
	                tv.SetAttribute("value", fmt.Sprintf("%v", threshold))
	                tNode.AddChild(tv)

	                node.AddChild(rNode)
	                node.AddChild(tNode)

	                err = str.Writejebnf(node)
	                if err != nil {
	                        slog.Error("GossipLearner: Failed to write gossip", "addr", addr, "error", err)
	                } else {
	                        slog.Debug("GossipLearner: Gossip sent", "addr", addr)
	                }
	        }(peer)
	}
	}
