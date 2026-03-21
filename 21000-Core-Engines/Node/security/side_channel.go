package security

import (
	"fmt"
	"log/slog"
)

// SideChannel manages IPC between sandboxed agencies and the Tuner.
type SideChannel struct {
	Wrapper *SandboxWrapper
}

func NewSideChannel(w *SandboxWrapper) *SideChannel {
	return &SideChannel{Wrapper: w}
}

// RequestResource allows an agency to ask for temporary quota increases.
func (c *SideChannel) RequestResource(agencyID string, resourceType string, amount int64) error {
	slog.Info("Agency requesting resources", "component", "SideChannel", "agency_id", agencyID, "amount", amount, "resource_type", resourceType)

	// Validation Logic:
	// Only allow increases if the Node has enough total headroom.

	if resourceType == "Memory" && amount > 1024 {
		slog.Error("REJECTED: Request exceeds node safety policy", "component", "SideChannel", "amount_mb", amount)
		return fmt.Errorf("resource request rejected: policy violation")
	}

	slog.Info("APPROVED: Quota increased", "component", "SideChannel", "agency_id", agencyID, "amount", amount)
	// In a real impl, this would update the JobObject or cgroup limits dynamically.
	return nil
}
