package security_test

import (
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/security"
)

func TestZKSNARKProver_GenerateAndVerify(t *testing.T) {
	nodeID := "node-123"
	prover := security.NewZKSNARKProver(nodeID)

	policyID := "compliance-policy-1"
	metadata := map[string]string{
		"OS":     "Linux",
		"Kernel": "5.15",
	}

	proof, err := prover.GenerateComplianceProof(policyID, metadata)
	if err != nil {
		t.Fatalf("failed to generate proof: %v", err)
	}

	if proof.ProofHash == "" {
		t.Error("expected non-empty ProofHash")
	}

	if proof.PublicInputs["PolicyID"] != policyID {
		t.Errorf("got policyID %s, want %s", proof.PublicInputs["PolicyID"], policyID)
	}

	if proof.PublicInputs["NodeID"] != nodeID {
		t.Errorf("got nodeID %s, want %s", proof.PublicInputs["NodeID"], nodeID)
	}

	if !prover.VerifyComplianceProof(proof) {
		t.Error("failed to verify valid proof")
	}
}

func TestZKSNARKProver_VerifyInvalidProof(t *testing.T) {
	prover := security.NewZKSNARKProver("node-1")
	invalidProof := &security.ZKProof{
		PublicInputs: map[string]string{
			"Witnessed": "FAILURE",
		},
	}

	if prover.VerifyComplianceProof(invalidProof) {
		t.Error("verified invalid proof")
	}
}

