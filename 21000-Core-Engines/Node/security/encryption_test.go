package security_test

import (
	"bytes"
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/security"
)

func TestSiloEncryptor_EncryptDecrypt(t *testing.T) {
	// Create a temporary directory for TPMVault if needed, 
	// although SiloEncryptor uses a hardcoded key for the POV.
	vault := security.NewTPMVault(t.TempDir())
	encryptor := security.NewSiloEncryptor(vault)

	agencyID := "test-agency"
	originalContent := []byte("secret payload content")

	encrypted, err := encryptor.EncryptForAgency(agencyID, originalContent)
	if err != nil {
		t.Fatalf("failed to encrypt: %v", err)
	}

	if bytes.Equal(encrypted, originalContent) {
		t.Fatal("encrypted content should not be equal to original")
	}

	decrypted, err := encryptor.DecryptInSandbox(agencyID, encrypted)
	if err != nil {
		t.Fatalf("failed to decrypt: %v", err)
	}

	if !bytes.Equal(decrypted, originalContent) {
		t.Errorf("decrypted content = %s, want %s", decrypted, originalContent)
	}
}

func TestSiloEncryptor_DecryptShortCiphertext(t *testing.T) {
	vault := security.NewTPMVault(t.TempDir())
	encryptor := security.NewSiloEncryptor(vault)

	_, err := encryptor.DecryptInSandbox("test-agency", []byte("too-short"))
	if err == nil {
		t.Error("expected error for short ciphertext, got nil")
	}
}

