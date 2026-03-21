package security

import (
	"fmt"
	"log/slog"
	"runtime"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)
// InfrastructureProbe collects hardware health and bit-rot telemetry.
type InfrastructureProbe struct {
	NodeID        string
	repairJournal []RepairEvent
}

type RepairEvent struct {
	MerkleRoot     string
	RestoredChunks int
	IsProactive    bool
}

func NewInfrastructureProbe(nodeID string) *InfrastructureProbe {
	return &InfrastructureProbe{
		NodeID:        nodeID,
		repairJournal: []RepairEvent{},
	}
}

// AddToRepairJournal (Step 16.2) batches a self-heal event.
func (p *InfrastructureProbe) AddToRepairJournal(merkleRoot string, restoredChunks int, isProactive bool) {
	p.repairJournal = append(p.repairJournal, RepairEvent{
		MerkleRoot:     merkleRoot,
		RestoredChunks: restoredChunks,
		IsProactive:    isProactive,
	})
	slog.Info("Batched repair for root in journal", "component", "InfraProbe", "merkle_root", merkleRoot)
}

// FlushRepairJournal (Step 16.2) aggregates multiple repairs into a single telemetry record.
func (p *InfrastructureProbe) FlushRepairJournal() *domain.TelemetryRecord {
	if len(p.repairJournal) == 0 {
		return nil
	}

	totalChunks := 0
	roots := ""
	for _, e := range p.repairJournal {
		totalChunks += e.RestoredChunks
		roots += e.MerkleRoot + " "
	}

	record := &domain.TelemetryRecord{
		EndpointID:   p.NodeID,
		Category:     "INFRASTRUCTURE_RECOVERY",
		Status:       "BATCHED_SELF_HEAL_SUCCESS",
		ErrorMessage: fmt.Sprintf("Aggregated recovery of %d chunks across roots: %s", totalChunks, roots),
		HardwareInfo: p.CollectHardwareInfo(),
	}

	eventCount := len(p.repairJournal)
	p.repairJournal = []RepairEvent{} // Clear after flush
	slog.Info("Flushed events to Hub", "component", "InfraProbe", "event_count", eventCount)

	return record
}
// CollectHardwareInfo queries the OS for storage metadata (Mocked).
func (p *InfrastructureProbe) CollectHardwareInfo() map[string]string {
	info := make(map[string]string)
	
	switch runtime.GOOS {
	case "windows":
		info["Vendor"] = "Seagate-Sim"
		info["Model"] = "IronWolf-TB-Mock"
		info["Serial"] = "SN-12345-ABCD"
	case "linux":
		info["Vendor"] = "WesternDigital-Sim"
		info["Model"] = "Red-PRO-Mock"
		info["Serial"] = "SN-67890-EFGH"
	}
	
	return info
}

// ReportBitRot aggregates failure offsets with hardware context for the Hub.
func (p *InfrastructureProbe) ReportBitRot(merkleRoot string, offsets []int64) *domain.TelemetryRecord {
	slog.Error("Bit-rot detected", "component", "InfraProbe", "merkle_root", merkleRoot, "locations_count", len(offsets))

	return &domain.TelemetryRecord{
		EndpointID:    p.NodeID,
		Category:      "INFRASTRUCTURE_FAILURE",
		Status:        "BIT_ROT_DETECTED",
		BitRotOffsets: offsets,
		HardwareInfo:  p.CollectHardwareInfo(),
	}
}

// ReportSelfHeal (Step 16.2) reports a successful Reed-Solomon reconstruction.
func (p *InfrastructureProbe) ReportSelfHeal(merkleRoot string, restoredChunks int, isProactive bool) *domain.TelemetryRecord {
	status := "REACTIVE_SELF_HEAL_SUCCESS"
	if isProactive {
		status = "PROACTIVE_SELF_HEAL_SUCCESS"
	}

	slog.Info("Reconstructed chunks for root", "component", "InfraProbe", "status", status, "restored_chunks", restoredChunks, "merkle_root", merkleRoot)

	return &domain.TelemetryRecord{
		EndpointID:   p.NodeID,
		Category:     "INFRASTRUCTURE_RECOVERY",
		Status:       status,
		ErrorMessage: fmt.Sprintf("Recovered %d chunks via Reed-Solomon redundancy", restoredChunks),
		HardwareInfo: p.CollectHardwareInfo(),
	}
}
