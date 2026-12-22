//go:build integration

package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/store"
)

// seedShareLockNode makes an owner, a node with a 50% memory default profile,
// and returns their IDs.
func seedShareLockNode(t *testing.T, db *store.DB, tag string) (ownerID, nodeID string) {
	t.Helper()
	ctx := context.Background()
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO participants (email, display_name, soho_name)
		 VALUES ($1 || '@test.com', $1, replace($1, '_', '-')) RETURNING id`, tag,
	).Scan(&ownerID); err != nil {
		t.Fatalf("seed participant: %v", err)
	}
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO nodes (participant_id, hostname, status, node_class, country_code, hardware_profile, uptime_pct)
		 VALUES ($1, $2, 'online', 'C', 'US', '{"CPUCores": 4, "RAMMB": 8192}', 100.0) RETURNING id`,
		ownerID, tag+"-host",
	).Scan(&nodeID); err != nil {
		t.Fatalf("seed node: %v", err)
	}
	if _, err := db.Pool.Exec(ctx,
		`INSERT INTO resource_profiles (node_id, name, is_default, cpu_enabled, gpu_pct, ram_pct,
		                                storage_gb, bandwidth_mbps, price_multiplier)
		 VALUES ($1, 'first', TRUE, TRUE, 0, 50, 0, 100, 1.0)`, nodeID,
	); err != nil {
		t.Fatalf("seed resource profile: %v", err)
	}
	return ownerID, nodeID
}

func seedShareLockJob(t *testing.T, db *store.DB, ownerID, nodeID, status string) string {
	t.Helper()
	var jobID string
	if err := db.Pool.QueryRow(context.Background(),
		`INSERT INTO jobs (participant_id, node_id, workload_type, status, amount_cents,
		                   cpu_cores, ram_mb, container_image)
		 VALUES ($1, $2, 'batch_compute', $3::job_status, 0, 2, 2048, 'img') RETURNING id`,
		ownerID, nodeID, status,
	).Scan(&jobID); err != nil {
		t.Fatalf("seed %s job: %v", status, err)
	}
	return jobID
}

func defaultRAMPct(t *testing.T, db *store.DB, nodeID string) (pct, defaults int) {
	t.Helper()
	if err := db.Pool.QueryRow(context.Background(),
		`SELECT COALESCE(MAX(ram_pct), 0), COUNT(*) FROM resource_profiles WHERE node_id = $1 AND is_default`,
		nodeID,
	).Scan(&pct, &defaults); err != nil {
		t.Fatalf("read default profile: %v", err)
	}
	return pct, defaults
}

func newDefault(nodeID string, ramPct int) store.ResourceProfileInput {
	return store.ResourceProfileInput{
		NodeID: nodeID, Name: "new", IsDefault: true, CPUEnabled: true,
		RAMPct: ramPct, StorageGB: 0, BandwidthMbps: 100, PriceMultiplier: 1.0,
	}
}

// While a job is placed on the node and not finished, the owner cannot change
// the default profile: it sets the job's share and price terms, which the job
// is held to at dispatch and billed for at completion.
func TestAddResourceProfile_DefaultLockedWhileJobPlaced(t *testing.T) {
	db := connectTestDB(t)
	ctx := context.Background()

	for _, status := range []string{"scheduled", "dispatched", "running"} {
		t.Run(status, func(t *testing.T) {
			owner, node := seedShareLockNode(t, db, "sharelock_"+status)
			job := seedShareLockJob(t, db, owner, node, status)

			err := store.AddResourceProfile(ctx, db, owner, newDefault(node, 90))
			if !errors.Is(err, store.ErrNodeBusy) {
				t.Fatalf("new default with a %s job: err = %v, want ErrNodeBusy", status, err)
			}
			if pct, n := defaultRAMPct(t, db, node); pct != 50 || n != 1 {
				t.Errorf("default after refusal = %d%% (%d defaults), want the old 50%% only", pct, n)
			}

			// A profile that is not the default changes no share: accepted.
			extra := newDefault(node, 90)
			extra.IsDefault = false
			if err := store.AddResourceProfile(ctx, db, owner, extra); err != nil {
				t.Errorf("non-default profile with a %s job: %v", status, err)
			}

			// Once the job is finished, the default can change.
			if _, err := db.Pool.Exec(ctx, `UPDATE jobs SET status = 'completed' WHERE id = $1`, job); err != nil {
				t.Fatalf("finish job: %v", err)
			}
			if err := store.AddResourceProfile(ctx, db, owner, newDefault(node, 90)); err != nil {
				t.Fatalf("new default after the job: %v", err)
			}
			if pct, n := defaultRAMPct(t, db, node); pct != 90 || n != 1 {
				t.Errorf("default after change = %d%% (%d defaults), want 90%% only", pct, n)
			}
		})
	}
}

