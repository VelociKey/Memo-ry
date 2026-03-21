package governance

import (
	"log/slog"
)

// PolicyResponse defines the outcome of a policy evaluation.
type PolicyResponse string

const (
	ResponsePermit   PolicyResponse = "Permit"
	ResponseDeny     PolicyResponse = "Deny"
	ResponseThrottle PolicyResponse = "Throttle"
)

// PolicyContext provides the environment for the PolicyAgency to evaluate.
type PolicyContext struct {
	SiloID       string
	Operation    string
	PeerID       string
	ResourceLoad float64
}

// PolicyAgency (Step 169.1) defines the interface for sandboxed governance.
type PolicyAgency interface {
	Evaluate(ctx PolicyContext) (PolicyResponse, string)
}

// WasmPolicyAgency simulates a sandboxed WebAssembly-based policy executor.
type WasmPolicyAgency struct {
	PolicyName string
	ModuleID   string
}

func NewWasmPolicyAgency(name, module string) *WasmPolicyAgency {
	return &WasmPolicyAgency{
		PolicyName: name,
		ModuleID:   module,
	}
}

// Evaluate (Step 169.1.2) executes the policy in a simulated sandbox.
func (a *WasmPolicyAgency) Evaluate(ctx PolicyContext) (PolicyResponse, string) {
	// Mock: Strict Wasm sandboxing. No network/IO allowed.
	slog.Info("Executing sandboxed policy", "component", "PolicyAgency", "policy", a.PolicyName, "module", a.ModuleID)

	// Simulated Policy Logic:
	// Rule 1: If resource load > 0.9, throttle everything.
	if ctx.ResourceLoad > 0.9 {
		return ResponseThrottle, "High system load detected."
	}

	// Rule 2: Deny operations from known blacklisted silos (Mock).
	if ctx.SiloID == "99999-Untrusted" {
		return ResponseDeny, "Unauthorized Silo ID."
	}

	// Rule 3: Permit all other operations.
	return ResponsePermit, "Policy validation successful."
}

// PolicyManager orchestrates multiple agencies.
type PolicyManager struct {
	Agencies map[string]PolicyAgency
}

func NewPolicyManager() *PolicyManager {
	return &PolicyManager{
		Agencies: make(map[string]PolicyAgency),
	}
}

func (m *PolicyManager) AddAgency(id string, agency PolicyAgency) {
	m.Agencies[id] = agency
}

func (m *PolicyManager) CheckPolicy(id string, ctx PolicyContext) (PolicyResponse, string) {
	agency, ok := m.Agencies[id]
	if !ok {
		return ResponseDeny, "No policy agency found for this ID."
	}
	return agency.Evaluate(ctx)
}
