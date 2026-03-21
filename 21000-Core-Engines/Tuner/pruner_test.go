package tuner_test

import (
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Tuner"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

func TestPruningEngine(t *testing.T) {
	pe := tuner.NewPruningEngine("/tmp/cas")

	t.Run("SquashLineage", func(t *testing.T) {
		err := pe.SquashLineage("test-channel", "v1.0", []string{"v0.1", "v0.2"})
		if err != nil {
			t.Errorf("SquashLineage failed: %v", err)
		}
	})

	t.Run("EvaluatePressure", func(t *testing.T) {
		tests := []struct {
			usage    int64
			limit    int64
			expected bool
		}{
			{80, 100, false},
			{90, 100, false},
			{91, 100, true},
			{95, 100, true},
		}

		for _, tc := range tests {
			result := pe.EvaluatePressure(tc.usage, tc.limit)
			if result != tc.expected {
				t.Errorf("EvaluatePressure(%d, %d) = %v; want %v", tc.usage, tc.limit, result, tc.expected)
			}
		}
	})

	t.Run("PredictivePrune", func(t *testing.T) {
		signal := domain.RolloutSignal{
			ChannelID:     "test-channel",
			TargetVersion: "v1.1",
		}

		// Required bytes is 1MB in code.
		pe.PredictivePrune(signal, 512*1024)   // Insufficient (0.5 MB)
		pe.PredictivePrune(signal, 2*1024*1024) // Sufficient (2 MB)
	})
}

