package security_test

import (
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/security"
)

func TestSideChannel_RequestResource(t *testing.T) {
	cfg := security.SandboxConfig{MemoryLimitMB: 512, CPUPriority: 5}
	wrapper := security.NewSandboxWrapper(cfg)
	channel := security.NewSideChannel(wrapper)

	// Test approved request
	err := channel.RequestResource("agency-1", "Memory", 512)
	if err != nil {
		t.Errorf("expected approval for 512MB, got: %v", err)
	}

	// Test rejected request
	err = channel.RequestResource("agency-1", "Memory", 2048)
	if err == nil {
		t.Error("expected rejection for 2048MB, got nil")
	}

	// Test non-Memory resource
	err = channel.RequestResource("agency-1", "CPU", 20)
	if err != nil {
		t.Errorf("expected approval for CPU request, got: %v", err)
	}
}

