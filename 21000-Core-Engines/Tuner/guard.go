package tuner

import (
        "context"
        "fmt"
        "log/slog"
        "sync"
        "time"

        "olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

// TimeoutGuard enforces execution deadlines and manages quarantine state.
type TimeoutGuard struct {
        quarantine []string
        mu         sync.Mutex
}

func NewTimeoutGuard() *TimeoutGuard {
        return &TimeoutGuard{
                quarantine: make([]string, 0),
        }
}

// ExecuteWithTimeout runs a function within a strict deadline.
// If it times out, the target hash is quarantined.
func (g *TimeoutGuard) ExecuteWithTimeout(ctx context.Context, targetHash string, timeout time.Duration, fn func(context.Context) error) error {
        // 1. Check Quarantine
        if g.IsQuarantined(targetHash) {
                slog.Error("version quarantined", "hash", targetHash)
                return fmt.Errorf("version %s is quarantined", targetHash)
        }
        // 2. Enforce Deadline
        childCtx, cancel := context.WithTimeout(ctx, timeout)
        defer cancel()

        done := make(chan error, 1)
        go func() {
                done <- fn(childCtx)
        }()

        select {
        case err := <-done:
                if err != nil {
                        g.Quarantine(targetHash)
                        return err
                }
                return nil
        case <-childCtx.Done():
                g.Quarantine(targetHash)
                return fmt.Errorf("execution timed out after %v", timeout)
        }
}

func (g *TimeoutGuard) Quarantine(hash string) {
        g.mu.Lock()
        defer g.mu.Unlock()
        g.quarantine = append(g.quarantine, hash)
        slog.Info("Quarantined hash", "component", "Guard", "hash", hash)
}

func (g *TimeoutGuard) IsQuarantined(hash string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, q := range g.quarantine {
		if q == hash {
			return true
		}
	}
	return false
}

func (g *TimeoutGuard) ClearQuarantine(hash string, token *domain.OverruleToken) error {
	// In a real impl, we'd verify the token signature here.
	// For POV, we just check if token is present.
	if token == nil {
		return fmt.Errorf("missing overrule token")
	}
	
	g.mu.Lock()
	defer g.mu.Unlock()
	
	var newQ []string
	for _, q := range g.quarantine {
		if q != hash {
			newQ = append(newQ, q)
		}
	}
	g.quarantine = newQ
	return nil
}
