package server

import (
	"context"
	"fmt"
	"log/slog"

	"connectrpc.com/connect"
	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Relay/cache"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)
// RelayService implements the ALG logic.
type RelayService struct {
	cache *cache.CASStore
	// In a real impl, this would hold a client to the upstream Hub.
	// For POV, we'll simulate the upstream fetch.
}

func NewRelayService(c *cache.CASStore) *RelayService {
	return &RelayService{cache: c}
}

// FetchChannel is the endpoint called by local Agents.
// It mimics the Hub's interface but adds the caching layer.
func (s *RelayService) FetchChannel(
	ctx context.Context,
	req *connect.Request[domain.TelemetryRecord], // simplified request for POV
) (*connect.Response[domain.ExportEntry], error) {

	channelID := req.Msg.ChannelID
	version := req.Msg.AppliedVersion // Requesting this version (simplified)

	slog.Info("Received request", "component", "server", "channel_id", channelID, "version", version)

	// 1. Check Local Index
	hash, err := s.cache.ResolveIndex(channelID, version)
	if err == nil {
		slog.Info("Cache HIT", "component", "server", "hash", hash)
		// 2. Load Blob from CAS
		blob, err := s.cache.ReadBlob(hash)
		if err != nil {
			return nil, connect.NewError(connect.CodeInternal, err)
		}

		return connect.NewResponse(&domain.ExportEntry{
			Version:   version,
			Payload:   blob,
			Signature: "CACHED-SIG", // Mock
		}), nil
	}

	// 3. Cache Miss - Simulate Upstream Proxy
	slog.Info("Cache MISS. Proxying to Hub", "component", "server")

	// Mock Upstream Fetch
	mockPayload := []byte(fmt.Sprintf("Upstream Content for %s v%s", channelID, version))

	// 4. Cache the Result (Write-Through)
	if err := s.cache.IngestPayload(channelID, version, mockPayload); err != nil {
		slog.Error("Cache Write Failed", "component", "server", "error", err)
	} else {
		slog.Info("Content Cached", "component", "server")
	}

	return connect.NewResponse(&domain.ExportEntry{
		Version:   version,
		Payload:   mockPayload,
		Signature: "FRESH-SIG",
	}), nil
}

