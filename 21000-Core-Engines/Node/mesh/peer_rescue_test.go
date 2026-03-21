package mesh

import (
        "context"
        "testing"

        tuner "olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Tuner"
)

func TestPeerRescue(t *testing.T) {
        gate := tuner.NewSignalingGate()
        tnr := tuner.NewTuner(gate)
        pr := NewPeerRescue(tnr, gate, nil)
	ctx := context.Background()
	channelID := "chan-1"
	merkleRoot := "root-1"
	chunkIndex := 1

	// Test RescueChunk
	data, err := pr.RescueChunk(ctx, channelID, merkleRoot, chunkIndex)
	if err != nil {
		t.Fatalf("RescueChunk failed: %v", err)
	}

	if string(data) != "PEER_RESCUED_DATA_BLOCK" {
		t.Errorf("unexpected data: %s", string(data))
	}

	// Test HubFallback
	data, err = pr.HubFallback(ctx, channelID, chunkIndex)
	if err != nil {
		t.Fatalf("HubFallback failed: %v", err)
	}

	if string(data) != "HUB_REPAIRED_DATA_BLOCK" {
		t.Errorf("unexpected data: %s", string(data))
	}
}

