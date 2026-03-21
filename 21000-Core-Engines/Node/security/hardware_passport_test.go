package security_test

import (
	"os"
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/security"
)

func TestHardwarePassport_AppendEvent(t *testing.T) {
	tempDir := t.TempDir()

	passport := security.NewHardwarePassport("node-1", tempDir)
	
	err := passport.AppendEvent("BOOT_COMPLETED")
	if err != nil {
		t.Fatalf("Failed to append event: %v", err)
	}

	if passport.LastSeq != 1 {
		t.Errorf("Expected LastSeq 1, got %d", passport.LastSeq)
	}

	if _, err := os.Stat(passport.LogPath); os.IsNotExist(err) {
		t.Errorf("Log file was not created at %s", passport.LogPath)
	}

	initialPCR := passport.CurrentPCR

	err = passport.AppendEvent("NETWORK_UP")
	if err != nil {
		t.Fatalf("Failed to append second event: %v", err)
	}

	if passport.LastSeq != 2 {
		t.Errorf("Expected LastSeq 2, got %d", passport.LastSeq)
	}

	if passport.CurrentPCR == initialPCR {
		t.Error("PCR was not extended after second event")
	}
}

func TestHardwarePassport_VerifyIntegrity(t *testing.T) {
	tempDir := t.TempDir()

	passport := security.NewHardwarePassport("node-1", tempDir)
	
	ok, err := passport.VerifyIntegrity()
	if err != nil {
		t.Fatalf("VerifyIntegrity failed: %v", err)
	}
	if !ok {
		t.Error("VerifyIntegrity returned false")
	}
}