// A job on another node does not lock this node's profile.
func TestAddResourceProfile_OtherNodesJobDoesNotLock(t *testing.T) {
	db := connectTestDB(t)
	ctx := context.Background()
	owner, node := seedShareLockNode(t, db, "sharelock_mine")
	otherOwner, otherNode := seedShareLockNode(t, db, "sharelock_other")
	seedShareLockJob(t, db, otherOwner, otherNode, "running")

	if err := store.AddResourceProfile(ctx, db, owner, newDefault(node, 75)); err != nil {
		t.Fatalf("new default while only another node has a job: %v", err)
	}
	if pct, n := defaultRAMPct(t, db, node); pct != 75 || n != 1 {
		t.Errorf("default = %d%% (%d defaults), want 75%% only", pct, n)
	}
}

// CompleteJob ends the job and bills it in one transaction under the node
// lock, and still bills the share the job was held to.
func TestCompleteJob_BillsTheHeldShare(t *testing.T) {
	db := connectTestDB(t)
	ctx := context.Background()
	owner, node := seedShareLockNode(t, db, "sharelock_complete")
	job := seedShareLockJob(t, db, owner, node, "running")
	if _, err := db.Pool.Exec(ctx,
		`UPDATE jobs SET started_at = NOW() - INTERVAL '1 hour' WHERE id = $1`, job,
	); err != nil {
		t.Fatalf("set started_at: %v", err)
	}
	zero := 0
	status, err := store.CompleteJob(ctx, db, job, &zero, "", false)
	if err != nil || status != "completed" {
		t.Fatalf("CompleteJob = %q, %v; want completed, nil", status, err)
	}
	var coreHours, ramGBHours float64
	if err := db.Pool.QueryRow(ctx,
		`SELECT cpu_core_hours, ram_gb_hours FROM job_metering WHERE job_id = $1`, job,
	).Scan(&coreHours, &ramGBHours); err != nil {
		t.Fatalf("read metering: %v", err)
	}
	// The job asked for 2 cores and 2048 MB; the node offers 4 and 4096.
	if coreHours < 1.99 || coreHours > 2.01 || ramGBHours < 1.99 || ramGBHours > 2.01 {
		t.Errorf("billed %.3f core-hours and %.3f GB-hours, want 2 and 2", coreHours, ramGBHours)
	}
	// The job is finished, so the default can change now.
	if err := store.AddResourceProfile(ctx, db, owner, newDefault(node, 90)); err != nil {
		t.Errorf("new default after the job ended: %v", err)
	}
}

func TestAddResourceProfile_OwnerAndNodeChecks(t *testing.T) {
	db := connectTestDB(t)
	ctx := context.Background()
	_, node := seedShareLockNode(t, db, "sharelock_owner")
	stranger, _ := seedShareLockNode(t, db, "sharelock_stranger")

	if err := store.AddResourceProfile(ctx, db, stranger, newDefault(node, 90)); !errors.Is(err, store.ErrNotNodeOwner) {
		t.Errorf("another participant's node: err = %v, want ErrNotNodeOwner", err)
	}
	if err := store.AddResourceProfile(ctx, db, stranger, newDefault("00000000-0000-0000-0000-000000000000", 90)); !errors.Is(err, store.ErrNodeNotFound) {
		t.Errorf("unknown node: err = %v, want ErrNodeNotFound", err)
	}
	if err := store.AddResourceProfile(ctx, db, stranger, newDefault("not-a-uuid", 90)); !errors.Is(err, store.ErrNodeNotFound) {
		t.Errorf("malformed node ID: err = %v, want ErrNodeNotFound", err)
	}
	if pct, n := defaultRAMPct(t, db, node); pct != 50 || n != 1 {
		t.Errorf("default after refusals = %d%% (%d defaults), want the old 50%% only", pct, n)
	}
}

// The registry's stored record carries what a restart would otherwise lose.
func TestLoadRegistryNode(t *testing.T) {
	db := connectTestDB(t)
	ctx := context.Background()
	owner, node := seedShareLockNode(t, db, "regload")
	if _, err := db.Pool.Exec(ctx, `UPDATE nodes SET opt_out_storage = TRUE WHERE id = $1`, node); err != nil {
		t.Fatalf("set opt-out: %v", err)
	}
	for _, s := range []string{"scheduled", "dispatched", "running", "completed", "failed"} {
		seedShareLockJob(t, db, owner, node, s)
	}

	rec, err := store.LoadRegistryNode(ctx, db, node)
	if err != nil {
		t.Fatalf("LoadRegistryNode: %v", err)
	}
	if rec.ParticipantID != owner || rec.NodeClass != "C" || rec.CountryCode != "US" || rec.Status != "online" {
		t.Errorf("record = %+v, want owner %s, class C, US, online", rec, owner)
	}
	if rec.InFlight != 3 {
		t.Errorf("InFlight = %d, want 3 (scheduled, dispatched, running)", rec.InFlight)
	}
	if len(rec.HardwareProfile) == 0 {
		t.Error("HardwareProfile is empty")
	}
	if !rec.OptOutStorage || rec.OptOutCompute || rec.OptOutPrinting {
		t.Errorf("opt-outs = compute %v, storage %v, printing %v; want storage only",
			rec.OptOutCompute, rec.OptOutStorage, rec.OptOutPrinting)
	}

	if _, err := store.LoadRegistryNode(ctx, db, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, store.ErrNodeNotFound) {
		t.Errorf("unknown node: err = %v, want ErrNodeNotFound", err)
	}
}
