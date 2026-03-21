package core

import (
	"context"
	"fmt"
	"time"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/boundary"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/publisher/verification"
)

// MemoPublisher implements the boundary.Publisher interface.
type MemoPublisher struct {
	agencies []boundary.Agency
	hasher   *verification.TruthHashGenerator
	signer   verification.Signer
	storage  boundary.Storage
}

func NewMemoPublisher(hasher *verification.TruthHashGenerator, signer verification.Signer, storage boundary.Storage) *MemoPublisher {
	return &MemoPublisher{
		hasher:  hasher,
		signer:  signer,
		storage: storage,
	}
}

func (p *MemoPublisher) RegisterAgency(a boundary.Agency) {
	p.agencies = append(p.agencies, a)
}

func (p *MemoPublisher) Ingest(ctx context.Context, channelID string, content []byte, version string) (*domain.ChannelManifest, error) {
	// 1. Generate Opaque Truth Hash
	truthHash := p.hasher.Generate(content)

	// 2. Sign the Hash (Mocked Notation)
	signature, err := p.signer.Sign(truthHash)
	if err != nil {
		return nil, fmt.Errorf("signing failed: %w", err)
	}

	// 3. Load current manifest to update
	manifest, err := p.storage.LoadManifest(ctx, channelID)
	if err != nil {
		// If not found, create new
		manifest = &domain.ChannelManifest{
			ID: channelID,
		}
	}

	// 4. Update manifest state
	manifest.CurrentVersion = version
	manifest.ContentHash = truthHash
	manifest.Publisher = domain.PublisherMetadata{
		Author:        "Sovereign-Publisher-SDK",
		TimeZulu:      time.Now().UTC(),
		Signature:     signature,
		SignatureType: "Mock-Notation-X509",
	}

	// 5. Persist
	if err := p.storage.SaveManifest(ctx, manifest); err != nil {
		return nil, fmt.Errorf("storage failed: %w", err)
	}

	return manifest, nil
}

func (p *MemoPublisher) CreateDelta(ctx context.Context, channelID string, fromVersion, toVersion string) (*domain.ReleaseDelta, error) {
	// In Phase 2, we assume we can fetch the content for these versions.
	// For the POV, we will implement this by finding the appropriate Agency.
	
	manifest, err := p.storage.LoadManifest(ctx, channelID)
	if err != nil {
		return nil, err
	}

	agencyName := manifest.Execution.Agency
	var agency boundary.Agency
	for _, a := range p.agencies {
		if a.Name() == agencyName {
			agency = a
			break
		}
	}

	if agency == nil {
		return nil, fmt.Errorf("agency %s not registered", agencyName)
	}

	// This is a stub for the actual diff generation logic which requires versioned storage.
	// In the verification-loop, we'll bypass this or mock the content retrieval.
	
	return &domain.ReleaseDelta{
		SourceVersion:  fromVersion,
		TargetVersion:  toVersion,
		RequiredAgency: agencyName,
	}, nil
}
