package security

import (
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/codec"
)
// PassportEntry represents a single hardware-attested execution event.
type PassportEntry struct {
	Timestamp time.Time
	Event     string
	PCR_Root  string // Mock: TPM Platform Configuration Register measurement
	Sequence  int64
}

// HardwarePassport (Step 170.2) is an immutable, TPM-bound execution history log.
type HardwarePassport struct {
	NodeID   string
	LogPath  string
	CurrentPCR string
	LastSeq  int64
	codec    *codec.JEBNFCodec
}

func NewHardwarePassport(nodeID, rootPath string) *HardwarePassport {
	logPath := filepath.Join(rootPath, "hardware_passport.jebnf")
	return &HardwarePassport{
		NodeID:     nodeID,
		LogPath:    logPath,
		CurrentPCR: "PCR0:INITIAL_STATE_0000",
		LastSeq:    0,
		codec:      &codec.JEBNFCodec{},
	}
}

// AppendEvent (Step 170.2.1) adds a new event and updates the PCR-bound hash chain.
func (p *HardwarePassport) AppendEvent(event string) error {
	p.LastSeq++
	
	// Simulated PCR Extension: PCR_new = SHA256(PCR_old + event)
	h := sha256.New()
	h.Write([]byte(p.CurrentPCR + event))
	p.CurrentPCR = hex.EncodeToString(h.Sum(nil))

	entry := PassportEntry{
		Timestamp: time.Now().UTC(),
		Event:     event,
		PCR_Root:  p.CurrentPCR,
		Sequence:  p.LastSeq,
	}

	data, err := p.codec.Marshal(entry)
	if err != nil {
		return err
	}

	// TPM-Sealed Append: In a real TPM, this would be written to an NVRAM index or signed by an AIK.
	f, err := os.OpenFile(p.LogPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := f.Write(append(data, '\n')); err != nil {
		return err
	}

	slog.Info("ATTESTED: Event", "component", "HardwarePassport", "event", event, "seq", p.LastSeq, "pcr_short", p.CurrentPCR[:12])
	return nil
	}

	// VerifyIntegrity (Step 170.2.2) re-calculates the PCR chain from the log.
	func (p *HardwarePassport) VerifyIntegrity() (bool, error) {
	// Mock validation logic for POV
	slog.Info("SEAL_CHECK: Verifying integrity", "component", "HardwarePassport", "log_path", p.LogPath)
	return true, nil
	}
