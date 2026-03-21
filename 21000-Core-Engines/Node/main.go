package main

import (
	"log/slog"
	"os"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Node/governance"
	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Tuner"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	slog.Info("=== MEMO-Node: Sovereign Universal Node ===", "component", "Node")

	// 1. Identify Identity & Governance
	govPath := os.Getenv("MEMO_GOVERNANCE_PATH")
	if govPath == "" {
		govPath = "Node-Governance.jebnf"
	}

	parser := governance.NewParser()
	gov, err := parser.LoadFromFile(govPath)
	if err != nil {
		slog.Info("Startup Warning: Failed to load local governance. Defaulting to Tuner-Only", "component", "Node", "error", err)
		gov = &domain.NodeGovernance{Roles: []string{"Tuner"}}
	}

	slog.Info("Node Identity", "component", "Node", "node_id", gov.NodeID, "roles", gov.Roles)

	// 2. Initialize Tuner Base (Always Active)
	gate := tuner.NewSignalingGate()
	nodeTuner := tuner.NewTuner(gate)
	_ = nodeTuner // Reserved for lifecycle updates	slog.Info("[Active] Tuner Base (Self-Update & Materialization)", "component", "Node")

	// 3. Conditional Role Activation
	for _, role := range gov.Roles {
		switch role {
		case "Hub":
			activateHub()
		case "Relay":
			activateRelay()
		}
	}

	slog.Info("Node is operational. Standby for instructions", "component", "Node")
	// In POV, we don't block forever
}

func activateHub() {
	slog.Info("[Active] Hub Service (Catalog & Resolver)", "component", "Node")
}

func activateRelay() {
	slog.Info("[Active] Relay Service (Proxy & CAS Cache)", "component", "Node")
}

