package security_test

import (
	"os"
	"path/filepath"
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/security"
)

func TestMeshEnforcer_GetTLSConfig(t *testing.T) {
	tmpDir := t.TempDir()
	vault := security.NewTPMVault(tmpDir)

	// Provision identity so the files exist
	_, err := vault.ProvisionIdentity("node-456")
	if err != nil {
		t.Fatalf("failed to provision identity: %v", err)
	}

	// Create a dummy trust store (CA Cert)
	// In POV, MeshEnforcer doesn't strictly validate the cert format if TLS load fails, 
	// it just logs a warning and uses ephemeral keys if needed.
	// But it does ReadFile on trustStorePath.
	trustStorePath := filepath.Join(tmpDir, "ca.pem")
	err = os.WriteFile(trustStorePath, []byte("-----BEGIN CERTIFICATE-----\ndummy\n-----END CERTIFICATE-----"), 0644)
	if err != nil {
		t.Fatalf("failed to write dummy ca: %v", err)
	}

	enforcer := security.NewMeshEnforcer(vault)
	tlsConfig, err := enforcer.GetTLSConfig(trustStorePath)
	if err != nil {
		t.Fatalf("failed to get TLS config: %v", err)
	}

	if tlsConfig == nil {
		t.Fatal("got nil tlsConfig")
	}

	if tlsConfig.MinVersion != 0x0304 { // tls.VersionTLS13
		t.Errorf("got MinVersion %x, want %x", tlsConfig.MinVersion, 0x0304)
	}
}

func TestMeshEnforcer_GetTLSConfig_NoTrustStore(t *testing.T) {
	vault := security.NewTPMVault(t.TempDir())
	enforcer := security.NewMeshEnforcer(vault)

	_, err := enforcer.GetTLSConfig("non-existent-path")
	if err == nil {
		t.Error("expected error for non-existent trust store, got nil")
	}
}

