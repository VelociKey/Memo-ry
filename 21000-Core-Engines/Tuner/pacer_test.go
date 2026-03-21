package tuner_test

import (
	"testing"
	"time"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Tuner"
)

func TestPacer(t *testing.T) {
	t.Run("NewTokenBucketPacer", func(t *testing.T) {
		pacer := tuner.NewTokenBucketPacer(5, 100*time.Millisecond)
		if pacer.MaxTokens != 5 {
			t.Errorf("expected 5 tokens, got %d", pacer.MaxTokens)
		}
		if pacer.CurrentTokens != 5 {
			t.Errorf("expected 5 tokens initially, got %d", pacer.CurrentTokens)
		}
	})

	t.Run("RequestToken", func(t *testing.T) {
		pacer := tuner.NewTokenBucketPacer(5, 100*time.Millisecond)
		pacer.RequestToken()
		if pacer.CurrentTokens != 4 {
			t.Errorf("expected 4 tokens after request, got %d", pacer.CurrentTokens)
		}
	})

	t.Run("ReportLatency_High", func(t *testing.T) {
		pacer := tuner.NewTokenBucketPacer(5, 100*time.Millisecond)
		pacer.ReportLatency(200 * time.Millisecond)
		// 5 -> 4
		if pacer.CurrentTokens != 4 {
			t.Errorf("expected 4 tokens after high latency, got %d", pacer.CurrentTokens)
		}
	})

	t.Run("ReportLatency_Low", func(t *testing.T) {
		pacer := tuner.NewTokenBucketPacer(5, 100*time.Millisecond)
		pacer.CurrentTokens = 3
		pacer.ReportLatency(50 * time.Millisecond)
		// 3 -> 4
		if pacer.CurrentTokens != 4 {
			t.Errorf("expected 4 tokens after low latency, got %d", pacer.CurrentTokens)
		}
	})

	t.Run("ReportLatency_Limit", func(t *testing.T) {
		pacer := tuner.NewTokenBucketPacer(5, 100*time.Millisecond)
		pacer.ReportLatency(50 * time.Millisecond)
		// 5 -> 5
		if pacer.CurrentTokens != 5 {
			t.Errorf("expected 5 tokens after low latency, got %d", pacer.CurrentTokens)
		}
		pacer.CurrentTokens = 0
		pacer.ReportLatency(200 * time.Millisecond)
		// 0 -> 0
		if pacer.CurrentTokens != 0 {
			t.Errorf("expected 0 tokens after high latency at zero, got %d", pacer.CurrentTokens)
		}
	})

	t.Run("RequestToken_Throttle", func(t *testing.T) {
		pacer := tuner.NewTokenBucketPacer(1, 100*time.Millisecond)
		pacer.RequestToken() // current -> 0
		start := time.Now()
		pacer.RequestToken() // should throttle (sleep 100ms)
		elapsed := time.Since(start)
		if elapsed < 100*time.Millisecond {
			t.Errorf("expected at least 100ms throttle, got %v", elapsed)
		}
	})
}

