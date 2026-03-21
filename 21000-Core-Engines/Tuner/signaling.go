package tuner

import (
	"log/slog"
)

// SignalingGate manages the reverse feedback loop to the Hub.
// It simulates QUIC stream priority signals and progress beacons.
type SignalingGate struct {
	// In a real impl, this would hold a Connect RPC client to the Hub.
}

func NewSignalingGate() *SignalingGate {
	return &SignalingGate{}
}

// SignalPause commands the Hub to pause the current channel stream.
func (g *SignalingGate) SignalPause(channelID string, reason string) {
	slog.Info("SIGNAL: PAUSE channel", "component", "QUIC", "channelID", channelID, "reason", reason)
}

// SignalResume commands the Hub to resume the current channel stream.
func (g *SignalingGate) SignalResume(channelID string) {
	slog.Info("SIGNAL: RESUME channel", "component", "QUIC", "channelID", channelID)
}

// ReportProgress signals the current transfer completion percentage.
func (g *SignalingGate) ReportProgress(channelID string, percent int) {
	slog.Info("Channel Progress", "component", "BEACON", "channelID", channelID, "percent", percent)
}

// ReportStatus logs detailed internal agency diagnostics.
func (g *SignalingGate) ReportStatus(channelID string, status string, context map[string]string) {
	slog.Info("Channel Status", "component", "DIAG", "channelID", channelID, "status", status, "context", context)
}
