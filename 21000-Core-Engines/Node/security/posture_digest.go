package security

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"
)

// PostureDigest calculates zero-knowledge compliance roots.
type PostureDigest struct{}

// GenerateCategorizedRoots produces a map of Merkle Roots for different security silos.
func (d *PostureDigest) GenerateCategorizedRoots(items map[string][]string) map[string]string {
	roots := make(map[string]string)
	
	for category, values := range items {
		roots[category] = d.calculateRoot(values)
	}
	
	return roots
}

// calculateRoot produces a deterministic hash of a list of strings (simplified Merkle).
func (d *PostureDigest) calculateRoot(items []string) string {
	if len(items) == 0 {
		return "EMPTY"
	}

	// Sort for determinism
	sort.Strings(items)
	
	var sb strings.Builder
	for _, item := range items {
		sb.WriteString(item)
	}
	
	hash := sha256.Sum256([]byte(sb.String()))
	return hex.EncodeToString(hash[:])
}

// VerifyFleetStability checks if the aggregated roots match the Hub's expectation.
func VerifyFleetStability(reported map[string]string, expected map[string]string) (bool, []string) {
	var failures []string
	stable := true
	
	for cat, expRoot := range expected {
		if reported[cat] != expRoot {
			stable = false
			failures = append(failures, cat)
		}
	}
	
	return stable, failures
}
