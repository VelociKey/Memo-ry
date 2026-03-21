package security_test

import (
	"runtime"
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/security"
)

func TestSnapshotSpike_CreateSnapshot(t *testing.T) {
	spike := &security.SnapshotSpike{}
	target := "C:\\test\\path"
	if runtime.GOOS != "windows" {
		target = "/test/path"
	}
	
	id, err := spike.CreateSnapshot(target)
	
	switch runtime.GOOS {
	case "windows":
		if err != nil {
			t.Fatalf("CreateSnapshot failed on Windows: %v", err)
		}
		if id != "VSS-GUID-123" {
			t.Errorf("Expected VSS ID, got %s", id)
		}
	case "linux":
		if err != nil {
			t.Fatalf("CreateSnapshot failed on Linux: %v", err)
		}
		if id != "LVM-SNAP-456" {
			t.Errorf("Expected LVM ID, got %s", id)
		}
	default:
		if err == nil {
			t.Errorf("Expected error for unsupported OS %s, got nil", runtime.GOOS)
		}
	}
}

func TestSnapshotSpike_RevertToSnapshot(t *testing.T) {
	spike := &security.SnapshotSpike{}
	
	err := spike.RevertToSnapshot("TEST-SNAP-ID")
	if err != nil {
		t.Fatalf("RevertToSnapshot failed: %v", err)
	}
	
	// Since RevertToSnapshot only logs in its current mock state, we just ensure no error.
}

