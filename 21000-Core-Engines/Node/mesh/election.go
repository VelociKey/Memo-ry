package mesh

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"olympus.fleet/00SDLC/OlympusFabric/A2A/transport"
	"olympus.fleet/00SDLC/OlympusGrammar/20000-Context-Bridges/210-OlympusGrammar/P0100-Identity/120-IR"
)

// Role defines the election state of a node.
type ElectionRole string

const (
	RoleFollower ElectionRole = "Follower"
	RoleShadow   ElectionRole = "Shadow"
	RolePrimary  ElectionRole = "Primary"
)

// SupernodeElection manages the local LAN election state.
type SupernodeElection struct {
	NodeID        string
	CurrentRole   ElectionRole
	PrimaryID     string
	ShadowID      string
	mu            sync.Mutex
	lastHeartbeat time.Time
	Dialer        *transport.Dialer
	Peers         []string // Peer addresses for heartbeats
}

func NewSupernodeElection(nodeID string, d *transport.Dialer) *SupernodeElection {
	return &SupernodeElection{
		NodeID:      nodeID,
		CurrentRole: RoleFollower,
		Dialer:      d,
		Peers:       []string{},
	}
}

// StartElection initiates or participates in a local mesh election.
func (e *SupernodeElection) StartElection(ctx context.Context) {
	slog.Info("starting election participation", "component", "Election", "nodeID", e.NodeID)
	
	// Start heartbeat loop if Primary
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				e.mu.Lock()
				isPrimary := e.CurrentRole == RolePrimary
				e.mu.Unlock()
				
				if isPrimary {
					e.broadcastHeartbeat(ctx)
				}
			}
		}
	}()
}

func (e *SupernodeElection) broadcastHeartbeat(ctx context.Context) {
        for _, peer := range e.Peers {
                go func(addr string) {
                        slog.Debug("Dialing peer for heartbeat", "addr", addr)
                        sess, err := e.Dialer.Dial(ctx, addr)
                        if err != nil {
                                slog.Error("Failed to dial peer for heartbeat", "addr", addr, "error", err)
                                return
                        }
                        defer sess.CloseWithError(0, "")    

                        str, err := sess.OpenStream(ctx)    
                        if err != nil {
                                slog.Error("Failed to open stream for heartbeat", "addr", addr, "error", err)
                                return
                        }
                        defer str.Close()

                        node := ir.NewNode(ir.NodeAttribute)
                        node.SetAttribute("name", "Heartbeat")

                        idNode := ir.NewNode(ir.NodeAttribute)
                        idNode.SetAttribute("name", "SenderID")
                        iv := ir.NewNode(ir.NodeValue)      
                        iv.SetAttribute("value", e.NodeID)  
                        idNode.AddChild(iv)

                        node.AddChild(idNode)
                        err = str.Writejebnf(node)
                        if err != nil {
                                slog.Error("Failed to write heartbeat", "addr", addr, "error", err)
                        } else {
                                slog.Debug("Heartbeat sent", "addr", addr)
                        }
                }(peer)
        }
}
// HandleHeartbeat processes signals from the Primary.
func (e *SupernodeElection) HandleHeartbeat(senderID string) {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.lastHeartbeat = time.Now()
	if senderID != e.PrimaryID {
		slog.Info("New Primary detected", "component", "Election", "primaryID", senderID)
		e.PrimaryID = senderID
	}
}

// CheckFailover verifies if the Shadow needs to take over.
func (e *SupernodeElection) CheckFailover() bool {
	e.mu.Lock()
	defer e.mu.Unlock()

	if e.CurrentRole == RoleShadow && time.Since(e.lastHeartbeat) > 1*time.Second {
		slog.Info("Primary Timeout! Shadow promoting to PRIMARY", "component", "Election")
		e.CurrentRole = RolePrimary
		e.PrimaryID = e.NodeID
		return true
	}
	return false
}

// GetWANRequestPermission returns true if this node is allowed to talk to the Hub.
func (e *SupernodeElection) GetWANRequestPermission() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.CurrentRole == RolePrimary
}
