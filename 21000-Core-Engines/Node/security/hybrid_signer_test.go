package security_test

import (
	"strings"
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/security"
)

func TestHybridSigner_SignHybrid(t *testing.T) {
	nodeID := "node-1"
	signer := security.NewHybridSigner(nodeID)
	
	payload := "hello-world"
	sig := signer.SignHybrid(payload)
	
	if !strings.Contains(sig, "ECDSA-SIG(hello-world)") {
		t.Errorf("Signature missing ECDSA part: %s", sig)
	}
	
	if !strings.Contains(sig, "DILITHIUM-SIG") {
		t.Errorf("Signature missing DILITHIUM part: %s", sig)
	}
	
	if !strings.Contains(sig, "|") {
		t.Errorf("Signature missing separator: %s", sig)
	}
}

func TestHybridSigner_ConductRotation(t *testing.T) {
	signer := security.NewHybridSigner("node-1")
	newRoot := "NEW-PQ-ROOT-XYZ"
	
	signer.ConductRotation(newRoot)
	
	if signer.PQ_Root != newRoot {
		t.Errorf("Expected PQ_Root to be %s, got %s", newRoot, signer.PQ_Root)
	}
	
	// Ensure signature reflects new root
	payload := "test-rotate"
	sig := signer.SignHybrid(payload)
	if !strings.Contains(sig, newRoot) {
		t.Errorf("Signature missing new PQ root: %s", sig)
	}
}

