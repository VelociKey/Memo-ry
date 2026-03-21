package main

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// Applyer represents the agent capable of installing or patching content.
type Applyer struct{}

// Install writes the full content to the target path.
func (a *Applyer) Install(targetPath string, content string) error {
	err := os.MkdirAll(filepath.Dir(targetPath), 0755)
	if err != nil {
		return err
	}
	// Normalize line endings to LF for internal processing consistency
	normalized := strings.ReplaceAll(content, "\r\n", "\n")
	return os.WriteFile(targetPath, []byte(normalized), 0644)
}

// Patch applies a simple line-based diff to an existing file.
// Format: 
// -LineContent (Remove)
// +LineContent (Add)
func (a *Applyer) Patch(targetPath string, diff string) error {
	content, err := os.ReadFile(targetPath)
	if err != nil {
		return err
	}

	lines := strings.Split(string(content), "\n")
	diffLines := strings.Split(strings.ReplaceAll(diff, "\r\n", "\n"), "\n")

	for _, d := range diffLines {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		op := d[0]
		val := d[1:]

		switch op {
		case '-':
			// Remove line (case-insensitive and trimmed comparison for robustness in prototype)
			var newLines []string
			for _, l := range lines {
				if strings.TrimSpace(l) != val {
					newLines = append(newLines, l)
				}
			}
			lines = newLines
		case '+':
			// Add line
			lines = append(lines, val)
		}
	}

	// Filter out any potential empty lines added by mistake
	var finalLines []string
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			finalLines = append(finalLines, l)
		}
	}

	return os.WriteFile(targetPath, []byte(strings.Join(finalLines, "\n")), 0644)
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if len(os.Args) < 4 {
		slog.Info("Usage: applyer [install|patch] <target_path> <payload_path>")
		os.Exit(1)
	}

	mode := os.Args[1]
	target := os.Args[2]
	payloadPath := os.Args[3]

	payload, err := os.ReadFile(payloadPath)
	if err != nil {
		slog.Info("Error reading payload:", "error", err)
		os.Exit(1)
	}

	agent := &Applyer{}
	switch mode {
	case "install":
		err = agent.Install(target, string(payload))
	case "patch":
		err = agent.Patch(target, string(payload))
	default:
		slog.Info("Unknown mode:", "key", mode)
		os.Exit(1)
	}

	if err != nil {
		slog.Info("Execution error:", "error", err)
		os.Exit(1)
	}

	slog.Info("Successfully executed  on", "key1", mode, "key2", target)
}
