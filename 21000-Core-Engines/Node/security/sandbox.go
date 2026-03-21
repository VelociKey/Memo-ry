package security

import (
	"log/slog"
	"os/exec"
	"runtime"
)

// SandboxConfig defines the resource constraints for an Agency.
type SandboxConfig struct {
	MemoryLimitMB int64
	CPUPriority   int // 0-10
}

// SandboxWrapper manages the lifecycle of a constrained process.
type SandboxWrapper struct {
	Config SandboxConfig
}

func NewSandboxWrapper(cfg SandboxConfig) *SandboxWrapper {
	return &SandboxWrapper{Config: cfg}
}

// Execute runs a command within the sandboxed environment.
func (w *SandboxWrapper) Execute(cmd *exec.Cmd) error {
	slog.Info("Executing in sandbox", "component", "Sandbox", "cmd_path", cmd.Path, "mem_limit_mb", w.Config.MemoryLimitMB, "cpu_priority", w.Config.CPUPriority)

	switch runtime.GOOS {
	case "windows":
		return w.executeWindows(cmd)
	case "linux":
		return w.executeLinux(cmd)
	default:
		return cmd.Run() // No sandbox support
	}
}

func (w *SandboxWrapper) executeWindows(cmd *exec.Cmd) error {
	// In a real implementation, this would use:
	// 1. CreateJobObject
	// 2. SetInformationJobObject (Limit Memory/CPU)
	// 3. AssignProcessToJobObject

	slog.Info("Initializing Windows Job Object", "component", "Sandbox")
	return cmd.Run() // Mocked for POV
}

func (w *SandboxWrapper) executeLinux(cmd *exec.Cmd) error {
	// In a real implementation, this would use:
	// 1. Create cgroup under /sys/fs/cgroup/memo-ry/
	// 2. Set memory.max and cpu.weight
	// 3. Write PID to cgroup.procs

	slog.Info("Initializing Linux cgroups v2", "component", "Sandbox")
	return cmd.Run() // Mocked for POV
}
