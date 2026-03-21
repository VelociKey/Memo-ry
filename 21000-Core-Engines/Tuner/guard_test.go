package tuner_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Tuner"
	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

func TestTimeoutGuard_ExecuteWithTimeout(t *testing.T) {
	g := tuner.NewTimeoutGuard()
	ctx := context.Background()
	hash := "test-hash"

	t.Run("Success", func(t *testing.T) {
		err := g.ExecuteWithTimeout(ctx, hash, time.Second, func(ctx context.Context) error {
			return nil
		})
		if err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
		if g.IsQuarantined(hash) {
			t.Fatal("expected not quarantined")
		}
	})

	t.Run("FunctionError", func(t *testing.T) {
		err := g.ExecuteWithTimeout(ctx, "error-hash", time.Second, func(ctx context.Context) error {
			return errors.New("fn error")
		})
		if err == nil {
			t.Fatal("expected error, got nil")
		}
		if !g.IsQuarantined("error-hash") {
			t.Fatal("expected quarantined")
		}
	})

	t.Run("Timeout", func(t *testing.T) {
		err := g.ExecuteWithTimeout(ctx, "timeout-hash", 10*time.Millisecond, func(ctx context.Context) error {
			time.Sleep(50 * time.Millisecond)
			return nil
		})
		if err == nil {
			t.Fatal("expected timeout error, got nil")
		}
		if !g.IsQuarantined("timeout-hash") {
			t.Fatal("expected quarantined")
		}
	})

	t.Run("AlreadyQuarantined", func(t *testing.T) {
		g.Quarantine("blocked-hash")
		err := g.ExecuteWithTimeout(ctx, "blocked-hash", time.Second, func(ctx context.Context) error {
			return nil
		})
		if err == nil {
			t.Fatal("expected error for quarantined hash, got nil")
		}
	})
}

func TestTimeoutGuard_ClearQuarantine(t *testing.T) {
	g := tuner.NewTimeoutGuard()
	hash := "quarantine-hash"
	g.Quarantine(hash)

	t.Run("MissingToken", func(t *testing.T) {
		err := g.ClearQuarantine(hash, nil)
		if err == nil {
			t.Fatal("expected error for missing token, got nil")
		}
		if !g.IsQuarantined(hash) {
			t.Fatal("expected still quarantined")
		}
	})

	t.Run("Success", func(t *testing.T) {
		token := &domain.OverruleToken{}
		err := g.ClearQuarantine(hash, token)
		if err != nil {
			t.Fatalf("expected nil, got %v", err)
		}
		if g.IsQuarantined(hash) {
			t.Fatal("expected not quarantined anymore")
		}
	})
}

