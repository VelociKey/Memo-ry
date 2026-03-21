package tuner

import (
	"fmt"
	"log/slog"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

// PredictivePruner performs preemptive resource reservation.
type PredictivePruner struct {
	Engine *PruningEngine
}

func NewPredictivePruner(e *PruningEngine) *PredictivePruner {
	return &PredictivePruner{Engine: e}
}

// PrepareReservation evaluates if an incoming rollout can fit after pruning.
func (p *PredictivePruner) PrepareReservation(signal domain.RolloutSignal, freeBytes int64, updateSizeBytes int64) (bool, error) {
	slog.Info("Evaluating reservation", "component", "Predictive", "channelID", signal.ChannelID, "updateSize", updateSizeBytes)

	// 1. Initial Check
	if freeBytes >= updateSizeBytes {
		slog.Info("Sufficient headroom already available", "component", "Predictive")
		return true, nil
	}

	// 2. Attempt Aggressive Pruning
	slog.Info("Insufficient space. Attempting aggressive luxury pruning...", "component", "Predictive")
	p.Engine.SquashLineage("LUXURY_CHANNELS", "all", nil)

	// Mock: Pruning reclaimed 500KB
	projectedFree := freeBytes + (500 * 1024)

	// 3. Step 15.2.2 Criticality Check
	if projectedFree < updateSizeBytes {
		slog.Error("Reservation FAILED", "component", "Tuner", "required", updateSizeBytes, "projected", projectedFree)
		return false, fmt.Errorf("READY_FAILURE: INSUFFICIENT_HEADROOM")
	}

	slog.Info("Reservation APPROVED after pruning", "component", "Predictive")
	return true, nil
}
