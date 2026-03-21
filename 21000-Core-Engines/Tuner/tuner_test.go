package tuner_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Tuner"
)

// MockAgency implements boundary.Agency for testing.
type MockAgency struct {
	NameVal string
}

func (m *MockAgency) Name() string { return m.NameVal }
func (m *MockAgency) GenerateDelta(old, new []byte) ([]byte, error) { return nil, nil }
func (m *MockAgency) ApplyDelta(old, delta []byte) ([]byte, error) {
	// Simple append for testing
	return append(old, delta...), nil
}

func TestTuner_Install(t *testing.T) {
	// Setup
	tmpDir := t.TempDir()
	targetPath := filepath.Join(tmpDir, "installed_file.txt")
	gate := tuner.NewSignalingGate()
	tnr := tuner.NewTuner(gate)

	payload := []byte("hello world")

	// Execute
	err := tnr.Install(context.Background(), targetPath, payload)
	if err != nil {
		t.Fatalf("Install failed: %v", err)
	}

	// Verify
	content, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatalf("Failed to read installed file: %v", err)
	}
	if string(content) != string(payload) {
		t.Errorf("Content mismatch. Expected %s, got %s", payload, content)
	}

	// Verify staged file is gone (atomic swap)
	if _, err := os.Stat(targetPath + ".staged"); !os.IsNotExist(err) {
		t.Error("Staged file was not cleaned up")
	}
}

func TestTuner_Patch(t *testing.T) {
	// Setup
	tmpDir := t.TempDir()
	targetPath := filepath.Join(tmpDir, "patch_target.txt")
	gate := tuner.NewSignalingGate()
	tnr := tuner.NewTuner(gate)

	// Register Agency
	agencyName := "Test-Agency"
	tnr.RegisterAgency(&MockAgency{NameVal: agencyName})

	// Create initial file
	initialContent := []byte("initial")
	if err := os.WriteFile(targetPath, initialContent, 0644); err != nil {
		t.Fatalf("Failed to create initial file: %v", err)
	}

	// Execute Patch
	delta := []byte("-patched")
	err := tnr.Patch(context.Background(), targetPath, delta, agencyName)
	if err != nil {
		t.Fatalf("Patch failed: %v", err)
	}

	// Verify
	expected := "initial-patched"
	content, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatalf("Failed to read patched file: %v", err)
	}
	if string(content) != expected {
		t.Errorf("Patched content mismatch. Expected %s, got %s", expected, content)
	}
}

func TestTuner_PatchMissingAgency(t *testing.T) {
	tmpDir := t.TempDir()
	targetPath := filepath.Join(tmpDir, "missing_agency.txt")
	gate := tuner.NewSignalingGate()
	tnr := tuner.NewTuner(gate)

	err := tnr.Patch(context.Background(), targetPath, []byte{}, "Unknown-Agency")
	if err == nil {
		t.Error("Expected error for missing agency, got nil")
	}
}

