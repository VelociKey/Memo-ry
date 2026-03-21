package main

import (
	"log/slog"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/security"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/codec"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	fmt.Println("=== Phase 5: Hardware-Bound Trust POV ===")

	scratchDir := "../../00SDLC/Olympus2/C0990-Ephemeral-Scratch/SecurityPOV"
	os.RemoveAll(scratchDir)

	// 1. Node Provisioning (Step 5.1)
	fmt.Println("\n--- 1. Node Identity Provisioning ---")
	vaultA := security.NewTPMVault(filepath.Join(scratchDir, "NodeA_TPM"))
	idA, _ := vaultA.ProvisionIdentity("Node-A")
	slog.Info("Node A SVID:", "key", idA.SVID)

	vaultB := security.NewTPMVault(filepath.Join(scratchDir, "NodeB_TPM"))
	idB, _ := vaultB.ProvisionIdentity("Node-B")
	slog.Info("Node B SVID:", "key", idB.SVID)

	// 2. Hardware-Bound Export (Step 5.2)
	fmt.Println("\n--- 2. Hardware-Bound Export (Target: Node-A) ---")
	c := &codec.JEBNFCodec{}
	
	// Use explicit UTC and RFC3339 for reliability
	now := time.Now().UTC()
	expiration := now.Add(time.Hour)

	envelope := domain.SignedEnvelope{
		OriginatorID:    "spiffe://fleet.local/hub/master",
		TargetAllowList: []string{idA.SVID}, // Only Node A
		PayloadHash:     "SECRET-PAYLOAD-HASH",
		ExpirationZulu:  expiration,
		Signature:       "VALID-TPM-SIG",
	}

	dump := domain.ExportDump{
		Envelope: envelope,
		Entries:  []domain.ExportEntry{{Version: "v1.0", Payload: []byte("SECURE DATA")}},
	}

	dumpPath := filepath.Join(scratchDir, "usb_dump.jebnf")
	data, _ := c.Marshal(dump)
	os.WriteFile(dumpPath, data, 0644)
	slog.Info("Signed Dump created at usb_dump.jebnf (Expires: )", "key", expiration.Format(time.RFC3339))

	// 3. Authorized Ingest (Step 5.3)
	fmt.Println("\n--- 3. Authorized Ingest (Node-A) ---")
	verifyIngest(idA.SVID, dumpPath, c)

	// 4. Unauthorized Ingest (Step 5.3 Rejection)
	fmt.Println("\n--- 4. Unauthorized Ingest (Node-B) ---")
	verifyIngest(idB.SVID, dumpPath, c)

	// 5. Anti-Replay Rejection
	fmt.Println("\n--- 5. Anti-Replay (Expired Dump) ---")
	expiredTime := now.Add(-1 * time.Hour)
	envelope.ExpirationZulu = expiredTime
	dump.Envelope = envelope
	expiredPath := filepath.Join(scratchDir, "expired_dump.jebnf")
	dataExp, _ := c.Marshal(dump)
	os.WriteFile(expiredPath, dataExp, 0644)
	
	slog.Info("Testing expired dump (Expired at: )", "key", expiredTime.Format(time.RFC3339))
	verifyIngest(idA.SVID, expiredPath, c)

	fmt.Println("\n=== Phase 5 POV Complete ===")
}

func verifyIngest(mySVID, dumpPath string, c *codec.JEBNFCodec) {
	slog.Info("Node  attempting ingest...", "key", mySVID)
	
	data, _ := os.ReadFile(dumpPath)
	dump := &domain.ExportDump{}
	err := c.Unmarshal(data, dump)
	if err != nil {
		slog.Info("ERROR: Unmarshal failed:", "error", err)
		return
	}

	// Check Expiration
	now := time.Now().UTC()
	if now.After(dump.Envelope.ExpirationZulu) {
		slog.Info("REJECTED: USB Dump has expired. Now: , Exp:", "key1", now.Format(time.RFC3339), "key2", dump.Envelope.ExpirationZulu.Format(time.RFC3339))
		return
	}

	// Check Allow-List
	found := false
	for _, allowed := range dump.Envelope.TargetAllowList {
		if allowed == mySVID {
			found = true
			break
		}
	}

	if !found {
		slog.Info("REJECTED: SVID  not in target allow-list.", "key", mySVID)
		return
	}

	slog.Info("SUCCESS: Ingest Verified and Accepted.")
}

