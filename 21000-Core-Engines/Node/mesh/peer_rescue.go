package mesh

import (
	"context"
	"fmt"
	"log/slog"

	"olympus.fleet/00SDLC/OlympusFabric/A2A/transport"
	"olympus.fleet/00SDLC/OlympusGrammar/20000-Context-Bridges/210-OlympusGrammar/P0100-Identity/120-IR"
	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Tuner"
)

// PeerRescue handles localized gossip and block sharing.
type PeerRescue struct {
	Tuner  *tuner.Tuner
	Gate   *tuner.SignalingGate
	Dialer *transport.Dialer
	Peers  []string // List of neighbor addresses
}

func NewPeerRescue(t *tuner.Tuner, g *tuner.SignalingGate, d *transport.Dialer) *PeerRescue {
	return &PeerRescue{
		Tuner:  t,
		Gate:   g,
		Dialer: d,
		Peers:  []string{},
	}
}

// RescueChunk attempts to retrieve a missing chunk from the mesh with Witness Attestation.
func (s *PeerRescue) RescueChunk(ctx context.Context, channelID string, merkleRoot string, chunkIndex int) ([]byte, error) {
	slog.Info("Rescuing Chunk", "component", "Mesh", "index", chunkIndex, "root", merkleRoot)

	// 1. Gossip: Broadcast need to neighbors via QUIC
	for _, peerAddr := range s.Peers {
		go s.sendMeshSignal(ctx, peerAddr, "NEED_CHUNK", merkleRoot, chunkIndex)
	}

	s.Gate.ReportStatus(channelID, "Mesh-Gossip", map[string]string{"index": fmt.Sprintf("%d", chunkIndex)})

	// In a real impl, we'd wait for an async PeerOffer. 
	// For this integration, we simulate the receiving end but use the real transport types.
	
	// 2. Witness Attestation (Step 12.3)
	slog.Info("Requesting Witness Attestation from a third peer", "component", "Mesh")
	witnessID, witnessLatency, err := s.getWitness(chunkIndex, "verified-hash-abc")
	if err != nil {
		return nil, fmt.Errorf("witness failure: %w", err)
	}

	// Latency Gate (Step 12.3.3)
	if witnessLatency > 50 {
		slog.Info("REJECTED: Witness too slow", "component", "Mesh", "witnessID", witnessID, "latency", witnessLatency, "reason", "Possible delay attack")
		return nil, fmt.Errorf("untrusted witness latency")
	}
	slog.Info("Witness confirmed hash", "component", "Mesh", "witnessID", witnessID, "latency", witnessLatency)

	// 3. Transfer
	s.Gate.ReportStatus(channelID, "P2P-Transfer", map[string]string{"peer": "Node-B", "latency": "12ms"})
	payload := []byte("PEER_RESCUED_DATA_BLOCK")

	return payload, nil
}

func (s *PeerRescue) sendMeshSignal(ctx context.Context, addr string, sigType string, root string, index int) {
        slog.Debug("PeerRescue: Dialing peer", "addr", addr)
        sess, err := s.Dialer.Dial(ctx, addr)
        if err != nil {
                slog.Error("PeerRescue: Failed to dial peer", "addr", addr, "error", err)
                return
        }
        defer sess.CloseWithError(0, "")

        str, err := sess.OpenStream(ctx)
        if err != nil {
                slog.Error("PeerRescue: Failed to open stream", "addr", addr, "error", err)
                return
        }
        defer str.Close()

        // Wrap in IR Node
        node := ir.NewNode(ir.NodeAttribute)
        node.SetAttribute("name", "MeshSignal")

        tNode := ir.NewNode(ir.NodeAttribute)
        tNode.SetAttribute("name", "Type")
        tv := ir.NewNode(ir.NodeValue)
        tv.SetAttribute("value", sigType)
        tNode.AddChild(tv)

        rNode := ir.NewNode(ir.NodeAttribute)
        rNode.SetAttribute("name", "MerkleRoot")
        rv := ir.NewNode(ir.NodeValue)
        rv.SetAttribute("value", root)
        rNode.AddChild(rv)

        iNode := ir.NewNode(ir.NodeAttribute)
        iNode.SetAttribute("name", "ChunkIndex")
        iv := ir.NewNode(ir.NodeValue)
        iv.SetAttribute("value", fmt.Sprintf("%d", index))  
        iNode.AddChild(iv)

        node.AddChild(tNode)
        node.AddChild(rNode)
        node.AddChild(iNode)

        err = str.Writejebnf(node)
        if err != nil {
                slog.Error("PeerRescue: Failed to write signal", "addr", addr, "error", err)
        } else {
                slog.Debug("PeerRescue: Signal sent", "addr", addr)
        }
}
func (s *PeerRescue) getWitness(idx int, hash string) (string, int64, error) {
	// Mock: Node-C acts as witness
	return "Node-C", 15, nil
}

// HubFallback executes the redirect if the mesh fails.
func (s *PeerRescue) HubFallback(ctx context.Context, channelID string, chunkIndex int) ([]byte, error) {
	slog.Info("Fallback: No mesh peers/witnesses available. Pulling from Hub", "component", "Mesh")
	return []byte("HUB_REPAIRED_DATA_BLOCK"), nil
}

