package mesh

import (
	"testing"
)

func TestPromotionEngine(t *testing.T) {
	probe := NewMeshDensityProbe()
	engine := NewPromotionEngine("node-1", RoleEndpoint, probe)

	if engine.GetRole() != RoleEndpoint {
		t.Errorf("expected role %s, got %s", RoleEndpoint, engine.GetRole())
	}

	// Test Endpoint -> Relay promotion
	probe.UpdateMetrics(11, 10, 200000)
	changed, oldRole := engine.EvaluatePromotion()
	if !changed || oldRole != RoleEndpoint || engine.GetRole() != RoleRelay {
		t.Errorf("promotion to Relay failed: changed=%v, oldRole=%s, currentRole=%s", changed, oldRole, engine.GetRole())
	}

	// Test Relay -> Hub promotion
	probe.UpdateMetrics(51, 4, 200000)
	changed, oldRole = engine.EvaluatePromotion()
	if !changed || oldRole != RoleRelay || engine.GetRole() != RoleHub {
		t.Errorf("promotion to Hub failed: changed=%v, oldRole=%s, currentRole=%s", changed, oldRole, engine.GetRole())
	}

	// Test Hub -> Hub (no change)
	changed, _ = engine.EvaluatePromotion()
	if changed {
		t.Error("Hub should not promote further")
	}

	// Reset to Relay for demotion test
	engine.mu.Lock()
	engine.CurrentRole = RoleRelay
	engine.mu.Unlock()

	// Test Relay -> Endpoint demotion
	probe.UpdateMetrics(2, 10, 100)
	changed, oldRole = engine.EvaluatePromotion()
	if !changed || oldRole != RoleRelay || engine.GetRole() != RoleEndpoint {
		t.Errorf("demotion to Endpoint failed: changed=%v, oldRole=%s, currentRole=%s", changed, oldRole, engine.GetRole())
	}
}
