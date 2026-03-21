package tuner_test

import (
	"context"
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Tuner"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/publisher/verification"
)

func TestParallelFetcher_FetchMissingChunks(t *testing.T) {
	gate := tuner.NewSignalingGate()
	pf := &tuner.ParallelFetcher{Gate: gate}
	ctx := context.Background()

	t.Run("FetchingChunks", func(t *testing.T) {
		// Mock 4KB chunks, provide at least 5 chunks to trigger (i == 4) logic
		chunkSize := 4096
		totalChunks := 6
		currentData := make([]byte, totalChunks*chunkSize)
		blockMap := &verification.BlockMap{
			TotalSize: int64(len(currentData)),
			ChunkSize: chunkSize,
			Hashes:    make([]string, totalChunks),
		}
		for i := 0; i < totalChunks; i++ {
			blockMap.Hashes[i] = "fakehash"
		}

		res, err := pf.FetchMissingChunks(ctx, "test/path", currentData, blockMap)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}

		if len(res) != len(currentData) {
			t.Fatalf("expected result size %d, got %d", len(currentData), len(res))
		}
	})

	t.Run("SmallerData", func(t *testing.T) {
		chunkSize := 4096
		totalChunks := 3
		currentData := make([]byte, totalChunks*chunkSize)
		blockMap := &verification.BlockMap{
			TotalSize: int64(len(currentData)),
			ChunkSize: chunkSize,
			Hashes:    make([]string, totalChunks),
		}
		for i := 0; i < totalChunks; i++ {
			blockMap.Hashes[i] = "fakehash"
		}

		_, err := pf.FetchMissingChunks(ctx, "test/path", currentData, blockMap)
		if err != nil {
			t.Fatalf("expected nil error, got %v", err)
		}
	})
}

