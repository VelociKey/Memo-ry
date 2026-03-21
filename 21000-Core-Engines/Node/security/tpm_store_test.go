package security_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/security"
)

func TestTPMVault_ProvisionAndGet(t *testing.T) {
	rootPath := t.TempDir()
	vault := security.NewTPMVault(rootPath)

	nodeUUID := "node-789-abc"
	id, err := vault.ProvisionIdentity(nodeUUID)
	if err != nil {
		t.Fatalf("failed to provision identity: %v", err)
	}

	if id == nil {
		t.Fatal("got nil identity")
	}

	if !strings.Contains(id.SVID, nodeUUID) {
		t.Errorf("got SVID %s, want it to contain %s", id.SVID, nodeUUID)
	}

	// Verify persistence
	vault2 := security.NewTPMVault(rootPath)
	id2, err := vault2.ProvisionIdentity(nodeUUID)
	if err != nil {
		t.Fatalf("failed to get existing identity: %v", err)
	}

	if id2.SVID != id.SVID {
		t.Errorf("got SVID %s, want %s", id2.SVID, id.SVID)
	}

	// Test GetSVID
	svid, err := vault2.GetSVID()
	if err != nil {
		t.Fatalf("failed to get SVID: %v", err)
	}

	if svid != id.SVID {
		t.Errorf("got SVID %s, want %s", svid, id.SVID)
	}

	// Verify files exist
	if _, err := os.Stat(filepath.Join(rootPath, "tpm_vault.jebnf")); err != nil {
		t.Errorf("tpm_vault.jebnf not found: %v", err)
	}

	if _, err := os.Stat(filepath.Join(rootPath, "tpm_sealed_key.pem")); err != nil {
		t.Errorf("tpm_sealed_key.pem not found: %v", err)
	}
}

func TestTPMVault_GetSVID_NoIdentity(t *testing.T) {
	vault := security.NewTPMVault(t.TempDir())
	_, err := vault.GetSVID()
	if err == nil {
		t.Error("expected error for non-existent identity, got nil")
	}
}

