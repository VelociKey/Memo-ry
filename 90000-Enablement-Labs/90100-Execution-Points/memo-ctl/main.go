package main

import (
	"log/slog"
	"flag"
	"os"
	"strings"
	"time"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/codec"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cmd := os.Args[1]
	switch cmd {
	case "export":
		runExport(os.Args[2:])
	case "ingest":
		runIngest(os.Args[2:])
	default:
		slog.Info("Unknown command:", "key", cmd)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	slog.Info("Usage: memo-ctl <command> [args]")
	slog.Info("Commands:")
	slog.Info("  export --target <channel-id> --output <file.jebnf> --target-list <SVID1,SVID2> [--os <os> --arch <arch>]")
	slog.Info("  ingest --relay <address> --file <file.jebnf>")
}

func runExport(args []string) {
	fs := flag.NewFlagSet("export", flag.ExitOnError)
	target := fs.String("target", "", "Channel ID to export")
	output := fs.String("output", "usbdrive.jebnf", "Output file path")
	targets := fs.String("target-list", "", "Comma-separated list of allowed SVIDs")
	osFilter := fs.String("os", "", "Filter by OS")
	archFilter := fs.String("arch", "", "Filter by Arch")

	fs.Parse(args)

	if *target == "" || *targets == "" {
		slog.Info("Error: --target and --target-list are required")
		os.Exit(1)
	}

	allowList := strings.Split(*targets, ",")
	slog.Info("Exporting Channel:  for  targets", "key1", *target, "key2", len(allowList))

	// 1. Create Signed Envelope
	envelope := domain.SignedEnvelope{
		OriginatorID:    "spiffe://fleet.local/hub/master",
		TargetAllowList: allowList,
		PayloadHash:     "MOCK-PAYLOAD-HASH",
		ExpirationZulu:  time.Now().Add(time.Hour * 24).UTC(),
		Signature:       "MOCK-TPM-SIGNATURE",
	}

	// 2. Wrap into ExportDump
	dump := domain.ExportDump{
		Manifest: domain.ChannelManifest{ID: *target, CurrentVersion: "v1.0"},
		Envelope: envelope,
		Entries: []domain.ExportEntry{
			{Version: "v1.0", OS: *osFilter, Arch: *archFilter, Payload: []byte("OPAQUE CONTENT")},
		},
	}

	// 3. Serialize and Write
	c := &codec.JEBNFCodec{}
	data, _ := c.Marshal(dump)
	os.WriteFile(*output, data, 0644)

	slog.Info("Hardware-Bound Export Complete:", "key", *output)
}

func runIngest(args []string) {
	fs := flag.NewFlagSet("ingest", flag.ExitOnError)
	file := fs.String("file", "", "Input .jebnf dump file")
	
	fs.Parse(args)

	if *file == "" {
		slog.Info("Error: --file is required")
		os.Exit(1)
	}

	slog.Info("Reading hardware-bound dump:", "key", *file)
	
	data, err := os.ReadFile(*file)
	if err != nil {
		slog.Info("Read failed:", "error", err)
		os.Exit(1)
	}

	c := &codec.JEBNFCodec{}
	dump := &domain.ExportDump{}
	if err := c.Unmarshal(data, dump); err != nil {
		slog.Info("Unmarshal failed:", "error", err)
		os.Exit(1)
	}

	// Step 5.3: Ingestion Gatekeeping
	slog.Info("Verifying Signed Envelope...")
	
	// Mock Gatekeeping Logic
	if time.Now().UTC().After(dump.Envelope.ExpirationZulu) {
		slog.Info("FATAL: USB Dump has expired (Anti-Replay Triggered).")
		os.Exit(1)
	}

	mySVID := "spiffe://fleet.local/node/Node-A" // Mock local ID
	found := false
	for _, allowed := range dump.Envelope.TargetAllowList {
		if allowed == mySVID {
			found = true
			break
		}
	}

	if !found {
		slog.Info("FATAL: Hardware ID  not authorized for this payload.", "key", mySVID)
		os.Exit(1)
	}

	slog.Info("Verification SUCCESS. Payload released to cache.")
}
