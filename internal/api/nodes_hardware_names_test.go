package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/store"
)

// wireHardware is the hardware block exactly as the agent sends it.
func wireHardware() map[string]any {
	return map[string]any{
		"cpu_cores": 4, "ram_mb": 8192, "gpu_present": true,
		"storage_gb": 50, "bandwidth_mbps": 100,
	}
}

// assertStoredHardware checks that a node's stored hardware uses the record's
// names, and that metering reads it: the job asks for more cores than the node
// has, so the bill is capped at the stored CPUCores.
func assertStoredHardware(t *testing.T, db *store.DB, participantID, nodeID string) {
	t.Helper()
	ctx := context.Background()

	var cores, ramMB, storageGB, bandwidth int
	var gpu, hasWireNames bool
	if err := db.Pool.QueryRow(ctx, `
		SELECT (hardware_profile->>'CPUCores')::int, (hardware_profile->>'RAMMB')::int,
		       (hardware_profile->>'GPUPresent')::bool, (hardware_profile->>'StorageGB')::int,
		       (hardware_profile->>'BandwidthMbps')::int,
		       hardware_profile ?| ARRAY['cpu_cores', 'ram_mb', 'gpu_present', 'storage_gb', 'bandwidth_mbps']
		FROM nodes WHERE id = $1`, nodeID,
	).Scan(&cores, &ramMB, &gpu, &storageGB, &bandwidth, &hasWireNames); err != nil {
		t.Fatalf("read stored hardware: %v", err)
	}
	if cores != 4 || ramMB != 8192 || !gpu || storageGB != 50 || bandwidth != 100 {
		t.Errorf("stored hardware = %d cores, %d MB, gpu %v, %d GB, %d Mbps; want 4, 8192, true, 50, 100",
			cores, ramMB, gpu, storageGB, bandwidth)
	}
	if hasWireNames {
		t.Error("stored hardware still holds the agent's wire names")
	}

	var jobID string
	if err := db.Pool.QueryRow(ctx, `
		INSERT INTO jobs (participant_id, node_id, workload_type, status, amount_cents,
		                  cpu_cores, ram_mb, started_at, completed_at)
		VALUES ($1, $2, 'app_hosting', 'completed', 0, 16, 4096, NOW() - INTERVAL '2 hours', NOW())
		RETURNING id`, participantID, nodeID,
	).Scan(&jobID); err != nil {
		t.Fatalf("seed job: %v", err)
	}
	if err := store.ComputeMetering(ctx, db, jobID); err != nil {
		t.Fatalf("ComputeMetering: %v", err)
	}
	var coreHours float64
	if err := db.Pool.QueryRow(ctx,
		`SELECT cpu_core_hours FROM job_metering WHERE job_id = $1`, jobID,
	).Scan(&coreHours); err != nil {
		t.Fatalf("no metering row for a job on this node: %v", err)
	}
	if coreHours < 7.9 || coreHours > 8.1 {
		t.Errorf("cpu_core_hours = %v, want 8 (16 cores asked, capped at the node's 4, for 2 hours)", coreHours)
	}
}

// The installer's normal path: a node claimed with a portal token.
func TestClaimNode_StoresHardwareUnderRecordNames(t *testing.T) {
	db := connectAPITestDB(t)
	ps := newAPIServer(t, db)
	pid := seedAPIParticipant(t, db, "hw_claim@test.com")
	if _, err := db.Pool.Exec(context.Background(),
		`INSERT INTO node_registration_tokens (token, participant_id) VALUES ('hw-claim-token', $1)`, pid,
	); err != nil {
		t.Fatalf("seed token: %v", err)
	}

	w := postJSON(t, handleClaimNode(db, ps.registry), "/nodes/claim", map[string]any{
		"token":            "hw-claim-token",
		"hostname":         "hw-claim-host",
		"country_code":     "US",
		"hardware_profile": wireHardware(),
	})
	if w.Code != http.StatusOK {
		t.Fatalf("claim: %d: %s", w.Code, w.Body.String())
	}
	var nodeID string
	if err := db.Pool.QueryRow(context.Background(),
		`SELECT node_id::text FROM node_registration_tokens WHERE token = 'hw-claim-token'`,
	).Scan(&nodeID); err != nil {
		t.Fatalf("read claimed node: %v", err)
	}
	assertStoredHardware(t, db, pid, nodeID)
}

// The programmatic path (seeding, CI).
func TestRegisterNode_StoresHardwareUnderRecordNames(t *testing.T) {
	t.Setenv("CONTROL_PLANE_REGISTER_SECRET", "test-secret")
	db := connectAPITestDB(t)
	ps := newAPIServer(t, db)
	pid := seedAPIParticipant(t, db, "hw_register@test.com")
	nodeID := "60000000-0000-0000-0000-000000000001"

	w := postJSON(t, ps.handleRegisterNode, "/nodes/register", map[string]any{
		"node_id":          nodeID,
		"provider_id":      pid,
		"node_class":       "A",
		"country_code":     "US",
		"hardware_profile": wireHardware(),
	}, map[string]string{"X-Register-Secret": "test-secret"})
	if w.Code != http.StatusOK {
		t.Fatalf("register: %d: %s", w.Code, w.Body.String())
	}
	assertStoredHardware(t, db, pid, nodeID)
}
