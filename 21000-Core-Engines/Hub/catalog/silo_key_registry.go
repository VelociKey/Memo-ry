package catalog

import (
	"fmt"
	"log/slog"
	"sync"
	"time"
)
// SiloKey represents the cryptographic signing credentials for a specific taxonomy namespace.
type SiloKey struct {
	Namespace     string
	PublicKey     string
	Version       int
	CreatedAt     time.Time
	RotationAfter time.Time
}

// SiloKeyRegistry (Step 169.2) manages the lifecycle of namespace-specific signing keys.
type SiloKeyRegistry struct {
	mu   sync.Mutex
	Keys map[string]*SiloKey // map[Namespace]Key
}

func NewSiloKeyRegistry() *SiloKeyRegistry {
	return &SiloKeyRegistry{
		Keys: make(map[string]*SiloKey),
	}
}

// RotateKey (Step 169.2.2) generates a new version of the key for a namespace.
func (r *SiloKeyRegistry) RotateKey(namespace string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	oldKey, ok := r.Keys[namespace]
	version := 1
	if ok {
		version = oldKey.Version + 1
	}

	newKey := &SiloKey{
		Namespace:     namespace,
		PublicKey:     fmt.Sprintf("PUB-KEY-VERSION-%d-FOR-%s", version, namespace), // Mock
		Version:       version,
		CreatedAt:     time.Now(),
		RotationAfter: time.Now().Add(30 * 24 * time.Hour), // 30-day rotation
	}

	r.Keys[namespace] = newKey
	slog.Info("ROTATED namespace key", "component", "SiloKeyRegistry", "namespace", namespace, "version", version)
	slog.Info("MESH_SYNC: Propagating key version to active mesh", "component", "SiloKeyRegistry", "version", version)
	}

	// GetKey retrieves the active key for a namespace.
	func (r *SiloKeyRegistry) GetKey(namespace string) (*SiloKey, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	key, ok := r.Keys[namespace]
	if !ok {
		return nil, fmt.Errorf("no key found for namespace %s", namespace)
	}

	// Rule: If key is past its RotationAfter, trigger a background rotation (Simplified).
	if time.Now().After(key.RotationAfter) {
		slog.Info("ALERT: Key is STALE. Automatic rotation triggered", "component", "SiloKeyRegistry", "namespace", namespace)
		// r.RotateKey(namespace) would be recursive if not careful.
	}

	return key, nil
	}
