package agent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"
)

// A changed hardware profile must reach the control plane even when the first
// attempt to register it fails and later samples show no further change.
func TestStartHeartbeatLoop_RetriesFailedHardwareRegistration(t *testing.T) {
	actual, err := Detect(context.Background())
	if err != nil {
		t.Skipf("hardware detection unavailable: %v", err)
	}
	stale := actual
	stale.CPUCores++
	stale.Printers = append([]PrinterInfo{{ID: "unplugged", Name: "Unplugged"}}, actual.Printers...)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var mu sync.Mutex
	var registeredCores []int
	var calls, printerHashes []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.URL.Path {
		case "/nodes/register":
			var body registerPayload
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode registration: %v", err)
			}
			calls = append(calls, "register")
			registeredCores = append(registeredCores, body.HardwareProfile.CPUCores)
			// The startup registration succeeds; the first one carrying the
			// changed hardware fails.
			if len(registeredCores) == 2 {
				http.Error(w, "unavailable", http.StatusServiceUnavailable)
			}
		case "/nodes/heartbeat":
			var body struct {
				PrinterHash string `json:"printer_hash"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Errorf("decode heartbeat: %v", err)
			}
			calls = append(calls, "heartbeat")
			printerHashes = append(printerHashes, body.PrinterHash)
			_, _ = w.Write([]byte(`{"ok":true}`))
			if len(printerHashes) == 3 {
				cancel()
			}
		default:
			t.Errorf("unexpected request to %s", r.URL.Path)
		}
	}))
	defer srv.Close()

	agent := &HeartbeatAgent{
		cfg:    AgentConfig{NodeID: "node-1", ControlPlaneAddr: srv.URL},
		hw:     stale,
		client: srv.Client(),
	}
	if err := StartHeartbeatLoop(ctx, agent, 10*time.Millisecond); err != nil {
		t.Fatalf("heartbeat loop: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	if len(printerHashes) != 3 {
		t.Fatalf("heartbeats = %d, want 3 before the deadline", len(printerHashes))
	}
	// Startup, then the failed attempt, its retry, and a tick with nothing to send.
	want := []string{"register", "register", "heartbeat", "register", "heartbeat", "heartbeat"}
	if !slices.Equal(calls, want) {
		t.Errorf("calls = %v, want %v", calls, want)
	}
	for i, cores := range registeredCores[1:] {
		if cores != actual.CPUCores {
			t.Errorf("registration %d sent %d cores, want the fresh sample's %d", i+2, cores, actual.CPUCores)
		}
	}
	for i, hash := range printerHashes {
		if hash != PrinterHash(actual.Printers) {
			t.Errorf("heartbeat %d did not use the fresh hardware sample", i+1)
		}
	}
}
