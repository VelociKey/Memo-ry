package main

import (
	"os"
	"log/slog"
	"context"
	"net/http"
	"time"

	"connectrpc.com/connect"
	"golang.org/x/net/http2"
	"golang.org/x/net/http2/h2c"

	"olympus.fleet/06MEMO/MEMO-RY/40000-Communication-Contracts/Logic-Libraries/codec"
)

// PrototypeService is a simple service for transport validation.
type PrototypeService struct{}

func (s *PrototypeService) Ping(
	ctx context.Context,
	req *connect.Request[map[string]string],
) (*connect.Response[map[string]string], error) {
	slog.Info("Server received:", "key", req.Msg)
	res := connect.NewResponse(&map[string]string{
		"Status":    "SUCCESS",
		"Timestamp": time.Now().Format(time.RFC3339),
		"Echo":      (*req.Msg)["Payload"],
	})
	return res, nil
}

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	mux := http.NewServeMux()
	// In a real scenario, the path would be generated. For the spike, we'll use a manual path.
	path := "/prototype.v1.PrototypeService/Ping"
	
	jebnfCodec := &codec.JEBNFCodec{}
	
	// Server Implementation
	svc := &PrototypeService{}
	mux.Handle(path, connect.NewUnaryHandler(
		path,
		svc.Ping,
		connect.WithCodec(jebnfCodec),
	))

	server := &http.Server{
		Addr:    "localhost:8080",
		Handler: h2c.NewHandler(mux, &http2.Server{}),
	}

	slog.Info("Starting prototype server on :8080...")
	go server.ListenAndServe()

	// Give the server a moment to start
	time.Sleep(500 * time.Millisecond)

	// Client Implementation
	client := connect.NewClient[map[string]string, map[string]string](
		http.DefaultClient,
		"http://localhost:8080"+path,
		connect.WithCodec(jebnfCodec),
	)

	req := connect.NewRequest(&map[string]string{
		"Payload": "Fleet Wisdom Spike",
		"Sender":  "Gemini-CLI",
	})

	slog.Info("Client sending request...")
	res, err := client.CallUnary(context.Background(), req)
	if err != nil {
		slog.Info("Client error:", "error", err)
		return
	}

	slog.Info("Client received response:", "key", res.Msg)
	
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()
	server.Shutdown(ctx)
	slog.Info("Prototype spike complete.")
}
