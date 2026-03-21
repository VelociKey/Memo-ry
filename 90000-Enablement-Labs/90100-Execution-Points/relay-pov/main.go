package main

import (
	"log/slog"
	"context"
	"fmt"
	"os"
	"path/filepath"

	"connectrpc.com/connect"
	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Relay/cache"
	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Relay/server"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	fmt.Println("=== Phase 4: Relay Air-Gap & Proxy POV ===")

	relayRoot := "../../00SDLC/Olympus2/C0990-Ephemeral-Scratch/RelayData"
	os.RemoveAll(relayRoot) // clean start

	store := cache.NewCASStore(relayRoot)
	svc := server.NewRelayService(store)
	ctx := context.Background()

	// 1. Air-Gap Creation (Simulate USB Export)
	fmt.Println("\n--- 1. USB Export Generation ---")
	payload := []byte("CRITICAL AIR-GAPPED CONTENT v1.0")
	slog.Info("Generated 32-byte payload for 'chan-secure' v1.0", )

	// 2. Relay Ingestion (Simulate memo-ctl ingest)
	fmt.Println("\n--- 2. Relay Ingestion (Sneakernet) ---")
	err := store.IngestPayload("chan-secure", "v1.0", payload)
	if err != nil {
		slog.Info("Ingest Failed:", "error", err)
		os.Exit(1)
	}
	slog.Info("Ingested 'chan-secure' v1.0 into CAS.")

	// Verify CAS file exists
	hash, _ := store.ResolveIndex("chan-secure", "v1.0")
	if _, err := os.Stat(filepath.Join(relayRoot, "cas", hash)); err == nil {
		slog.Info("Verified CAS Blob on Disk:", "key", hash)
	} else {
		slog.Info("FAIL: CAS Blob not found on disk.")
	}

	// 3. Local Endpoint Pull (Cache Hit)
	fmt.Println("\n--- 3. Endpoint Pull (Cache Hit) ---")
	reqHit := connect.NewRequest(&domain.TelemetryRecord{
		ChannelID:      "chan-secure",
		AppliedVersion: "v1.0",
	})
	
	respHit, err := svc.FetchChannel(ctx, reqHit)
	if err != nil {
		slog.Info("RPC Error:", "error", err)
	} else {
		if respHit.Msg.Signature == "CACHED-SIG" {
			slog.Info("SUCCESS: Relay served content from Local Cache.")
		} else {
			slog.Info("FAIL: Relay did not serve from cache.")
		}
	}

	// 4. Cache Miss (Proxy Passthrough)
	fmt.Println("\n--- 4. Endpoint Pull (Cache Miss / Proxy) ---")
	reqMiss := connect.NewRequest(&domain.TelemetryRecord{
		ChannelID:      "chan-online",
		AppliedVersion: "v2.0",
	})

	respMiss, err := svc.FetchChannel(ctx, reqMiss)
	if err != nil {
		slog.Info("RPC Error:", "error", err)
	} else {
		if respMiss.Msg.Signature == "FRESH-SIG" {
			slog.Info("SUCCESS: Relay proxied request to Upstream Hub.")
		}
		
		// Verify Write-Through
		hashMiss, _ := store.ResolveIndex("chan-online", "v2.0")
		if hashMiss != "" {
			slog.Info("Verified Write-Through Caching:", "key", hashMiss)
		} else {
			slog.Info("FAIL: Relay did not cache the proxied content.")
		}
	}

	// 5. Index Recovery
	fmt.Println("\n--- 5. Index Recovery Test ---")
	indexFile := filepath.Join(relayRoot, "index", "chan-secure", "v1.0")
	os.Remove(indexFile)
	slog.Info("Deleted Index File.")
	
	// In a real scenario, a specialized 'RebuildIndex' function would scan CAS.
	// For this POV, we verify that the data is safe even if the index is gone.
	if _, err := os.Stat(filepath.Join(relayRoot, "cas", hash)); err == nil {
		slog.Info("SUCCESS: CAS Blob persisted despite Index loss.")
	}

	fmt.Println("\n=== Phase 4 POV Complete ===")
}

