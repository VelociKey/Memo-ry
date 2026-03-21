package verification

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"fmt"
	"math/big"
	"time"
)

// Signer defines the interface for cryptographic signing of payloads.
type Signer interface {
	Sign(payloadHash string) (string, error)
	Verify(payloadHash, signature string) (bool, error)
}

// MockNotationSigner implements a simplified X.509 signing workflow
// that mimics the Notary Project's "Notation" specification without
// requiring the external CLI or heavy dependencies for this phase.
type MockNotationSigner struct {
	privateKey *rsa.PrivateKey
	cert       *x509.Certificate
}

// NewMockNotationSigner generates an ephemeral self-signed X.509 certificate
// for immediate use in the verification loop.
func NewMockNotationSigner() (*MockNotationSigner, error) {
	// Generate Key Pair
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, fmt.Errorf("key generation failed: %w", err)
	}

	// Create Certificate Template
	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization: []string{"MEMO-RY Mock Authority"},
		},
		NotBefore: time.Now(),
		NotAfter:  time.Now().Add(time.Hour * 24),

		KeyUsage:              x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageCodeSigning},
		BasicConstraintsValid: true,
	}

	// Self-Sign
	derBytes, err := x509.CreateCertificate(rand.Reader, &template, &template, &priv.PublicKey, priv)
	if err != nil {
		return nil, fmt.Errorf("cert creation failed: %w", err)
	}

	cert, err := x509.ParseCertificate(derBytes)
	if err != nil {
		return nil, fmt.Errorf("cert parsing failed: %w", err)
	}

	return &MockNotationSigner{
		privateKey: priv,
		cert:       cert,
	}, nil
}

// Sign creates a digital signature of the payload hash using the ephemeral key.
// It returns a hex-encoded signature string.
func (s *MockNotationSigner) Sign(payloadHash string) (string, error) {
	hashed := sha256Sum([]byte(payloadHash))
	// RSASSA-PKCS1-V1_5-SIGN
	signature, err := rsa.SignPKCS1v15(rand.Reader, s.privateKey, crypto.SHA256, hashed)
	if err != nil {
		return "", fmt.Errorf("signing failed: %w", err)
	}

	return hex.EncodeToString(signature), nil
}

// Verify checks the signature against the payload hash using the ephemeral cert.
func (s *MockNotationSigner) Verify(payloadHash, signatureHex string) (bool, error) {
	sigBytes, err := hex.DecodeString(signatureHex)
	if err != nil {
		return false, fmt.Errorf("invalid signature format: %w", err)
	}

	hashed := sha256Sum([]byte(payloadHash))
	err = rsa.VerifyPKCS1v15(s.cert.PublicKey.(*rsa.PublicKey), crypto.SHA256, hashed, sigBytes)
	if err != nil {
		return false, nil // Verification failed (signature invalid)
	}

	return true, nil
}

// Helper: sha256Sum returns the raw bytes of a SHA256 hash
func sha256Sum(data []byte) []byte {
	hash := sha256.Sum256(data)
	return hash[:]
}
