package agencies

import (
	"bytes"
	"fmt"
	"strings"
)

// StandardTextAgency implements the boundary.Agency interface for line-based text.
type StandardTextAgency struct{}

func (a *StandardTextAgency) Name() string { return "Text-Diff" }

// GenerateDelta produces a git-style line diff between two text blobs.
func (a *StandardTextAgency) GenerateDelta(oldContent, newContent []byte) ([]byte, error) {
	oldLines := strings.Split(string(oldContent), "\n")
	newLines := strings.Split(string(newContent), "\n")

	var diff bytes.Buffer
	
	// Naive differ for Phase 2 POV - just finds adds/removes
	// In a real agency, this would be a more sophisticated LCS or Myers diff.
	
	oldMap := make(map[string]bool)
	for _, l := range oldLines {
		oldMap[strings.TrimSpace(l)] = true
	}

	newMap := make(map[string]bool)
	for _, l := range newLines {
		newMap[strings.TrimSpace(l)] = true
	}

	// Removals
	for _, l := range oldLines {
		trim := strings.TrimSpace(l)
		if trim != "" && !newMap[trim] {
			fmt.Fprintf(&diff, "-%s\n", trim)
		}
	}

	// Additions
	for _, l := range newLines {
		trim := strings.TrimSpace(l)
		if trim != "" && !oldMap[trim] {
			fmt.Fprintf(&diff, "+%s\n", trim)
		}
	}

	return diff.Bytes(), nil
}

// ApplyDelta applies the line-based diff to the old content.
func (a *StandardTextAgency) ApplyDelta(oldContent, delta []byte) ([]byte, error) {
	lines := strings.Split(string(oldContent), "\n")
	diffLines := strings.Split(string(delta), "\n")

	for _, d := range diffLines {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		op := d[0]
		val := d[1:]

		switch op {
		case '-':
			var newLines []string
			for _, l := range lines {
				if strings.TrimSpace(l) != val {
					newLines = append(newLines, l)
				}
			}
			lines = newLines
		case '+':
			lines = append(lines, val)
		}
	}

	return []byte(strings.Join(lines, "\n")), nil
}
