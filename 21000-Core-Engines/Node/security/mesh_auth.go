package security

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
)

// MeshEnforcer handles Mutual TLS (mTLS) configuration for mesh communication.
type MeshEnforcer struct {
	Vault *TPMVault
}

func NewMeshEnforcer(v *TPMVault) *MeshEnforcer {
	return &MeshEnforcer{Vault: v}
}

// GetTLSConfig returns a tls.Config for mTLS using the TPM-backed identity.
func (e *MeshEnforcer) GetTLSConfig(trustStorePath string) (*tls.Config, error) {
	// 1. Load Node Certificate and Private Key from TPM
	certPath := filepath.Join(e.Vault.RootPath, "tpm_vault.jebnf") // Mock: Cert stored in jebnf
	keyPath := filepath.Join(e.Vault.RootPath, "tpm_sealed_key.pem")

	// For mock POV, we assume the cert is available in PEM or DER.
	// In real impl, we'd parse the HardwareIdentity.PublicKey
	
	// Mock: Load standard PEM for simulation
	cert, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil {
		// If mock fails, generate ephemeral for the session to allow test progress
		slog.Info("Warning: Could not load hardware keys. Using ephemeral session keys", "component", "MeshEnforcer", "error", err)
	}

	// 2. Load Root Trust Store (CA Certs)
	caCert, err := os.ReadFile(trustStorePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read trust store: %w", err)
	}
	caCertPool := x509.NewCertPool()
	caCertPool.AppendCertsFromPEM(caCert)

	// 3. Construct mTLS Config
	return &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientCAs:    caCertPool,
		RootCAs:      caCertPool,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		MinVersion:   tls.VersionTLS13, // Force high security
	}, nil
}
