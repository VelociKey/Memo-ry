package domain_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSchemas(t *testing.T) {
	// Find jebnf-lint
	lintPath := filepath.Join("..", "..", "..", "..", "..", "00SDLC", "OlympusForge", "82000-Toolchain-Fleet", "bin", "jebnf-lint.exe")
	if runtime.GOOS != "windows" {
		lintPath = filepath.Join("..", "..", "..", "..", "..", "00SDLC", "OlympusForge", "82000-Toolchain-Fleet", "bin", "jebnf-lint")
	}

	// Verify lint tool exists
	if _, err := os.Stat(lintPath); err != nil {
		t.Skipf("jebnf-lint not found at %s, skipping schema validation tests", lintPath)
	}

	absLintPath, _ := filepath.Abs(lintPath)
	schemaDir, _ := filepath.Abs(filepath.Join("..", "..", "..", "80000-System-Governance", "schemas"))

	tests := []struct {
		name   string
		schema string
		data   string
	}{
		{
			name:   "ChannelManifest",
			schema: "channel_manifest.schema.jebnf",
			data: `
ChannelManifest {
    ID = "CHAN-001"
    Name = "CoreApp"
    Family = "MEMO"
    DistributionType = "ROLLOUT"
    SecurityFacets [ "ENC", "ZK" ]
    AuthMatchingTags {
        tier = "alpha"
    }
    Publisher {
        Author = "architect"
        TimeZulu = "2026-03-16T15:43:00Z"
        ProducedAt = "fleet-forge"
        Signature = "sig-123"
        SignatureType = "ED25519"
    }
    CurrentVersion = "v1.0.0"
    ContentHash = "sha256:..."
    DiffRetentionCount = 5
    ArchivedVersions [ "v0.9.0" ]
    Execution {
        Agency = "Text-Diff"
        AgencyArgs {
            p1 = "v1"
        }
        HealthProbe {
            ProbeAgency = "HTTP"
            ProbeArgs {
                port = "8080"
            }
        }
    }
    ActivationTime = "2026-03-16T18:00:00Z"
    Dependencies {
        libc = ">=2.31"
    }
    MerkleRoot = "root-hash"
}
`,
		},
		{
			name:   "NodeGovernance",
			schema: "node_governance.schema.jebnf",
			data: `
NodeGovernance {
    NodeID = "node-123"
    Roles [ "Hub", "Relay" ]
    TunerConfig {
        AutoUpdate = true
    }
}
`,
		},
		{
			name:   "RolloutSignal",
			schema: "rollout_signal.schema.jebnf",
			data: `
RolloutSignal {
    ChannelID = "core-app"
    TargetVersion = "v1.2.3"
    Command = "PREPARE"
    QuorumThreshold = 80
    ExpirationZulu = "2026-03-16T20:00:00Z"
}
`,
		},
		{
			name:   "SignedEnvelope",
			schema: "signed_envelope.schema.jebnf",
			data: `
SignedEnvelope {
    OriginatorID = "hub-1"
    TargetAllowList [ "node-1", "node-2" ]
    PayloadHash = "sha256:abc..."
    ExpirationZulu = "2026-03-17T00:00:00Z"
    Signature = "sig..."
    BlockMapHashes [ "h1", "h2" ]
    MerkleRoot = "root..."
    InnerSignatureHash = "inner..."
}
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Write data to temp file
			tmpData := filepath.Join(t.TempDir(), "data.jebnf")
			if err := os.WriteFile(tmpData, []byte(tt.data), 0644); err != nil {
				t.Fatalf("failed to write temp data: %v", err)
			}

			schemaPath := filepath.Join(schemaDir, tt.schema)
			cmd := exec.Command(absLintPath, schemaPath, tmpData)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Errorf("Validation FAILED for %s:\nOutput: %s\nError: %v", tt.name, string(output), err)
			} else {
				t.Logf("Validation PASSED for %s", tt.name)
			}
		})
	}
}
