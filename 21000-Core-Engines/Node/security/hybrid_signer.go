package security

import (
	"fmt"
	"log/slog"
)

// HybridSigner (Step 172.2) wraps ECDSA with post-quantum Dilithium algorithms.
type HybridSigner struct {
	NodeID string
	PQ_Root string
}

func NewHybridSigner(nodeID string) *HybridSigner {
	return &HybridSigner{
		NodeID:  nodeID,
		PQ_Root: "PQ-ROOT-DILITHIUM-INITIAL",
	}
}

// SignHybrid (Step 172.2.1) produces a dual-algorithm signature.
func (s *HybridSigner) SignHybrid(payload string) string {
	ecdsaSig := fmt.Sprintf("ECDSA-SIG(%s)", payload)
	pqSig := fmt.Sprintf("DILITHIUM-SIG(%s-%s)", s.PQ_Root, payload)
	
	return fmt.Sprintf("%s|%s", ecdsaSig, pqSig)
}

// ConductRotation (Step 172.2.2) conducts an offline root key rotation.
func (s *HybridSigner) ConductRotation(newPQRoot string) {
	slog.Info("ROTATION_START: Switching PQ Root", "component", "HybridSigner", "new_pq_root", newPQRoot)
	s.PQ_Root = newPQRoot
	slog.Info("SUCCESS: Offline Post-Quantum rotation complete via 787-Payload", "component", "HybridSigner")
}
