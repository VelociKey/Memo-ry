package tuner

import (
        "context"
        "crypto/sha256"
        "encoding/hex"
        "log/slog"
        "os"
)

// DriftDetector performs bitwise verification of the local state.
type DriftDetector struct {
        Gate *SignalingGate
}

// DetectDrift compares the local file's hash against the expected manifest hash.
func (d *DriftDetector) DetectDrift(targetPath, expectedHash string) (bool, error) {
        d.Gate.ReportStatus(targetPath, "Scanning", nil)    

        data, err := os.ReadFile(targetPath)
        if err != nil {
                return false, err
        }

        hash := sha256.Sum256(data)
        actualHash := hex.EncodeToString(hash[:])

        if actualHash != expectedHash {
                slog.Info("DRIFT DETECTED", "component", "Healer", "target", targetPath, "expected", expectedHash, "actual", actualHash)
                return true, nil
        }

        return false, nil
}
// SurgicalHealer repairs corrupted state by pulling specific missing blobs.
type SurgicalHealer struct {
	Tuner *Tuner
}

func (h *SurgicalHealer) Heal(ctx context.Context, targetPath string, repairPayload []byte) error {
	h.Tuner.gate.ReportStatus(targetPath, "Healing", map[string]string{"type": "surgical-repair"})
	return h.Tuner.Install(ctx, targetPath, repairPayload)
}
