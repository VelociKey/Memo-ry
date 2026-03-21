package tuner_test

import (
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Tuner"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

func TestPredictivePruner(t *testing.T) {
	engine := tuner.NewPruningEngine("/tmp/cas")
	pruner := tuner.NewPredictivePruner(engine)

	t.Run("SufficientHeadroom", func(t *testing.T) {
		signal := domain.RolloutSignal{ChannelID: "test-chan"}
		freeBytes := int64(2048 * 1024)   // 2MB
		updateSize := int64(1024 * 1024) // 1MB

		ok, err := pruner.PrepareReservation(signal, freeBytes, updateSize)
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
		if !ok {
			t.Error("expected true, got false")
		}
	})

	t.Run("InsufficientSpaceButPruningWorks", func(t *testing.T) {
		signal := domain.RolloutSignal{ChannelID: "test-chan"}
		// Mock logic: projectedFree := freeBytes + (500 * 1024)
		// We need updateSize <= freeBytes + 512000
		freeBytes := int64(600 * 1024)    // 600KB
		updateSize := int64(1000 * 1024) // 1000KB
		// 600 + 500 = 1100KB > 1000KB -> should work

		ok, err := pruner.PrepareReservation(signal, freeBytes, updateSize)
		if err != nil {
			t.Errorf("expected no error, got %v", err)
		}
		if !ok {
			t.Error("expected true, got false")
		}
	})

	t.Run("InsufficientSpaceEvenAfterPruning", func(t *testing.T) {
		signal := domain.RolloutSignal{ChannelID: "test-chan"}
		// 600 + 500 = 1100KB < 1200KB -> should fail
		freeBytes := int64(600 * 1024)    // 600KB
		updateSize := int64(1200 * 1024) // 1200KB

		ok, err := pruner.PrepareReservation(signal, freeBytes, updateSize)
		if err == nil {
			t.Error("expected error, got nil")
		}
		if ok {
			t.Error("expected false, got true")
		}
		if err.Error() != "READY_FAILURE: INSUFFICIENT_HEADROOM" {
			t.Errorf("unexpected error message: %v", err)
		}
	})
}

