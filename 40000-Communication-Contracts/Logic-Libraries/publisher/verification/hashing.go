package verification

import (
	"crypto/sha256"
	"encoding/hex"
)

// TruthHashGenerator produces a deterministic SHA-256 hash of the opaque binary payload.
// It explicitly ignores any "canonical text" parsing (CRLF vs LF) and treats
// the input strictly as a raw byte stream.
type TruthHashGenerator struct{}

// Generate calculates the SHA-256 hash of the payload.
func (g *TruthHashGenerator) Generate(payload []byte) string {
	hash := sha256.Sum256(payload)
	return hex.EncodeToString(hash[:])
}
