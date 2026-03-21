package security

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
)

// SiloEncryptor handles per-agency content encryption.
type SiloEncryptor struct {
	Vault *TPMVault
}

func NewSiloEncryptor(v *TPMVault) *SiloEncryptor {
	return &SiloEncryptor{Vault: v}
}

// EncryptForAgency encrypts content using a key bound to the agency's identity.
func (e *SiloEncryptor) EncryptForAgency(agencyID string, content []byte) ([]byte, error) {
	// 1. In a real system, we'd derive or fetch a key from the TPM bound to the agency.
	// For POV, we simulate with a mock key.
	key := []byte("VERY-SECRET-AGENCY-KEY-123456789") // 32 bytes for AES-256
	
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	return gcm.Seal(nonce, nonce, content, nil), nil
}

// DecryptInSandbox decrypts the content. This is called by the Tuner
// just before injecting the bytes into the sandboxed agency.
func (e *SiloEncryptor) DecryptInSandbox(agencyID string, encryptedContent []byte) ([]byte, error) {
	key := []byte("VERY-SECRET-AGENCY-KEY-123456789")
	
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(encryptedContent) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := encryptedContent[:nonceSize], encryptedContent[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}
