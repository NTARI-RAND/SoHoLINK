package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/store"
)

const (
	selfNodeID  = "50000000-0000-0000-0000-000000000001"
	otherNodeID = "50000000-0000-0000-0000-000000000002"
)

// seedSelfNode creates a claimed node without the register route.
func seedSelfNode(t *testing.T, db *store.DB, participantID, nodeID string) {
	t.Helper()
	if _, err := db.Pool.Exec(context.Background(), `
		INSERT INTO nodes (id, participant_id, node_class, hostname, country_code, region, hardware_profile, opt_out_compute)
		VALUES ($1, $2, 'C', 'self-host', 'US', 'us-east', '{"CPUCores": 2, "RAMMB": 4096}', TRUE)`,
		nodeID, participantID,
	); err != nil {
		t.Fatalf("seed node: %v", err)
	}
}

func selfRegisterBody(nodeID string) map[string]any {
	return map[string]any{
		"node_id":          nodeID,
		"hardware_profile": map[string]any{"cpu_cores": 8, "ram_mb": 16384},
	}
}

func storedCores(t *testing.T, db *store.DB, nodeID string) int {
	t.Helper()
	var cores int
	if err := db.Pool.QueryRow(context.Background(),
		`SELECT (hardware_profile->>'CPUCores')::int FROM nodes WHERE id = $1`, nodeID,
	).Scan(&cores); err != nil {
		t.Fatalf("read hardware: %v", err)
	}
	return cores
}

// The agent sends no secret and does not know its owner. It must still be able
// to register at startup, and its first heartbeat must then be accepted.
func TestRegisterSelf_StartupThenHeartbeat(t *testing.T) {
	t.Setenv("CONTROL_PLANE_REGISTER_SECRET", "")
	db := connectAPITestDB(t)
	ps := newAPIServer(t, db)
	pid := seedAPIParticipant(t, db, "self_start@test.com")
	seedSelfNode(t, db, pid, selfNodeID)
	// As the claim stored hardware before the record names were fixed.
	if _, err := db.Pool.Exec(context.Background(),
		`UPDATE nodes SET hardware_profile = '{"cpu_cores": 2, "ram_mb": 4096}' WHERE id = $1`, selfNodeID,
	); err != nil {
		t.Fatalf("store wire names: %v", err)
	}

	w := postJSONAs(t, ps.handleRegisterNode, "/nodes/register", selfRegisterBody(selfNodeID), selfNodeID)
	if w.Code != http.StatusOK {
		t.Fatalf("register: %d: %s", w.Code, w.Body.String())
	}
	if got := storedCores(t, db, selfNodeID); got != 8 {
		t.Errorf("stored CPUCores = %d, want 8", got)
	}
	var hasWireNames bool
	if err := db.Pool.QueryRow(context.Background(),
		`SELECT hardware_profile ?| ARRAY['cpu_cores', 'ram_mb'] FROM nodes WHERE id = $1`, selfNodeID,
	).Scan(&hasWireNames); err != nil || hasWireNames {
		t.Errorf("wire names left in the stored hardware (%v)", err)
	}
	entry, ok := ps.registry.Get(selfNodeID)
	if !ok {
		t.Fatal("node missing from the registry")
	}
	if entry.HardwareProfile.CPUCores != 8 || !ps.registry.IsOnline(selfNodeID) {
		t.Errorf("registry entry not refreshed: %+v", entry)
	}
	if !entry.OptOutCompute {
		t.Error("the owner's compute opt-out was lost")
	}

	w = postJSONAs(t, ps.handleHeartbeat, "/nodes/heartbeat", map[string]any{"node_id": selfNodeID}, selfNodeID)
	if w.Code != http.StatusOK {
		t.Fatalf("heartbeat: %d: %s", w.Code, w.Body.String())
	}
}

