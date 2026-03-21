package domain

import "time"

// ChannelManifest represents the state and governance of a distribution channel.
type ChannelManifest struct {
	ID               string            `jebnf:"ID"`
	Name             string            `jebnf:"Name"`
	Family           string            `jebnf:"Family"`
	DistributionType string            `jebnf:"DistributionType"`
	SecurityFacets   []string          `jebnf:"SecurityFacets"`
	AuthMatchingTags map[string]string `jebnf:"AuthMatchingTags"`
	Publisher        PublisherMetadata `jebnf:"Publisher"`
	CurrentVersion   string            `jebnf:"CurrentVersion"`
	ContentHash      string            `jebnf:"ContentHash"`
	DiffRetention    int               `jebnf:"DiffRetentionCount"`
	ArchivedVersions []string          `jebnf:"ArchivedVersions"`
	Execution        ExecutionConfig   `jebnf:"Execution"`
	Dependencies     map[string]string `jebnf:"Dependencies"`

	// --- Phase 6: Resiliency & Enterprise Lifecycle ---
	ActivationTime time.Time `jebnf:"ActivationTime"` // Scheduled local time for atomic swap

	// --- Phase 10: Merkle Scaling ---
	MerkleRoot     string `jebnf:"MerkleRoot"` // Root of the 4KB chunk tree
}

type PublisherMetadata struct {
	Author        string    `jebnf:"Author"`
	TimeZulu      time.Time `jebnf:"TimeZulu"`
	ProducedAt    string    `jebnf:"ProducedAt"`
	Signature     string    `jebnf:"Signature"`
	SignatureType string    `jebnf:"SignatureType"`
}

type ExecutionConfig struct {
	Agency     string            `jebnf:"Agency"`
	AgencyArgs map[string]string `jebnf:"AgencyArgs"`
	
	// --- Phase 7: Sovereign Health ---
	HealthProbe ProbeConfig `jebnf:"HealthProbe"`
}

type ProbeConfig struct {
	ProbeAgency string            `jebnf:"ProbeAgency"` // e.g., "HTTP-Probe", "Process-Probe"
	ProbeArgs   map[string]string `jebnf:"ProbeArgs"`
}

// Subscription represents the contract between an endpoint and the Hub.
type Subscription struct {
	EndpointID             string    `jebnf:"EndpointID"`
	ChannelID              string    `jebnf:"ChannelID"`
	CurrentLocalVersion    string    `jebnf:"CurrentLocalVersion"`
	TargetVersion          string    `jebnf:"TargetVersion"`
	PollingIntervalSeconds int       `jebnf:"PollingIntervalSeconds"`
	SupportedAgencies      []string  `jebnf:"SupportedAgencies"`
	PreferredCompression   string    `jebnf:"PreferredCompression"`
	LastCheckZulu          time.Time `jebnf:"LastCheckZulu"`
	Status                 string    `jebnf:"Status"`
}

// ReleaseDelta details the transition between two versions.
type ReleaseDelta struct {
	SourceVersion     string            `jebnf:"SourceVersion"`
	TargetVersion     string            `jebnf:"TargetVersion"`
	DeltaHash         string            `jebnf:"DeltaHash"`
	TotalSizePayload  int               `jebnf:"TotalSizePayload"`
	RequiredAgency    string            `jebnf:"RequiredAgency"`
	AgencyArguments   map[string]string `jebnf:"AgencyArguments"`
	TargetContentHash string            `jebnf:"TargetContentHash"`

	// --- Phase 6: Resumption ---
	ByteOffset int `jebnf:"ByteOffset"` // For partial resumption support
}

// ReleaseChain bundles multiple deltas for a sequential upgrade.
type ReleaseChain struct {
	FromVersion    string          `jebnf:"FromVersion"`
	ToVersion      string          `jebnf:"ToVersion"`
	Deltas         []*ReleaseDelta `jebnf:"Deltas"`
	TotalChainSize int             `jebnf:"TotalChainSize"` // For pre-flight storage check
}

// TelemetryRecord captures activity details from an endpoint.
type TelemetryRecord struct {
	EndpointID     string    `jebnf:"EndpointID"`
	ChannelID      string    `jebnf:"ChannelID"`
	AppliedVersion string    `jebnf:"AppliedVersion"`
	Status         string    `jebnf:"Status"`
	StartZulu      time.Time `jebnf:"StartZulu"`
	StopZulu       time.Time `jebnf:"StopZulu"`
	HashVerified   bool      `jebnf:"HashVerified"`
	Category       string    `jebnf:"Category"`
	ErrorCode      string    `jebnf:"ErrorCode"`
	ErrorMessage   string    `jebnf:"ErrorMessage"`
	
	// Posture Telemetry
	AgencyVersion  string    `jebnf:"AgencyVersion"`
	Posture        Posture   `jebnf:"Posture"`

	// --- Phase 6: Rollback & Healing ---
	RollbackTriggered bool   `jebnf:"RollbackTriggered"`
	DriftDetected     bool   `jebnf:"DriftDetected"`

	// --- Phase 10: Sandboxing ---
	SandboxViolation bool   `jebnf:"SandboxViolation"`
	SandboxReason    string `jebnf:"SandboxReason"`

	// --- Phase 12: ZK Posture ---
	CategorizedRoots map[string]string `jebnf:"CategorizedRoots"` // map[Category]MerkleRoot

	// --- Phase 15: Infrastructure Intelligence ---
	BitRotOffsets []int64           `jebnf:"BitRotOffsets"` // Physical failure mapping
	HardwareInfo  map[string]string `jebnf:"HardwareInfo"`  // Model/Serial/Vendor
}

