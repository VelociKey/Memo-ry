package security_test

import (
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/security"
)

func TestPostureDigest_GenerateCategorizedRoots(t *testing.T) {
	digest := &security.PostureDigest{}
	
	items := map[string][]string{
		"OS":      {"Windows 10", "x86_64"},
		"PATCHES": {"KB123456", "KB987654"},
		"EMPTY":   {},
	}
	
	roots := digest.GenerateCategorizedRoots(items)
	
	if len(roots) != 3 {
		t.Errorf("Expected 3 categories, got %d", len(roots))
	}
	
	if roots["EMPTY"] != "EMPTY" {
		t.Errorf("Expected root EMPTY, got %s", roots["EMPTY"])
	}
	
	// Determinism check
	rootOS1 := roots["OS"]
	rootOS2 := digest.GenerateCategorizedRoots(map[string][]string{"OS": {"x86_64", "Windows 10"}})["OS"]
	if rootOS1 != rootOS2 {
		t.Errorf("Digest not deterministic: %s vs %s", rootOS1, rootOS2)
	}
}

func TestVerifyFleetStability(t *testing.T) {
	reported := map[string]string{
		"OS":      "ROOT_OS_1",
		"PATCHES": "ROOT_PATCH_1",
	}
	
	// Stable case
	stable, failures := security.VerifyFleetStability(reported, reported)
	if !stable {
		t.Error("VerifyFleetStability should be stable when reported matches expected")
	}
	if len(failures) != 0 {
		t.Errorf("Expected 0 failures, got %d", len(failures))
	}
	
	// Unstable case
	expected := map[string]string{
		"OS":      "ROOT_OS_1",
		"PATCHES": "ROOT_PATCH_NEW",
	}
	stable, failures = security.VerifyFleetStability(reported, expected)
	if stable {
		t.Error("VerifyFleetStability should be unstable when reported differs from expected")
	}
	if len(failures) != 1 || failures[0] != "PATCHES" {
		t.Errorf("Expected PATCHES failure, got %v", failures)
	}
}

