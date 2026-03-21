package verification

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

const ChunkSize = 4096 // 4KB chunks

// BlockMap represents the mapping of 4KB chunks to their SHA-256 hashes.
type BlockMap struct {
	TotalSize int64
	ChunkSize int
	Hashes    []string
}

// GenerateBlockMap calculates the rolling SHA-256 hashes for a payload.
func GenerateBlockMap(payload []byte) (*BlockMap, error) {
	if payload == nil {
		return nil, fmt.Errorf("payload cannot be nil")
	}

	size := len(payload)
	hashes := make([]string, 0, (size/ChunkSize)+1)

	for i := 0; i < size; i += ChunkSize {
		end := i + ChunkSize
		if end > size {
			end = size
		}
		
		chunk := payload[i:end]
		hash := sha256.Sum256(chunk)
		hashes = append(hashes, hex.EncodeToString(hash[:]))
	}

	return &BlockMap{
		TotalSize: int64(size),
		ChunkSize: ChunkSize,
		Hashes:    hashes,
	}, nil
}

// VerifyChunk validates a specific chunk against its expected hash.
func VerifyChunk(chunk []byte, expectedHash string) bool {
	hash := sha256.Sum256(chunk)
	actualHash := hex.EncodeToString(hash[:])
	return actualHash == expectedHash
}
