package catalog

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/codec"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

// FlatFileStore implements the boundary.Storage interface using local .jebnf files.
// It includes a mutex for concurrent telemetry ingestion safety.
type FlatFileStore struct {
	RootPath string
	codec    *codec.JEBNFCodec
	mu       sync.Mutex
}

func NewFlatFileStore(rootPath string) (*FlatFileStore, error) {
	if err := os.MkdirAll(rootPath, 0755); err != nil {
		return nil, err
	}
	return &FlatFileStore{
		RootPath: rootPath,
		codec:    &codec.JEBNFCodec{},
	}, nil
}

// SaveManifest persists a channel manifest to a file.
func (s *FlatFileStore) SaveManifest(ctx context.Context, manifest *domain.ChannelManifest) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := s.codec.Marshal(manifest)
	if err != nil {
		return fmt.Errorf("marshal failed: %w", err)
	}

	path := filepath.Join(s.RootPath, manifest.ID+".jebnf")
	return os.WriteFile(path, data, 0644)
}

// LoadManifest retrieves a channel manifest from a file.
func (s *FlatFileStore) LoadManifest(ctx context.Context, channelID string) (*domain.ChannelManifest, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	path := filepath.Join(s.RootPath, channelID+".jebnf")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read failed: %w", err)
	}

	manifest := &domain.ChannelManifest{}
	if err := s.codec.Unmarshal(data, manifest); err != nil {
		return nil, fmt.Errorf("unmarshal failed: %w", err)
	}

	return manifest, nil
}

// SaveTelemetry appends a telemetry record to the central telemetry.jebnf file.
// This is mutex-protected to handle concurrent endpoint reporting.
func (s *FlatFileStore) SaveTelemetry(ctx context.Context, endpointID string, record map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	telemetryPath := filepath.Join(s.RootPath, "telemetry.jebnf")
	
	// Convert map to domain.TelemetryRecord if possible, but interface uses map.
	// For POV, we marshal the map directly as we did in Phase 1 & 2.
	
	data, err := s.codec.Marshal(record)
	if err != nil {
		return fmt.Errorf("telemetry marshal failed: %w", err)
	}

	f, err := os.OpenFile(telemetryPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("telemetry open failed: %w", err)
	}
	defer f.Close()

	if _, err := f.Write([]byte("\n--- TELEMETRY ---\n")); err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		return err
	}

	return nil
}
