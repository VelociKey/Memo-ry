package verification

import (
	"fmt"
)

// SparseManifestSegment represents a verified subset of a massive Merkle Tree.
type SparseManifestSegment struct {
	Root       string
	ChunkIndex int
	Proof      []string
	DataHash   string
}

// SparseParser handles high-speed, low-memory manifest verification.
type SparseParser struct {
	HubSignedRoot string
}

func NewSparseParser(root string) *SparseParser {
	return &SparseParser{HubSignedRoot: root}
}

// VerifySegment validates that a specific chunk's existence is cryptographically 
// proven by the provided Merkle path back to the Hub-Signed Root.
func (p *SparseParser) VerifySegment(seg SparseManifestSegment) (bool, error) {
	fmt.Printf("[Sparse] Verifying Segment for Chunk %d...\n", seg.ChunkIndex)
	
	if seg.Root != p.HubSignedRoot {
		return false, fmt.Errorf("root mismatch: segment belongs to different manifest")
	}

	// Step 13.2.3 Verification Gate
	if !VerifyMerkleProof(seg.DataHash, seg.ChunkIndex, seg.Proof, seg.Root) {
		return false, fmt.Errorf("merkle proof invalid: chunk is not part of this signed manifest")
	}

	fmt.Printf("[Sparse] SUCCESS: Segment verified against Hub-Signed Root.\n")
	return true, nil
}
