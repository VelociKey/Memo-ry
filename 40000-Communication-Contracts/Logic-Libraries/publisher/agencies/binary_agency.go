package agencies

import (
	"bytes"
)

// MockBinaryAgency implements the boundary.Agency interface for opaque binary blobs.
// It serves as a proof of pluggability for non-textual content.
type MockBinaryAgency struct{}

func (a *MockBinaryAgency) Name() string { return "Binary-Stub" }

// GenerateDelta for this mock simply returns the whole new content if it differs.
func (a *MockBinaryAgency) GenerateDelta(oldContent, newContent []byte) ([]byte, error) {
	if bytes.Equal(oldContent, newContent) {
		return []byte{}, nil
	}
	return newContent, nil
}

// ApplyDelta for this mock simply replaces the old content with the delta (full new content).
func (a *MockBinaryAgency) ApplyDelta(oldContent, delta []byte) ([]byte, error) {
	if len(delta) == 0 {
		return oldContent, nil
	}
	return delta, nil
}
