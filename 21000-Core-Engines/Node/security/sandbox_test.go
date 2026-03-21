package security_test

import (
	"os/exec"
	"runtime"
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/security"
)

func TestSandboxWrapper_Execute(t *testing.T) {
	cfg := security.SandboxConfig{
		MemoryLimitMB: 512,
		CPUPriority:   5,
	}
	wrapper := security.NewSandboxWrapper(cfg)

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "echo", "hello-sandbox")
	} else {
		cmd = exec.Command("echo", "hello-sandbox")
	}

	err := wrapper.Execute(cmd)
	if err != nil {
		t.Fatalf("sandbox execution failed: %v", err)
	}
}
func TestSandboxWrapper_ExecuteInvalid(t *testing.T) {
	wrapper := security.NewSandboxWrapper(security.SandboxConfig{})
	cmd := exec.Command("non-existent-binary-xyz")
	err := wrapper.Execute(cmd)
	if err == nil {
		t.Error("expected error for non-existent binary, got nil")
	}
}

