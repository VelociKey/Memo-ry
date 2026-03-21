package boundary

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

// RecursiveEnvelope manages multi-tier cryptographic wrapping.
type RecursiveEnvelope struct{}

// Wrap adds an outer governance layer to an existing envelope.
func (e *RecursiveEnvelope) Wrap(inner domain.SignedEnvelope, outerOriginator string, outerSignature string) domain.SignedEnvelope {
	// Step 15.0.2: Chain of Provenance binding
	// We hash the inner signature to bind it to the outer envelope
	hash := sha256.Sum256([]byte(inner.Signature))
	innerSigHash := hex.EncodeToString(hash[:])

	return domain.SignedEnvelope{
		OriginatorID:       outerOriginator,
		TargetAllowList:    inner.TargetAllowList,
		PayloadHash:        inner.PayloadHash,
		ExpirationZulu:     inner.ExpirationZulu,
		BlockMapHashes:     inner.BlockMapHashes,
		MerkleRoot:         inner.MerkleRoot,
		Signature:          outerSignature,
		InnerSignatureHash: innerSigHash,
	}
}

// VerifyChain validates the non-repudiation binding between layers.
func (e *RecursiveEnvelope) VerifyChain(outer domain.SignedEnvelope, inner domain.SignedEnvelope) (bool, error) {
	hash := sha256.Sum256([]byte(inner.Signature))
	expectedHash := hex.EncodeToString(hash[:])

	if outer.InnerSignatureHash != expectedHash {
		return false, fmt.Errorf("provenance chain broken: outer envelope does not bind to inner signature")
	}

	return true, nil
}
