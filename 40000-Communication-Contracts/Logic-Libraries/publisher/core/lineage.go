package core

import (
	"fmt"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/domain"
)

// LineageValidator handles the validation of version transition chains.
type LineageValidator struct{}

// ValidateChain ensures that a path exists from currentVersion to targetVersion
// using the provided set of intermediate deltas.
func (v *LineageValidator) ValidateChain(currentVersion, targetVersion string, deltas []*domain.ReleaseDelta) error {
	if currentVersion == targetVersion {
		return nil
	}

	// Simple linear chain validation for Phase 2 POV.
	// We look for a delta where Source == currentVersion, update currentVersion to Target,
	// and repeat until we reach targetVersion.
	
	cursor := currentVersion
	visited := make(map[string]bool)

	for cursor != targetVersion {
		if visited[cursor] {
			return fmt.Errorf("circular lineage detected at version %s", cursor)
		}
		visited[cursor] = true

		found := false
		for _, d := range deltas {
			if d.SourceVersion == cursor {
				cursor = d.TargetVersion
				found = true
				break
			}
		}

		if !found {
			return fmt.Errorf("broken lineage chain: no delta found for version %s", cursor)
		}
	}

	return nil
}
