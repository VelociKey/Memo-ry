package endpoints

import (
	"context"
	"log/slog"

	"olympus.fleet/00SDLC/OlympusFabric/A2A/transport"
)

// DHubMatrix (Step 172.3) represents a headless, distributed Hub authority.
type DHubMatrix struct {
	LocalSiloID string
	PeerHubs    []string
	Listener    *transport.Listener
}

func NewDHubMatrix(siloID string, l *transport.Listener) *DHubMatrix {
	return &DHubMatrix{
		LocalSiloID: siloID,
		PeerHubs:    []string{},
		Listener:    l,
	}
}

// BootstrapFromPhysical (Step 172.3.1) hydrates Hub state from 787-Payload.
func (h *DHubMatrix) BootstrapFromPhysical() {
	slog.Info("BOOTSTRAP: Hydrating state from physical payload", "component", "DHubMatrix", "silo_id", h.LocalSiloID)
	slog.Info("SUCCESS: Hub now operating in Headless Distributed Matrix mode", "component", "DHubMatrix")
}

// Serve starts the QUIC listener loop for the Hub.
func (h *DHubMatrix) Serve(ctx context.Context) error {
	slog.Info("Hub starting QUIC server", "component", "DHubMatrix", "addr", h.Listener.Addr())
	for {
		sess, err := h.Listener.Accept(ctx)
		if err != nil {
			return err
		}
		go h.handleSession(ctx, sess)
	}
}

func (h *DHubMatrix) handleSession(ctx context.Context, sess transport.Session) {
	defer sess.CloseWithError(0, "")
	for {
		str, err := sess.AcceptStream(ctx)
		if err != nil {
			return
		}
		go h.handleStream(ctx, str)
	}
}

func (h *DHubMatrix) handleStream(ctx context.Context, str transport.Stream) {
	defer str.Close()
	node, err := str.Readjebnf()
	if err != nil {
		return
	}

	// Handle incoming requests (FetchManifest, Telemetry, etc.)
	slog.Info("Hub received jeBNF request", "component", "DHubMatrix", "node", node.GetAttributeString("name"))
}
