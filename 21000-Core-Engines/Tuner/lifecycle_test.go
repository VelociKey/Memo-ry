package tuner_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Tuner"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

func TestLifecycleManager(t *testing.T) {
	gate := tuner.NewSignalingGate()
	tun := tuner.NewTuner(gate)
	mgr := &tuner.LifecycleManager{Tuner: tun}

	t.Run("PreFlightSimulation_Success", func(t *testing.T) {
		tempDir := t.TempDir()
		targetPath := filepath.Join(tempDir, "test.bin")
		payload := []byte("TEST_PAYLOAD")

		valid, err := mgr.PreFlightSimulation(context.Background(), targetPath, payload, domain.ProbeConfig{})
		if err != nil {
			t.Errorf("PreFlightSimulation failed: %v", err)
		}
		if !valid {
			t.Error("expected valid=true")
		}
		// Shadow file should be cleaned up
		if _, err := os.Stat(targetPath + ".shadow"); err == nil {
			t.Error("shadow file was not cleaned up")
		}
	})

	t.Run("PreFlightSimulation_Failure", func(t *testing.T) {
		tempDir := t.TempDir()
		targetPath := filepath.Join(tempDir, "test.bin")
		payload := []byte("TEST_PAYLOAD")
		probeConfig := domain.ProbeConfig{
			ProbeAgency: "TestAgency",
			ProbeArgs:   map[string]string{"fail-sim": "true"},
		}

		valid, err := mgr.PreFlightSimulation(context.Background(), targetPath, payload, probeConfig)
		if err == nil {
			t.Error("expected error from simulation probe")
		}
		if valid {
			t.Error("expected valid=false")
		}
	})

	t.Run("ScheduledActivate_Success", func(t *testing.T) {
		tempDir := t.TempDir()
		targetPath := filepath.Join(tempDir, "test.bin")
		payload := []byte("TEST_PAYLOAD")
		manifest := domain.ChannelManifest{
			ActivationTime: time.Now().Add(-time.Hour), // Already passed
		}

		err := mgr.ScheduledActivate(context.Background(), targetPath, payload, manifest)
		if err != nil {
			t.Errorf("ScheduledActivate failed: %v", err)
		}

		data, err := os.ReadFile(targetPath)
		if err != nil {
			t.Fatalf("failed to read target file: %v", err)
		}
		if string(data) != string(payload) {
			t.Errorf("expected %s, got %s", payload, data)
		}
	})

	t.Run("ScheduledActivate_FailBack", func(t *testing.T) {
		tempDir := t.TempDir()
		targetPath := filepath.Join(tempDir, "test.bin")
		oldPayload := []byte("OLD_PAYLOAD")
		os.WriteFile(targetPath, oldPayload, 0644)

		poisonPayload := []byte("POISON")
		manifest := domain.ChannelManifest{
			ActivationTime: time.Now(),
		}

		err := mgr.ScheduledActivate(context.Background(), targetPath, poisonPayload, manifest)
		if err == nil {
			t.Error("expected error from poison payload")
		}

		// Should have rolled back to OLD_PAYLOAD
		data, err := os.ReadFile(targetPath)
		if err != nil {
			t.Fatalf("failed to read target file after fail-back: %v", err)
		}
		if string(data) != string(oldPayload) {
			t.Errorf("expected rolled back content %s, got %s", oldPayload, data)
		}

		// .staged.failed should exist
		if _, err := os.Stat(targetPath + ".staged.failed"); err != nil {
			t.Error("expected .staged.failed to exist")
		}
	})
}

