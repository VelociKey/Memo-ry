package security

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/codec"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

// TPMVault emulates a hardware-bound secure store (TPM NVRAM).
type TPMVault struct {
	RootPath string
	codec    *codec.JEBNFCodec
}

func NewTPMVault(rootPath string) *TPMVault {
	os.MkdirAll(rootPath, 0700) // Restricted access
	return &TPMVault{
		RootPath: rootPath,
		codec:    &codec.JEBNFCodec{},
	}
}

// ProvisionIdentity generates and persists a new hardware identity if one doesn't exist.
func (v *TPMVault) ProvisionIdentity(nodeUUID string) (*domain.HardwareIdentity, error) {
	path := filepath.Join(v.RootPath, "tpm_vault.jebnf")
	
	// Check if already exists
	if _, err := os.Stat(path); err == nil {
		data, _ := os.ReadFile(path)
		id := &domain.HardwareIdentity{}
		v.codec.Unmarshal(data, id)
		return id, nil
	}

	// Generate Mock hardware-bound key
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}

	pubBytes, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		return nil, err
	}
	
	pubPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubBytes,
	})

	id := &domain.HardwareIdentity{
		SVID:      fmt.Sprintf("spiffe://fleet.local/node/%s", nodeUUID),
		PublicKey: string(pubPEM),
		IssuedAt:  time.Now().UTC(),
	}

	data, _ := v.codec.Marshal(id)
	os.WriteFile(path, data, 0600)

	// In a real TPM, the private key never leaves the hardware.
	// For mock purposes, we store it in a separate "sealed" file.
	privBytes := x509.MarshalPKCS1PrivateKey(priv)
	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privBytes,
	})
	os.WriteFile(filepath.Join(v.RootPath, "tpm_sealed_key.pem"), privPEM, 0600)

	return id, nil
}

func (v *TPMVault) GetSVID() (string, error) {
	path := filepath.Join(v.RootPath, "tpm_vault.jebnf")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	id := &domain.HardwareIdentity{}
	v.codec.Unmarshal(data, id)
	return id.SVID, nil
}