// Owner, class, country and region stay as stored, whatever the node sends.
func TestRegisterSelf_CannotChangeOwnerOrClass(t *testing.T) {
	db := connectAPITestDB(t)
	ps := newAPIServer(t, db)
	pid := seedAPIParticipant(t, db, "self_owner@test.com")
	thief := seedAPIParticipant(t, db, "self_thief@test.com")
	seedSelfNode(t, db, pid, selfNodeID)

	body := selfRegisterBody(selfNodeID)
	body["provider_id"] = thief
	body["node_class"] = "A"
	body["country_code"] = "CA"
	body["region"] = "ca-west"
	if w := postJSONAs(t, ps.handleRegisterNode, "/nodes/register", body, selfNodeID); w.Code != http.StatusOK {
		t.Fatalf("register: %d: %s", w.Code, w.Body.String())
	}

	want := [4]string{pid, "C", "US", "us-east"}
	var got [4]string
	if err := db.Pool.QueryRow(context.Background(),
		`SELECT participant_id::text, node_class::text, country_code, region FROM nodes WHERE id = $1`, selfNodeID,
	).Scan(&got[0], &got[1], &got[2], &got[3]); err != nil {
		t.Fatalf("read node: %v", err)
	}
	if got != want {
		t.Errorf("stored node = %v, want %v", got, want)
	}
	entry, _ := ps.registry.Get(selfNodeID)
	if reg := [4]string{entry.ParticipantID, entry.NodeClass, entry.CountryCode, entry.Region}; reg != want {
		t.Errorf("registry entry = %v, want %v", reg, want)
	}
}

func TestRegisterSelf_KeepsInFlightJobs(t *testing.T) {
	db := connectAPITestDB(t)
	ps := newAPIServer(t, db)
	seedSelfNode(t, db, seedAPIParticipant(t, db, "self_busy@test.com"), selfNodeID)

	for i := 0; i < 2; i++ {
		if w := postJSONAs(t, ps.handleRegisterNode, "/nodes/register", selfRegisterBody(selfNodeID), selfNodeID); w.Code != http.StatusOK {
			t.Fatalf("register %d: %d: %s", i, w.Code, w.Body.String())
		}
		if i == 0 {
			ps.registry.AddInFlight(selfNodeID, 1)
		}
	}
	if entry, _ := ps.registry.Get(selfNodeID); entry.InFlight != 1 {
		t.Errorf("InFlight = %d, want 1", entry.InFlight)
	}
}

func TestRegisterSelf_Refused(t *testing.T) {
	t.Setenv("CONTROL_PLANE_REGISTER_SECRET", "test-secret")
	db := connectAPITestDB(t)
	ps := newAPIServer(t, db)
	seedSelfNode(t, db, seedAPIParticipant(t, db, "self_refused@test.com"), selfNodeID)
	wrongSecret := map[string]string{"X-Register-Secret": "wrong"}

	if w := postJSON(t, ps.handleRegisterNode, "/nodes/register", selfRegisterBody(selfNodeID)); w.Code != http.StatusUnauthorized {
		t.Errorf("no identity: %d, want 401", w.Code)
	}
	if w := postJSONAs(t, ps.handleRegisterNode, "/nodes/register", selfRegisterBody(selfNodeID), otherNodeID); w.Code != http.StatusForbidden {
		t.Errorf("another node's identity: %d, want 403", w.Code)
	}
	if w := postJSONAs(t, ps.handleRegisterNode, "/nodes/register", selfRegisterBody(selfNodeID), selfNodeID, wrongSecret); w.Code != http.StatusUnauthorized {
		t.Errorf("wrong secret: %d, want 401", w.Code)
	}
	if w := postJSONAs(t, ps.handleRegisterNode, "/nodes/register", selfRegisterBody(otherNodeID), otherNodeID); w.Code != http.StatusNotFound {
		t.Errorf("unknown node: %d, want 404", w.Code)
	}

	if got := storedCores(t, db, selfNodeID); got != 2 {
		t.Errorf("a refused request changed CPUCores to %d", got)
	}
	for _, id := range []string{selfNodeID, otherNodeID} {
		if _, ok := ps.registry.Get(id); ok {
			t.Errorf("a refused request registered %s", id)
		}
	}
}
