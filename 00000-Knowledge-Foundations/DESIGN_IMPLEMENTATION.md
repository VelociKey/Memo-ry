# MEMO-RY: Design & Implementation (CYC-151)

## 1. Technical Vision
The MEMO-RY system serves as the fleet's resilient content distribution and background patching engine. CYC-151 established the "Proof of Viability" (POV) for two critical assumptions:
1. **Transport Sovereignty**: Utilizing Connect RPC with a custom jeBNF-to-Go codec, bypassing Protobuf entirely.
2. **Deterministic Patching**: Implementing an edge-side "Agent" capable of both full physical instantiation and line-based diff application.

## 2. Architectural Components (Phase 0)

### 2.1 Component Overview
The following diagram illustrates the high-level relationship between the three primary MEMO-RY modules:

```mermaid
graph TD
    subgraph "Sovereign Hub"
        H[Hub Engine] --> CM[Channel Manifest]
    end
    
    subgraph "Publisher SDK"
        P[Publisher] -->|Generates| D[Diff/Full Payload]
        D -->|Registers| H
    end
    
    subgraph "Edge Endpoint"
        A[Applyer Agent] -->|Polls| H
        H -->|Streams| J[jeBNF Payload]
        J -->|Decodes| A
        A -->|Installs/Patches| FS[Local Filesystem]
    end
```

### 2.2 Custom jeBNF Codec
- **Location**: `40000-Communication-Contracts/Logic-Libraries/codec`
- **Implementation**: `JEBNFCodec`
- **Logic**: Implements the `connect.Codec` interface. It performs direct serialization of Go maps to a jeBNF-compliant key-value string format (`Key = "Value";`).
- **Rationale**: Bypassing Protobuf ensures that the fleet's "Sovereign Grammar" (jeBNF) is the primary source of truth for all distributed metadata, maintaining language invariance.

### 2.3 Transport Spike (Connect RPC)
- **Location**: `90000-Enablement-Labs/90100-Execution-Points/prototype-spike`
- **Implementation**: A minimal HTTP/2 server and client utilizing `h2c`.
- **Validation**: Demonstrated successful `Ping/Echo` operations where the payload was marshaled as jeBNF, sent via Connect RPC, and unmarshaled back into Go structures on the receiving end.

```mermaid
sequenceDiagram
    participant C as Client (Gemini-CLI)
    participant RPC as Connect RPC (h2c)
    participant S as Server (PrototypeService)
    
    Note over C,S: Custom Codec: JEBNFCodec
    
    C->>RPC: Marshal(map[string]string) to jeBNF
    RPC->>S: POST /prototype.v1.PrototypeService/Ping
    S->>RPC: Unmarshal(jeBNF) to map[string]string
    S->>S: Process Logic (Echo)
    S->>RPC: Marshal(Response Map) to jeBNF
    RPC->>C: HTTP 200 OK (jeBNF Body)
    C->>C: Unmarshal(jeBNF) to map[string]string
```

### 2.4 The Applyer Agent
- **Location**: `90000-Enablement-Labs/90100-Execution-Points/applyer-agent`
- **Modes**:
    - **Install**: Performs a full write of a payload to a target path, ensuring directory existence.
    - **Patch**: Applies a simple line-based diff (`-` for removal, `+` for addition) to an existing file.
- **Verification Logic**: Verified by comparing artifacts generated in a source ephemeral area (`Area A`) against the results of the Agent's operations in a target area (`Area B`).

```mermaid
flowchart LR
    P[Payload] --> M{Mode?}
    M -->|Install| I[Full Write]
    M -->|Patch| PA[Apply Diff]
    
    I --> T[Target Area]
    PA -->|Read| T
    PA -->|Merge| PA
    PA -->|Write| T
    
    T --> V{Verification}
    V -->|Compare| S[Source Area]
    S -->|Identical| Success[SUCCESS]
    S -->|Differs| Fail[RETRY/FAIL]
```

## 3. Governance & Execution Models (CYC-152)

### 3.1 Agency Execution Model
MEMO-RY moves beyond static file types by designating an **Agency** for every distribution. An Agency is a composeable unit of logic responsible for the physical materialization of content.
- **Native Agencies**: MEMO-RY bundles standard agencies for `Text-Diff` (line-based) and `File-Transfer` (full copy).
- **Pluggable Agencies**: External consumers can define custom Agencies (e.g., `LLM-Parameter-Patcher`) which the endpoint must dynamically load and execute.

### 3.2 Multi-Faceted Governance
Channels are no longer simple streams; they are multi-faceted entities matched against endpoint capabilities:
- **Authorization Matching**: The Governance Plane performs matrix matching between `Channel Security Facets` (e.g., `trade-secret`, `family:fleet-ops`) and `Endpoint Identity Facets`.
- **Subscription Types**: Supports `Subscribable (Open)`, `Subscribable (Authenticated)`, and `Assigned` (forced deployment) modes.

## 4. Implementation Taxonomy
Adhering to `OlympusFabric` mandates, the workspace is organized via Library of Congress (LoC) blocks:
- `00000-Knowledge-Foundations`: Architectural intent and design records.
- `40000-Communication-Contracts`: Custom codecs and protocol bindings.
- `80000-System-Governance`: Standards, `.gitignore`, and mission definitions.
- `90000-Enablement-Labs`: Prototype spikes and experimental agent code.

## 5. External Inspiration (Reference Area)
The implementation was informed by the study of the following v1.0.0 stable repositories (March 2026):
- `a2aproject/A2A`: Core Agent2Agent protocol specifications.
- `a2aproject/a2a-go`: Go SDK for A2A.
- `connectrpc/connect-go`: Foundational transport layer.
*Note: These repositories are homed in `50RNDF/REPOS/` as read-only reference data.*
