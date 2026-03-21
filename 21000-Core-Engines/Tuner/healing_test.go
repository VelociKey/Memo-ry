package tuner_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Tuner"
)

func TestDriftDetector(t *testing.T) {
	tempDir := t.TempDir()
	testFile := filepath.Join(tempDir, "test.bin")
	content := []byte("hello world")
	err := os.WriteFile(testFile, content, 0644)
	if err != nil {
		t.Fatal(err)
	}

	hash := sha256.Sum256(content)
	correctHash := hex.EncodeToString(hash[:])
	wrongHash := "wronghash"

	gate := tuner.NewSignalingGate()
	detector := &tuner.DriftDetector{Gate: gate}

	t.Run("NoDrift", func(t *testing.T) {
		drift, err := detector.DetectDrift(testFile, correctHash)
		if err != nil {
			t.Errorf("DetectDrift failed: %v", err)
		}
		if drift {
			t.Error("Detected drift where there was none")
		}
	})

	t.Run("DriftDetected", func(t *testing.T) {
		drift, err := detector.DetectDrift(testFile, wrongHash)
		if err != nil {
			t.Errorf("DetectDrift failed: %v", err)
		}
		if !drift {
			t.Error("Failed to detect drift")
		}
	})

	t.Run("FileNotFound", func(t *testing.T) {
		_, err := detector.DetectDrift(filepath.Join(tempDir, "nonexistent"), correctHash)
		if err == nil {
			t.Error("Expected error for nonexistent file, got nil")
		}
	})
}

func TestSurgicalHealer(t *testing.T) {
	tempDir := t.TempDir()
	targetPath := filepath.Join(tempDir, "healed.bin")
	repairPayload := []byte("repaired content")

	gate := tuner.NewSignalingGate()
	tun := tuner.NewTuner(gate)
	healer := &tuner.SurgicalHealer{Tuner: tun}

	err := healer.Heal(context.Background(), targetPath, repairPayload)
	if err != nil {
		t.Errorf("Heal failed: %v", err)
	}

	// Verify the file was installed
	data, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(repairPayload) {
		t.Errorf("Healed content mismatch. Got %s, want %s", string(data), string(repairPayload))
	}
}

