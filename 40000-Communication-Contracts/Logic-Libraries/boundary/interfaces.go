package boundary

import (
	"context"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

// Publisher defines the boundary for ingestion and diff generation.
type Publisher interface {
	// Ingest accepts a new version of content and generates necessary diffs.
	Ingest(ctx context.Context, channelID string, content []byte, version string) (*domain.ChannelManifest, error)
	
	// CreateDelta generates a diff between two versions.
	CreateDelta(ctx context.Context, channelID string, fromVersion, toVersion string) (*domain.ReleaseDelta, error)
}

// Patcher defines the boundary for applying updates to the local state.
type Patcher interface {
	// Install performs a full physical instantiation of content.
	Install(ctx context.Context, targetPath string, payload []byte) error
	
	// Patch applies a delta to an existing local file.
	Patch(ctx context.Context, targetPath string, deltaPayload []byte, requiredAgency string) error
}

// ReverseTelemetry defines the contract for endpoints to report back to the Hub.
type ReverseTelemetry interface {
	// ReportSuccess notifies the Hub of a successful installation or patch.
	ReportSuccess(ctx context.Context, endpointID, channelID, version, hash string) error
	
	// ReportFailure notifies the Hub of an execution error.
	ReportFailure(ctx context.Context, endpointID, channelID, version, errorMsg string) error
}

// Agency defines the contract for content materialization logic (install/patch).
type Agency interface {
	// Name returns the unique designation of the agency (e.g., "Text-Diff").
	Name() string
	
	// GenerateDelta produces a diff between two opaque binary blobs.
	GenerateDelta(oldContent, newContent []byte) ([]byte, error)
	
	// ApplyDelta applies a delta to an existing blob to produce the new state.
	ApplyDelta(oldContent, delta []byte) ([]byte, error)
}

// Storage defines the simple persistence boundary using flat .jebnf files for Phase 1.
type Storage interface {
	// SaveManifest persists a channel manifest.
	SaveManifest(ctx context.Context, manifest *domain.ChannelManifest) error
	
	// LoadManifest retrieves a channel manifest.
	LoadManifest(ctx context.Context, channelID string) (*domain.ChannelManifest, error)
	
	// SaveTelemetry appends a telemetry record to a tracking file.
	SaveTelemetry(ctx context.Context, endpointID string, record map[string]string) error
}
