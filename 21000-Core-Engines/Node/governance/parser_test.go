package governance_test

import (
	"os"
	"path/filepath"
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/governance"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

func TestParser_Lifecycle(t *testing.T) {
	p := governance.NewParser()
	tempDir := t.TempDir()
	path := filepath.Join(tempDir, "node-gov.jebnf")

	gov := &domain.NodeGovernance{
		NodeID: "test-node",
		Roles:  []string{"Tuner", "Relay"},
	}

	// Test Save
	err := p.SaveToFile(path, gov)
	if err != nil {
		t.Fatalf("failed to save: %v", err)
	}

	// Test Load
	loaded, err := p.LoadFromFile(path)
	if err != nil {
		t.Fatalf("failed to load: %v", err)
	}

	if loaded.NodeID != gov.NodeID {
		t.Errorf("expected NodeID %s, got %s", gov.NodeID, loaded.NodeID)
	}

	// Test Load non-existent
	_, err = p.LoadFromFile("non-existent.jebnf")
	if err == nil {
		t.Error("expected error loading non-existent file")
	}

	// Test Save to invalid path
	invalidSavePath := filepath.Join(tempDir, "non-existent-dir", "file.jebnf")
	err = p.SaveToFile(invalidSavePath, gov)
	if err == nil {
		t.Error("expected error saving to invalid path")
	}

	// Test Load invalid format
	invalidPath := filepath.Join(tempDir, "invalid.jebnf")
	os.WriteFile(invalidPath, []byte("invalid-jebnf-content {"), 0644)
	_, err = p.LoadFromFile(invalidPath)
	if err == nil {
		t.Error("expected error loading invalid format")
	}
}
