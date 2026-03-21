package main

import (
	"log/slog"
	"context"
	"fmt"
	"os"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/publisher/agencies"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/publisher/core"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/publisher/verification"
)

// MockStorage implements boundary.Storage for POV.
type MockStorage struct {
	manifests map[string]*domain.ChannelManifest
}

func (s *MockStorage) SaveManifest(ctx context.Context, m *domain.ChannelManifest) error {
	s.manifests[m.ID] = m
	return nil
}

func (s *MockStorage) LoadManifest(ctx context.Context, id string) (*domain.ChannelManifest, error) {
	m, ok := s.manifests[id]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	return m, nil
}

func (s *MockStorage) SaveTelemetry(ctx context.Context, eid string, record map[string]string) error {
	return nil
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	fmt.Println("=== Phase 2: Publisher SDK & Pluggability POV ===")

	// 1. Setup Components
	hasher := &verification.TruthHashGenerator{}
	signer, _ := verification.NewMockNotationSigner()
	storage := &MockStorage{manifests: make(map[string]*domain.ChannelManifest)}
	
	publisher := core.NewMemoPublisher(hasher, signer, storage)
	
	textAgency := &agencies.StandardTextAgency{}
	binAgency := &agencies.MockBinaryAgency{}
	
	publisher.RegisterAgency(textAgency)
	publisher.RegisterAgency(binAgency)

	ctx := context.Background()

	// 2. Dual Ingestion & Opaque Verification
	fmt.Println("\n--- Scenario A: Text Ingestion (Standard Text Agency) ---")
	textPayload := []byte("Fleet Wisdom v1\nKnowledge Anchor")
	manifestA, err := publisher.Ingest(ctx, "text-chan", textPayload, "1.0.0")
	if err != nil {
		slog.Info("Ingest error:", "error", err)
		os.Exit(1)
	}
	// Manually set agency for CreateDelta mock
	manifestA.Execution.Agency = textAgency.Name()
	
	slog.Info("Text Manifest - Version: , Hash:", "key1", manifestA.CurrentVersion, "key2", manifestA.ContentHash)
	slog.Info("Signature (Mock Notation):", "key", manifestA.Publisher.Signature[:32] + "...")

	fmt.Println("\n--- Scenario B: Binary Ingestion (Mock Binary Agency) ---")
	binPayload := []byte{0xDE, 0xAD, 0xBE, 0xEF, 0x01, 0x02, 0x03}
	manifestB, err := publisher.Ingest(ctx, "bin-chan", binPayload, "2.0.0")
	if err != nil {
		slog.Info("Ingest error:", "error", err)
		os.Exit(1)
	}
	manifestB.Execution.Agency = binAgency.Name()

	slog.Info("Binary Manifest - Version: , Hash:", "key1", manifestB.CurrentVersion, "key2", manifestB.ContentHash)

	// 3. Variant Diffing
	fmt.Println("\n--- Variant Diffing ---")
	delta, _ := publisher.CreateDelta(ctx, "text-chan", "0.9.0", "1.0.0")
	slog.Info("Generated Delta for text-chan: Required Agency =", "key", delta.RequiredAgency)

	// 4. Lineage Validation
	fmt.Println("\n--- Lineage Validation ---")
	validator := &core.LineageValidator{}
	deltas := []*domain.ReleaseDelta{
		{SourceVersion: "1.0.0", TargetVersion: "1.1.0"},
		{SourceVersion: "1.1.0", TargetVersion: "1.2.0"},
	}
	
	err = validator.ValidateChain("1.0.0", "1.2.0", deltas)
	if err == nil {
		slog.Info("Lineage Chain [1.0.0 -> 1.1.0 -> 1.2.0]: VALID")
	} else {
		slog.Info("Lineage Chain INVALID:", "error", err)
	}

	// 5. Telemetry with Error Taxonomy
	fmt.Println("\n--- Advanced Telemetry (Error Taxonomy) ---")
	failRecord := &domain.TelemetryRecord{
		EndpointID:   "end-999",
		Status:       "FAILURE",
		Category:     "Validation",
		ErrorCode:    "HASH_MISMATCH",
		ErrorMessage: "Deterministic check failed: bitwise mismatch detected.",
	}
	slog.Info("Telemetry Record: [] :", "key1", failRecord.Category, "error2", failRecord.ErrorCode, "error3", failRecord.ErrorMessage)

	fmt.Println("\n=== Phase 2 POV Complete ===")
}
