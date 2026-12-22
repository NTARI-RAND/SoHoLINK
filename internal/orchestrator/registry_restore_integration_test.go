//go:build integration

package orchestrator_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/orchestrator"
	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/store"
)

func connectRestoreTestDB(t *testing.T) *store.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set — skipping integration test (see docs/test-database.md)")
	}
	ctx := context.Background()
	db, err := store.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("store.Connect: %v", err)
	}
	t.Cleanup(func() { db.Pool.Close() })
	if err := store.RunMigrations(db); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	var dbName string
	if err := db.Pool.QueryRow(ctx, `SELECT current_database()`).Scan(&dbName); err != nil {
		t.Fatalf("current_database: %v", err)
	}
	if !strings.Contains(dbName, "test") {
		t.Fatalf("refusing to run against database %q: name must contain \"test\"", dbName)
	}
	return db
}

// After an orchestrator restart the registry is empty. A heartbeat from a
// stored node puts it back with its stored hardware and in-flight count.
func TestRestoreNode_FromStoredRecord(t *testing.T) {
	db := connectRestoreTestDB(t)
	ctx := context.Background()

	var owner, nodeID string
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO participants (email, display_name, soho_name)
		 VALUES ('restore_node@test.com', 'restore_node', 'restore-node') RETURNING id`,
	).Scan(&owner); err != nil {
		t.Fatalf("seed participant: %v", err)
	}
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO nodes (participant_id, hostname, status, node_class, country_code, region, hardware_profile, uptime_pct)
		 VALUES ($1, 'restore-host', 'online', 'B', 'DE', 'eu-central',
		         '{"CPUCores": 8, "RAMMB": 16384, "GPUPresent": true, "StorageGB": 500, "BandwidthMbps": 1000}', 100.0)
		 RETURNING id`, owner,
	).Scan(&nodeID); err != nil {
		t.Fatalf("seed node: %v", err)
	}
	if _, err := db.Pool.Exec(ctx,
		`INSERT INTO jobs (participant_id, node_id, workload_type, status, amount_cents, cpu_cores, ram_mb, container_image)
		 VALUES ($1, $2, 'batch_compute', 'running', 0, 2, 2048, 'img')`, owner, nodeID,
	); err != nil {
		t.Fatalf("seed job: %v", err)
	}

	if _, err := db.Pool.Exec(ctx, `UPDATE nodes SET opt_out_compute = TRUE WHERE id = $1`, nodeID); err != nil {
		t.Fatalf("set opt-out: %v", err)
	}

	registry := orchestrator.NewNodeRegistry() // a restarted orchestrator
	restored, err := orchestrator.RestoreNode(ctx, db, registry, nodeID)
	if err != nil || !restored {
		t.Fatalf("RestoreNode = %v, %v; want true, nil", restored, err)
	}
	got, ok := registry.Get(nodeID)
	if !ok {
		t.Fatal("node not in the registry after RestoreNode")
	}
	want := orchestrator.HardwareProfile{CPUCores: 8, RAMMB: 16384, GPUPresent: true, StorageGB: 500, BandwidthMbps: 1000}
	if got.HardwareProfile != want {
		t.Errorf("hardware = %+v, want %+v", got.HardwareProfile, want)
	}
	if got.ParticipantID != owner || got.NodeClass != "B" || got.CountryCode != "DE" || got.Region != "eu-central" {
		t.Errorf("entry = %+v, want the stored owner, class, country and region", got)
	}
	if got.Status != "online" || got.InFlight != 1 || got.LastHeartbeat.IsZero() {
		t.Errorf("entry status %q, in-flight %d, heartbeat %v; want online, 1, set", got.Status, got.InFlight, got.LastHeartbeat)
	}
	if !registry.IsOnline(nodeID) {
		t.Error("restored node is not online")
	}
	if !got.OptOutCompute {
		t.Error("restored node lost its stored compute opt-out")
	}

	// A second call finds the node registered and only counts a heartbeat.
	if restored, err := orchestrator.RestoreNode(ctx, db, registry, nodeID); err != nil || !restored {
		t.Errorf("second RestoreNode = %v, %v; want true, nil", restored, err)
	}

	// No stored node: nothing to restore.
	if restored, err := orchestrator.RestoreNode(ctx, db, registry, "00000000-0000-0000-0000-000000000000"); err != nil || restored {
		t.Errorf("unknown node: RestoreNode = %v, %v; want false, nil", restored, err)
	}
}
