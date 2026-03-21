package main

import (
	"log/slog"
	"context"
	"fmt"
	"os"
	"path/filepath"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Tuner"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/codec"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	fmt.Println("=== Phase 5: Topological Tuner & QUIC Signaling POV ===")

	scratchDir := "../../00SDLC/Olympus2/C0990-Ephemeral-Scratch/TunerPOV"
	os.RemoveAll(scratchDir)
	os.MkdirAll(scratchDir, 0755)

	c := &codec.JEBNFCodec{}
	gate := tuner.NewSignalingGate()
	nodeTuner := tuner.NewTuner(gate)

	// 1. Topological Sort Test
	fmt.Println("\n--- 1. Topological Sort Test ---")
	nestedJeBNF := `
RootBlock {
    ChildA = { Value = "A"; };
    ChildB = { 
        GrandChild = { Value = "G"; };
    };
}
`
	graph, err := c.Flatten(nestedJeBNF)
	if err != nil {
		slog.Info("Flatten Error:", "error", err)
		os.Exit(1)
	}
	
	err = graph.Sort()
	if err != nil {
		slog.Info("Sort Error:", "error", err)
		os.Exit(1)
	}
	
	slog.Info("Topological Sort Order:", "key", graph.Order)
	// Expecting leaves before parents
	if len(graph.Order) > 0 {
		slog.Info("SUCCESS: Order populated.")
	}

	// 2. Missing Prerequisite Signaling (QUIC Signal)
	fmt.Println("\n--- 2. QUIC Signaling: Missing Agency ---")
	target := filepath.Join(scratchDir, "app.bin")
	os.WriteFile(target, []byte("v1 content"), 0644)
	
	err = nodeTuner.Patch(context.Background(), target, []byte("+v2 line"), "Advanced-Patcher")
	if err != nil {
		slog.Info("Expected Error:", "error", err)
	}

	// 3. Atomic Swap & Progress Test
	fmt.Println("\n--- 3. Atomic Swap & Progress Reporting ---")
	installTarget := filepath.Join(scratchDir, "new_install.bin")
	payload := []byte("FRESH INSTALL DATA")
	
	err = nodeTuner.Install(context.Background(), installTarget, payload)
	if err == nil {
		if _, err := os.Stat(installTarget); err == nil {
			slog.Info("SUCCESS: Content promoted to production path.")
		}
		if _, err := os.Stat(installTarget + ".staged"); os.IsNotExist(err) {
			slog.Info("SUCCESS: Staging area cleaned up.")
		}
	}

	fmt.Println("\n=== Phase 5 POV Complete ===")
}

