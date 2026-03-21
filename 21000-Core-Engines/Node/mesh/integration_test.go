package mesh

import (
        "context"
        "testing"
        "time"
        "log/slog"
        "os"

        "olympus.fleet/00SDLC/OlympusFabric/A2A/transport"
        "olympus.fleet/06MEMO/MEMO-RY/21000-Core-Engines/Tuner"
)

func TestMain(m *testing.M) {
        opts := &slog.HandlerOptions{Level: slog.LevelDebug}
        slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, opts)))
        os.Exit(m.Run())
}
func TestQUICMeshIntegration(t *testing.T) {
	// 1. Setup TLS Config
	tlsConfig, err := transport.GenerateSelfSignedTLSConfig()
	if err != nil {
		t.Fatal(err)
	}

	// 2. Start Node B (Listener)
	server, err := transport.Listen("localhost:0", tlsConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	nodeBAddr := server.Addr().String()

	// Node B Signal Receiver
	receivedSignal := make(chan string, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				sess, err := server.Accept(ctx)
				if err != nil {
					return
				}
				go func(s transport.Session) {
					defer s.CloseWithError(0, "")
					str, err := s.AcceptStream(ctx)
					if err != nil {
						return
					}
					defer str.Close()
					
					node, err := str.Readjebnf()
					if err != nil {
						return
					}
					
					if node != nil {
						name := node.GetAttributeString("name")
						slog.Debug("Receiver: Node received", "name", name)
						if name == "MeshSignal" {
							select {
							case receivedSignal <- "MESH_SIGNAL_RECEIVED":
							default:
							}
						}
					}
				}(sess)
			}
		}
	}()

	// 3. Start Node A (Dialer)
	dialer := &transport.Dialer{
		TLSConfig: transport.GenerateInsecureClientTLSConfig(),
	}
	gate := tuner.NewSignalingGate()
	tnr := tuner.NewTuner(gate)
	pr := NewPeerRescue(tnr, gate, dialer)
	pr.Peers = []string{nodeBAddr}

	// 4. Node A sends RescueChunk request (broadcasts MeshSignal)
	_, _ = pr.RescueChunk(ctx, "chan-1", "root-1", 42)

	// 5. Verify Node B received the signal
	select {
	case sig := <-receivedSignal:
		if sig != "MESH_SIGNAL_RECEIVED" {
			t.Errorf("Unexpected signal: %s", sig)
		}
	case <-time.After(2 * time.Second):
		t.Error("Timed out waiting for MeshSignal over QUIC")
	}
}

func TestQUICGossipLearner(t *testing.T) {
	tlsConfig, _ := transport.GenerateSelfSignedTLSConfig()
	server, _ := transport.Listen("localhost:0", tlsConfig)
	defer server.Close()
	nodeBAddr := server.Addr().String()

	receivedGossip := make(chan string, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				sess, err := server.Accept(ctx)
				if err != nil {
					return
				}
				go func(s transport.Session) {
					defer s.CloseWithError(0, "")
					str, err := s.AcceptStream(ctx)
					if err != nil {
						return
					}
					defer str.Close()
					
					node, err := str.Readjebnf()
					if err != nil {
						return
					}
					if node != nil && node.GetAttributeString("name") == "Gossip" {
						select {
						case receivedGossip <- "GOSSIP_RECEIVED":
						default:
						}
					}
				}(sess)
			}
		}
	}()

	dialer := &transport.Dialer{TLSConfig: transport.GenerateInsecureClientTLSConfig()}
	l := NewGossipLearner(dialer)
	l.Peers = []string{nodeBAddr}

	l.GossipThreshold(ctx, "us-west", 100*time.Millisecond)

	select {
	case <-receivedGossip:
		// Success
	case <-time.After(3 * time.Second):
		t.Error("Timed out waiting for Gossip over QUIC")
	}
}

func TestQUICElectionHeartbeat(t *testing.T) {
	tlsConfig, _ := transport.GenerateSelfSignedTLSConfig()
	server, _ := transport.Listen("localhost:0", tlsConfig)
	defer server.Close()
	nodeBAddr := server.Addr().String()

	receivedHeartbeat := make(chan string, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				sess, err := server.Accept(ctx)
				if err != nil {
					return
				}
				go func(s transport.Session) {
					defer s.CloseWithError(0, "")
					str, err := s.AcceptStream(ctx)
					if err != nil {
						return
					}
					defer str.Close()
					
					node, err := str.Readjebnf()
					if err != nil {
						return
					}
					if node != nil {
						name := node.GetAttributeString("name")
						slog.Debug("Heartbeat Receiver: Node received", "name", name)
						if name == "Heartbeat" {
							select {
							case receivedHeartbeat <- "HEARTBEAT_RECEIVED":
							default:
							}
						}
					}
				}(sess)
			}
		}
	}()

	dialer := &transport.Dialer{TLSConfig: transport.GenerateInsecureClientTLSConfig()}
	e := NewSupernodeElection("node-a", dialer)
	e.Peers = []string{nodeBAddr}
	e.CurrentRole = RolePrimary

	e.StartElection(ctx)

	select {
	case <-receivedHeartbeat:
		// Success
	case <-time.After(3 * time.Second):
		t.Error("Timed out waiting for Heartbeat over QUIC")
	}
}

