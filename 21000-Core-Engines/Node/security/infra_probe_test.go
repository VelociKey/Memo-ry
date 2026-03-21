package security_test

import (
	"strings"
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/security"
)

func TestInfrastructureProbe_ReportBitRot(t *testing.T) {
	nodeID := "node-infra-1"
	probe := security.NewInfrastructureProbe(nodeID)
	
	merkleRoot := "ROOT-123"
	offsets := []int64{1024, 2048, 4096}
	
	record := probe.ReportBitRot(merkleRoot, offsets)
	
	if record.EndpointID != nodeID {
		t.Errorf("Expected EndpointID %s, got %s", nodeID, record.EndpointID)
	}
	
	if record.Category != "INFRASTRUCTURE_FAILURE" {
		t.Errorf("Expected Category INFRASTRUCTURE_FAILURE, got %s", record.Category)
	}
	
	if len(record.BitRotOffsets) != 3 {
		t.Errorf("Expected 3 BitRotOffsets, got %d", len(record.BitRotOffsets))
	}
	
	if record.HardwareInfo["Vendor"] == "" {
		t.Error("HardwareInfo Vendor should not be empty")
	}
}

func TestInfrastructureProbe_ReportSelfHeal(t *testing.T) {
	nodeID := "node-infra-1"
	probe := security.NewInfrastructureProbe(nodeID)
	
	// Reactive case
	record := probe.ReportSelfHeal("ROOT-456", 5, false)
	if record.Status != "REACTIVE_SELF_HEAL_SUCCESS" {
		t.Errorf("Expected status REACTIVE_SELF_HEAL_SUCCESS, got %s", record.Status)
	}
	
	// Proactive case
	record = probe.ReportSelfHeal("ROOT-789", 10, true)
	if record.Status != "PROACTIVE_SELF_HEAL_SUCCESS" {
		t.Errorf("Expected status PROACTIVE_SELF_HEAL_SUCCESS, got %s", record.Status)
	}
	
	if !strings.Contains(record.ErrorMessage, "Recovered 10 chunks") {
		t.Errorf("ErrorMessage missing chunk count: %s", record.ErrorMessage)
	}
}

func TestInfrastructureProbe_RepairJournal(t *testing.T) {
	nodeID := "node-infra-1"
	probe := security.NewInfrastructureProbe(nodeID)
	
	// Initially empty journal flush should return nil
	if record := probe.FlushRepairJournal(); record != nil {
		t.Errorf("Empty journal flush should return nil, got %v", record)
	}
	
	probe.AddToRepairJournal("ROOT-A", 1, true)
	probe.AddToRepairJournal("ROOT-B", 2, false)
	
	record := probe.FlushRepairJournal()
	if record == nil {
		t.Fatal("FlushRepairJournal returned nil after adding events")
	}
	
	if record.Category != "INFRASTRUCTURE_RECOVERY" {
		t.Errorf("Expected Category INFRASTRUCTURE_RECOVERY, got %s", record.Category)
	}
	
	// Aggregated chunk count: 1 + 2 = 3
	if !strings.Contains(record.ErrorMessage, "3 chunks") {
		t.Errorf("ErrorMessage missing aggregated chunk count: %s", record.ErrorMessage)
	}
	
	if !strings.Contains(record.ErrorMessage, "ROOT-A") || !strings.Contains(record.ErrorMessage, "ROOT-B") {
		t.Errorf("ErrorMessage missing roots: %s", record.ErrorMessage)
	}
	
	// Journal should be cleared after flush
	if record := probe.FlushRepairJournal(); record != nil {
		t.Errorf("Journal should be empty after flush, got %v", record)
	}
}

func TestInfrastructureProbe_CollectHardwareInfo(t *testing.T) {
	probe := security.NewInfrastructureProbe("test")
	info := probe.CollectHardwareInfo()
	
	if info == nil {
		t.Fatal("CollectHardwareInfo returned nil")
	}
	
	if info["Serial"] == "" {
		t.Error("HardwareInfo Serial should not be empty")
	}
}

