package boundary_test

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/boundary"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

func TestRecursiveEnvelope_ChainVerification(t *testing.T) {
	re := boundary.RecursiveEnvelope{}

	// 1. Create Inner Envelope
	innerSig := "signature_inner_123"
	inner := domain.SignedEnvelope{
		OriginatorID: "Node-A",
		Signature:    innerSig,
		PayloadHash:  "hash_payload_abc",
	}

	// 2. Wrap it
	outerOriginator := "Hub-Core"
	outerSig := "signature_outer_456"
	outer := re.Wrap(inner, outerOriginator, outerSig)

	// 3. Verify Outer Properties
	if outer.OriginatorID != outerOriginator {
		t.Errorf("Expected OriginatorID %s, got %s", outerOriginator, outer.OriginatorID)
	}
	if outer.PayloadHash != inner.PayloadHash {
		t.Errorf("PayloadHash mismatch")
	}

	// 4. Verify Chain Binding
	valid, err := re.VerifyChain(outer, inner)
	if err != nil {
		t.Fatalf("VerifyChain returned error: %v", err)
	}
	if !valid {
		t.Error("VerifyChain returned false for valid chain")
	}

	// 5. Verify Manual Hash
	expectedHashBytes := sha256.Sum256([]byte(innerSig))
	expectedHash := hex.EncodeToString(expectedHashBytes[:])
	if outer.InnerSignatureHash != expectedHash {
		t.Errorf("InnerSignatureHash mismatch. Expected %s, got %s", expectedHash, outer.InnerSignatureHash)
	}
}

func TestRecursiveEnvelope_BrokenChain(t *testing.T) {
	re := boundary.RecursiveEnvelope{}

	inner := domain.SignedEnvelope{Signature: "sig_original"}
	outer := re.Wrap(inner, "Hub", "sig_outer")

	// Tamper with inner signature
	tamperedInner := inner
	tamperedInner.Signature = "sig_tampered"

	valid, err := re.VerifyChain(outer, tamperedInner)
	if valid {
		t.Error("VerifyChain should have failed for tampered inner signature")
	}
	if err == nil {
		t.Error("VerifyChain should have returned error for broken chain")
	}
}