type Posture struct {
	OS           string   `jebnf:"OS"`
	Arch         string   `jebnf:"Arch"`
	Installed    []string `jebnf:"InstalledPackages"`
	RiskFactors  []string `jebnf:"RiskFactors"`
}

// ExportDump represents a unified USB-stick payload containing manifest and binaries.
type ExportDump struct {
	Manifest ChannelManifest `jebnf:"Manifest"`
	Entries  []ExportEntry   `jebnf:"Entries"`
	Envelope SignedEnvelope  `jebnf:"Envelope"` // Hardware-bound security
	
	// --- Phase 14: Physical Scaling ---
	AuditLog AuditLog `jebnf:"AuditLog"`
}

// ExportEntry represents a single binary variant within the dump.
type ExportEntry struct {
	Version   string `jebnf:"Version"`
	OS        string `jebnf:"OS"`
	Arch      string `jebnf:"Arch"`
	Payload   []byte `jebnf:"Payload"`
	Signature string `jebnf:"Signature"`
}

// --- Phase 5: Hardware-Bound Trust Models ---

// HardwareIdentity represents the unique TPM-backed identity of a node.
type HardwareIdentity struct {
	SVID      string    `jebnf:"SVID"`      // SPIFFE ID
	PublicKey string    `jebnf:"PublicKey"` // PEM encoded
	IssuedAt  time.Time `jebnf:"IssuedAt"`
}

// SignedEnvelope binds air-gap payloads to specific target identities.
type SignedEnvelope struct {
	OriginatorID    string    `jebnf:"OriginatorID"`
	TargetAllowList []string  `jebnf:"TargetAllowList"`
	PayloadHash     string    `jebnf:"PayloadHash"`
	ExpirationZulu  time.Time `jebnf:"ExpirationZulu"`
	Signature       string    `jebnf:"Signature"`
	
	// --- Phase 8: Bitwise Integrity ---
	BlockMapHashes  []string  `jebnf:"BlockMapHashes"` // Ordered SHA-256 chunks

	// --- Phase 10: Merkle Root ---
	MerkleRoot      string    `jebnf:"MerkleRoot"`

	// --- Phase 15: Recursive Governance ---
	InnerSignatureHash string `jebnf:"InnerSignatureHash"` // Non-Repudiation Chain binding
}

// NodeGovernance defines the active roles for a MEMO-Node.
type NodeGovernance struct {
	NodeID      string   `jebnf:"NodeID"`
	Roles       []string `jebnf:"Roles"`       // "Hub", "Relay", "Tuner"
	TunerConfig struct {
		AutoUpdate bool `jebnf:"AutoUpdate"`
	} `jebnf:"TunerConfig"`
}

// --- Phase 8: Quarantine & Safety ---

type QuarantineStore struct {
	FailedHashes []string `jebnf:"FailedHashes"`
}

type OverruleToken struct {
	TargetHash string    `jebnf:"TargetHash"`
	ExpiresAt  time.Time `jebnf:"ExpiresAt"`
	Signature  string    `jebnf:"Signature"`
}

// --- Phase 9: Fleet Orchestration ---

type RolloutSignal struct {
	ChannelID      string    `jebnf:"ChannelID"`
	TargetVersion  string    `jebnf:"TargetVersion"`
	Command        string    `jebnf:"Command"` // "PREPARE" or "COMMIT"
	QuorumThresh   int       `jebnf:"QuorumThreshold"` // e.g. 80%
	ExpirationZulu time.Time `jebnf:"ExpirationZulu"`
}

// --- Phase 11: Mesh Resiliency ---

type MeshSignal struct {
	Type       string `jebnf:"Type"` // "NEED_CHUNK", "OFFER_CHUNK"
	MerkleRoot string `jebnf:"MerkleRoot"`
	ChunkIndex int    `jebnf:"ChunkIndex"`
	SenderSVID string `jebnf:"SenderSVID"`
}

type PeerOffer struct {
	ChunkHash   string   `jebnf:"ChunkHash"`
	MerkleProof []string `jebnf:"MerkleProof"` // Sibling hashes
	LatencyMs   int64    `jebnf:"LatencyMs"`
}

// --- Phase 14: Physical Sovereignty (Boeing 787 Scale) ---

type AuditLog struct {
	SatchelID string       `jebnf:"SatchelID"`
	Entries   []AuditEntry `jebnf:"Entries"`
}

type AuditEntry struct {
	NodeSVID  string    `jebnf:"NodeSVID"`
	Timestamp time.Time `jebnf:"Timestamp"`
	Action    string    `jebnf:"Action"` // "INSERTED", "VERIFIED", "PULLED"
	Signature string    `jebnf:"Signature"` // Signed by Node TPM
}
