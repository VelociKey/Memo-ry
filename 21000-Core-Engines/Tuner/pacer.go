package tuner

import (
	"log/slog"
	"time"
)

// TokenBucketPacer manages concurrency based on IO Latency backpressure.
type TokenBucketPacer struct {
	MaxTokens        int
	CurrentTokens    int
	LatencyThreshold time.Duration
}

func NewTokenBucketPacer(max int, threshold time.Duration) *TokenBucketPacer {
	return &TokenBucketPacer{
		MaxTokens:        max,
		CurrentTokens:    max, // Start full
		LatencyThreshold: threshold,
	}
}

// RequestToken blocks until a token is available or backpressure subsides.
// In a real system, this would use a cond var or channel.  
func (p *TokenBucketPacer) RequestToken() {
	// Simple simulation: if tokens < 0, wait.
	if p.CurrentTokens <= 0 {
		slog.Info("Throttling due to load", "component", "Pacer")
		time.Sleep(100 * time.Millisecond)
	}
	p.CurrentTokens--
}

// ReportLatency feeds back the observed IO duration to adjust the bucket.
func (p *TokenBucketPacer) ReportLatency(duration time.Duration) {
	if duration > p.LatencyThreshold {
		// High latency: Reduce capacity (Backoff)  
		if p.CurrentTokens > 0 {
			p.CurrentTokens--
		}
		slog.Info("High Latency detected", "component", "Pacer", "latency", duration, "tokens", p.CurrentTokens)
	} else {
		// Healthy: Refill
		if p.CurrentTokens < p.MaxTokens {
			p.CurrentTokens++
		}
	}
}
