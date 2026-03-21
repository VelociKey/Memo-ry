package main

import (
	"log/slog"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/codec"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	scratchDir := "../../00SDLC/Olympus2/C0990-Ephemeral-Scratch"
	channelFile := filepath.Join(scratchDir, "channel_1.jebnf")
	telemetryFile := filepath.Join(scratchDir, "telemetry.jebnf")

	fmt.Println("=== Phase 1: Governance Telemetry Loop & Dashboard Verification ===")

	jebnfCodec := &codec.JEBNFCodec{}

	// 1. Grammar to Program: Instantiate a published channel
	manifest := &domain.ChannelManifest{
		ID:               "chan-001",
		Name:             "Fleet Ops Core",
		Family:           "Operational",
		DistributionType: "Assigned",
		SecurityFacets:   []string{"internal", "fleet-ops"},
		AuthMatchingTags: map[string]string{"sector": "central"},
		Publisher: domain.PublisherMetadata{
			Author:     "Gemini-CLI",
			TimeZulu:   time.Now().UTC(),
			ProducedAt: "master-forge-01",
			Signature:  "SIG-ALPHA-99",
		},
		CurrentVersion: "1.2.0",
		ContentHash:    "SHA-ABC-123",
		DiffRetention:  5,
		Execution: domain.ExecutionConfig{
			Agency: "Text-Diff",
			AgencyArgs: map[string]string{
				"strategy": "conservative",
			},
		},
	}

	// 2. Mock Storage: Write program to .jebnf file
	slog.Info("Writing manifest to ...", "key", channelFile)
	data, err := jebnfCodec.Marshal(manifest)
	if err != nil {
		slog.Info("Marshal error:", "error", err)
		os.Exit(1)
	}
	err = os.WriteFile(channelFile, data, 0644)
	if err != nil {
		slog.Info("Write error:", "error", err)
		os.Exit(1)
	}

	// Clean telemetry file for fresh run
	os.Remove(telemetryFile)

	// 3. Multi-Endpoint Simulation
	endpoints := []string{"end-ALPHA", "end-BETA"}
	for _, id := range endpoints {
		slog.Info("Processing simulation for ...", "key", id)
		
		// Simulate check-in and success with timestamps
		startTime := time.Now().UTC().Add(-5 * time.Second)
		stopTime := time.Now().UTC()

		telemetry := &domain.TelemetryRecord{
			EndpointID:     id,
			ChannelID:      manifest.ID,
			AppliedVersion: manifest.CurrentVersion,
			Status:         "SUCCESS",
			StartZulu:      startTime,
			StopZulu:       stopTime,
			HashVerified:   true,
		}

		telemetryData, err := jebnfCodec.Marshal(telemetry)
		if err != nil {
			slog.Info("Telemetry marshal error:", "error", err)
			continue
		}

		// Append to flat file storage
		f, err := os.OpenFile(telemetryFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			slog.Info("Telemetry file error:", "error", err)
			continue
		}
		f.Write([]byte("\n--- TELEMETRY_RECORD ---\n"))
		f.Write(telemetryData)
		f.Close()
	}

	// 4. Dashboard Display
	showDashboard(telemetryFile)

	fmt.Println("=== Verification Loop Complete ===")
}

func showDashboard(telemetryPath string) {
	fmt.Println("\n" + strings.Repeat("=", 80))
	slog.Info("             MEMO-RY HUB GOVERNANCE DASHBOARD")
	fmt.Println(strings.Repeat("-", 80))
	slog.Info("SOURCE:", "key", telemetryPath)
	fmt.Println(strings.Repeat("-", 80))
	slog.Info("%-15s | %-10s | %-10s | %-20s | %-20s", "key1", "ENDPOINT", "key2", "STATUS", "key3", "VERSION", "key4", "START", "key5", "STOP")
	fmt.Println(strings.Repeat("-", 80))

	data, err := os.ReadFile(telemetryPath)
	if err != nil {
		slog.Info("Dashboard error:", "error", err)
		return
	}

	// Naive parser for the dashboard view
	records := strings.Split(string(data), "--- TELEMETRY_RECORD ---")
	for _, record := range records {
		record = strings.TrimSpace(record)
		if record == "" {
			continue
		}

		lines := strings.Split(record, "\n")
		var eid, status, ver, start, stop string
		for _, line := range lines {
			parts := strings.SplitN(line, "=", 2)
			if len(parts) != 2 {
				continue
			}
			k := strings.TrimSpace(parts[0])
			v := strings.Trim(strings.TrimSpace(parts[1]), "\";")

			switch k {
			case "EndpointID": eid = v
			case "Status": status = v
			case "AppliedVersion": ver = v
			case "StartZulu": start = v
			case "StopZulu": stop = v
			}
		}
		slog.Info("%-15s | %-10s | %-10s | %-20s | %-20s", "key1", eid, "key2", status, "key3", ver, "key4", start, "key5", stop)
	}
	fmt.Println(strings.Repeat("=", 80) + "\n")
}
