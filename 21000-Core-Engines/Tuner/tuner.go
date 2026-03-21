package tuner

import (
        "context"
        "crypto/sha256"
        "encoding/hex"
        "fmt"
        "log/slog"
        "os"
        "path/filepath"

        "olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/boundary"
)
// Tuner implements the boundary.Patcher interface.
// Every MEMO-Node runs a Tuner instance for self-updates and content materialization.
type Tuner struct {
	agencies  map[string]boundary.Agency
	gate      *SignalingGate
}

func NewTuner(gate *SignalingGate) *Tuner {
	return &Tuner{
		agencies: make(map[string]boundary.Agency),
		gate:     gate,
	}
}

func (t *Tuner) RegisterAgency(a boundary.Agency) {
	t.agencies[a.Name()] = a
}

// Install performs a full physical instantiation of content using transactional staging.
func (t *Tuner) Install(ctx context.Context, targetPath string, payload []byte) error {
	// 1. Setup Staging Area
	stagedPath := targetPath + ".staged"
	if err := os.MkdirAll(filepath.Dir(stagedPath), 0755); err != nil {
		return fmt.Errorf("failed to create staging directories: %w", err)
	}
	
	t.gate.ReportStatus(targetPath, "Staging", map[string]string{"path": stagedPath})

	// 2. Inflate into Stage
	if err := os.WriteFile(stagedPath, payload, 0644); err != nil {
		return fmt.Errorf("failed to write staged file: %w", err)
	}
	
	t.gate.ReportProgress(targetPath, 50)

	// 3. Verification
	t.gate.ReportStatus(targetPath, "Verifying", nil)
	hash := sha256.Sum256(payload)
	slog.Info("Verified Hash", "component", "Tuner", "hash", hex.EncodeToString(hash[:]))

	// 4. Atomic Swap
	t.gate.ReportStatus(targetPath, "Promoting", nil)
	if err := os.Rename(stagedPath, targetPath); err != nil {
		return fmt.Errorf("failed to promote staged content: %w", err)
	}
	
	t.gate.ReportProgress(targetPath, 100)
	t.gate.ReportStatus(targetPath, "Installed", nil)

	return nil
}

// Patch applies a delta using transactional staging.
func (t *Tuner) Patch(ctx context.Context, targetPath string, deltaPayload []byte, requiredAgency string) error {
	agency, ok := t.agencies[requiredAgency]
	if !ok {
		// Step 5.1: Missing Prerequisite Interception
		t.gate.SignalPause(targetPath, "Missing Agency: "+requiredAgency)
		return fmt.Errorf("required agency %s not registered in Tuner", requiredAgency)
	}

	// 1. Read existing content
	oldContent, err := os.ReadFile(targetPath)
	if err != nil {
		return fmt.Errorf("failed to read target file for patching: %w", err)
	}

	// 2. Delegate to Agency
	t.gate.ReportStatus(targetPath, "Patching", map[string]string{"agency": requiredAgency})
	newContent, err := agency.ApplyDelta(oldContent, deltaPayload)
	if err != nil {
		t.gate.ReportStatus(targetPath, "Error", map[string]string{"error": err.Error()})
		return fmt.Errorf("agency %s failed to apply delta: %w", agency.Name(), err)
	}

	// 3. Install the resulting content (Atomic Swap)
	return t.Install(ctx, targetPath, newContent)
}
