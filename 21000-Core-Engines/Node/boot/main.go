package main

import (
	"log/slog"
	"os"
	"os/exec"
	"time"
)

// memo-boot: The Minimalist Bootstrap Wrapper
// Responsibility: Monitor memo-node and perform atomic binary swaps on Windows.
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	nodePath := "memo-node.exe"
	nextPath := "memo-node.next"
	backupPath := "memo-node.old"

	slog.Info("=== MEMO-BOOT: Active Lifecycle Monitor ===", "component", "Boot")

	for {
		// 1. Check for update
		if _, err := os.Stat(nextPath); err == nil {
			slog.Info("Update detected. Performing atomic swap", "component", "Boot")

			// Backup current
			if _, err := os.Stat(nodePath); err == nil {
				os.Remove(backupPath)
				os.Rename(nodePath, backupPath)
			}

			// Move next to current
			if err := os.Rename(nextPath, nodePath); err != nil {
				slog.Error("Swap FAILED. Restoring backup", "component", "Boot", "error", err)
				os.Rename(backupPath, nodePath)
			} else {
				slog.Info("Swap SUCCESS", "component", "Boot")
			}
		}

		// 2. Launch Node
		slog.Info("Launching node", "component", "Boot", "node_path", nodePath)
		cmd := exec.Command("./" + nodePath)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Start(); err != nil {
			slog.Error("Execution error. Retrying in 5s", "component", "Boot", "error", err)
			time.Sleep(5 * time.Second)
			continue
		}

		// 3. Monitor until exit
		cmd.Wait()
		slog.Info("Node exited. Checking for updates or restarting", "component", "Boot")
		time.Sleep(1 * time.Second)
	}
}
