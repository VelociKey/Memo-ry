package tuner_test

import (
	"testing"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Tuner"
)

func TestSignalingGate(t *testing.T) {
	gate := tuner.NewSignalingGate()

	t.Run("SignalPause", func(t *testing.T) {
		// Just ensure it doesn't panic as it only logs for now
		gate.SignalPause("test-channel", "unit-test")
	})

	t.Run("SignalResume", func(t *testing.T) {
		gate.SignalResume("test-channel")
	})

	t.Run("ReportProgress", func(t *testing.T) {
		gate.ReportProgress("test-channel", 50)
	})

	t.Run("ReportStatus", func(t *testing.T) {
		gate.ReportStatus("test-channel", "Testing", map[string]string{"key": "value"})
	})
}

