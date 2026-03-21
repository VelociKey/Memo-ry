package governance_test

import (
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/governance"
)

func TestWasmPolicyAgency_Evaluate(t *testing.T) {
	agency := governance.NewWasmPolicyAgency("ResourceLimiter", "mod-1")

	// Test Permit
	ctx := governance.PolicyContext{
		SiloID:       "silo-1",
		ResourceLoad: 0.5,
	}
	resp, msg := agency.Evaluate(ctx)
	if resp != governance.ResponsePermit {
		t.Errorf("expected Permit, got %s (msg: %s)", resp, msg)
	}

	// Test Throttle (Resource load > 0.9)
	ctx.ResourceLoad = 0.95
	resp, msg = agency.Evaluate(ctx)
	if resp != governance.ResponseThrottle {
		t.Errorf("expected Throttle, got %s (msg: %s)", resp, msg)
	}

	// Test Deny (Blacklisted Silo)
	ctx.ResourceLoad = 0.5
	ctx.SiloID = "99999-Untrusted"
	resp, msg = agency.Evaluate(ctx)
	if resp != governance.ResponseDeny {
		t.Errorf("expected Deny, got %s (msg: %s)", resp, msg)
	}
}

func TestPolicyManager(t *testing.T) {
	mgr := governance.NewPolicyManager()
	id := "policy-1"
	agency := governance.NewWasmPolicyAgency("TestPolicy", "mod-test")
	mgr.AddAgency(id, agency)

	ctx := governance.PolicyContext{SiloID: "safe-silo"}
	resp, _ := mgr.CheckPolicy(id, ctx)
	if resp != governance.ResponsePermit {
		t.Errorf("expected Permit, got %s", resp)
	}

	// Test Non-existent policy
	resp, _ = mgr.CheckPolicy("missing-policy", ctx)
	if resp != governance.ResponseDeny {
		t.Errorf("expected Deny for missing policy, got %s", resp)
	}
}

