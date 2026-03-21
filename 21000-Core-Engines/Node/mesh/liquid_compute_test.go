package mesh

import (
        "context"
        "crypto/sha256"
        "encoding/hex"
        "testing"
        "time"
)
func TestLiquidWorkpool(t *testing.T) {
	wp := NewLiquidWorkpool()
	taskID := "task-1"
	data := []byte("hello world")
	peerID := "peer-1"

	wp.DelegateWork(taskID, data, peerID)

	if _, ok := wp.ActiveTasks[taskID]; !ok {
		t.Fatal("task not found in ActiveTasks")
	}

	// Test CommitWork with correct result
	h := sha256.Sum256(data)
	expectedResult := hex.EncodeToString(h[:])

	if !wp.CommitWork(taskID, expectedResult, peerID) {
		t.Error("CommitWork should have succeeded with correct result")
	}

	if !wp.ActiveTasks[taskID].Verified {
		t.Error("task should be marked as verified")
	}

	// Test CommitWork with incorrect result
	taskID2 := "task-2"
	wp.DelegateWork(taskID2, data, peerID)
	if wp.CommitWork(taskID2, "wrong-result", peerID) {
		t.Error("CommitWork should have failed with incorrect result")
	}

	// Test CommitWork for non-existent task
	if wp.CommitWork("unknown", "result", peerID) {
		t.Error("CommitWork should have failed for unknown task")
	}
}

func TestMeshMemoryRegistry(t *testing.T) {
	r := NewMeshMemoryRegistry()
	key := "key-1"
	data := []byte("data")
	ttl := 1 * time.Hour

	r.BorrowMemory(key, data, ttl)

	if string(r.Storage[key]) != string(data) {
		t.Errorf("expected data %s, got %s", string(data), string(r.Storage[key]))
	}

	if r.Expirations[key].Before(time.Now()) {
		t.Error("expiration should be in the future")
	}
}

func TestGossipLearner(t *testing.T) {
        l := NewGossipLearner(nil)
        region := "us-east"
        threshold := 50 * time.Millisecond
        ctx := context.Background()

        l.GossipThreshold(ctx, region, threshold)

        if l.LatencyThresholds[region] != threshold {		t.Errorf("expected threshold %v, got %v", threshold, l.LatencyThresholds[region])
	}
}
