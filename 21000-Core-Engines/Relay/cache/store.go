package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// CASStore manages the Content-Addressable Storage and Index.
type CASStore struct {
	RootPath string
	indexMu  sync.RWMutex
}

func NewCASStore(rootPath string) *CASStore {
	os.MkdirAll(filepath.Join(rootPath, "cas"), 0755)
	os.MkdirAll(filepath.Join(rootPath, "index"), 0755)
	return &CASStore{RootPath: rootPath}
}

// WriteBlob stores the data in the CAS and returns its hash.
func (s *CASStore) WriteBlob(data []byte) (string, error) {
	hash := sha256.Sum256(data)
	hashStr := hex.EncodeToString(hash[:])
	
	path := filepath.Join(s.RootPath, "cas", hashStr)
	
	// Atomic write pattern: Write to temp, then rename
	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return "", err
	}
	
	if err := os.Rename(tmpPath, path); err != nil {
		return "", err
	}
	
	return hashStr, nil
}

// ReadBlob retrieves data from the CAS by hash.
func (s *CASStore) ReadBlob(hash string) ([]byte, error) {
	path := filepath.Join(s.RootPath, "cas", hash)
	return os.ReadFile(path)
}

// UpdateIndex maps a ChannelID/Version to a PayloadHash.
// Format: /cache/index/{ChannelID}/{Version} contains the hash string.
func (s *CASStore) UpdateIndex(channelID, version, hash string) error {
	s.indexMu.Lock()
	defer s.indexMu.Unlock()

	dir := filepath.Join(s.RootPath, "index", channelID)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	path := filepath.Join(dir, version)
	return os.WriteFile(path, []byte(hash), 0644)
}

// ResolveIndex returns the hash for a given ChannelID/Version.
func (s *CASStore) ResolveIndex(channelID, version string) (string, error) {
	s.indexMu.RLock()
	defer s.indexMu.RUnlock()

	path := filepath.Join(s.RootPath, "index", channelID, version)
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// IngestPayload handles the full ingestion flow: Write Blob -> Update Index.
func (s *CASStore) IngestPayload(channelID, version string, payload []byte) error {
	hash, err := s.WriteBlob(payload)
	if err != nil {
		return fmt.Errorf("blob write failed: %w", err)
	}
	
	if err := s.UpdateIndex(channelID, version, hash); err != nil {
		return fmt.Errorf("index update failed: %w", err)
	}
	
	return nil
}
