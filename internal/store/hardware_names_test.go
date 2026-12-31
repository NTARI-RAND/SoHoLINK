//go:build integration

package store_test

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/store"
)

// Migration 032 renames hardware stored under the agent's wire names, so that
// metering works for nodes that were registered before the fix.
func TestMigration032_RenamesWireNames(t *testing.T) {
	db := connectTestDB(t)
	ctx := context.Background()

	var pid string
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO participants (email, display_name, soho_name)
		 VALUES ('hw032@test.com', 'hw032', 'hw032-node') RETURNING id`,
	).Scan(&pid); err != nil {
		t.Fatalf("seed participant: %v", err)
	}
	seed := func(host, hw string) string {
		t.Helper()
		var id string
		if err := db.Pool.QueryRow(ctx,
			`INSERT INTO nodes (participant_id, hostname, status, node_class, country_code, hardware_profile, uptime_pct)
			 VALUES ($1, $2, 'online', 'C', 'US', $3, 100.0) RETURNING id`, pid, host, hw,
		).Scan(&id); err != nil {
			t.Fatalf("seed node %s: %v", host, err)
		}
		return id
	}
	claimed := seed("hw032-claimed", `{"cpu_cores": 4, "ram_mb": 8192, "gpu_present": true, "storage_gb": 50, "bandwidth_mbps": 100, "printers": []}`)
	both := seed("hw032-both", `{"CPUCores": 2, "RAMMB": 2048, "cpu_cores": 6, "Platform": "linux"}`)
	record := seed("hw032-record", `{"CPUCores": 8, "RAMMB": 16384}`)

	// The job asks for more cores than the node has, so its bill shows whether
	// metering reads the node's CPUCores.
	var jobID string
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO jobs (participant_id, node_id, workload_type, status, amount_cents,
		                   cpu_cores, ram_mb, started_at, completed_at)
		 VALUES ($1, $2, 'app_hosting', 'completed', 0, 16, 4096, NOW() - INTERVAL '1 hour', NOW())
		 RETURNING id`, pid, claimed,
	).Scan(&jobID); err != nil {
		t.Fatalf("seed job: %v", err)
	}
	sql, err := os.ReadFile("migrations/032_hardware_profile_names.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Pool.Exec(ctx, string(sql)); err != nil {
		t.Fatalf("run migration 032: %v", err)
	}

	for id, want := range map[string]map[string]any{
		claimed: {"CPUCores": 4.0, "RAMMB": 8192.0, "GPUPresent": true, "StorageGB": 50.0, "BandwidthMbps": 100.0, "printers": []any{}},
		both:    {"CPUCores": 6.0, "RAMMB": 2048.0, "Platform": "linux"},
		record:  {"CPUCores": 8.0, "RAMMB": 16384.0},
	} {
		var raw []byte
		if err := db.Pool.QueryRow(ctx, `SELECT hardware_profile FROM nodes WHERE id = $1`, id).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var got map[string]any
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("node %s: hardware_profile = %v, want %v", id, got, want)
		}
	}

	if err := store.ComputeMetering(ctx, db, jobID); err != nil {
		t.Fatalf("ComputeMetering after migration: %v", err)
	}
	var coreHours float64
	if err := db.Pool.QueryRow(ctx, `SELECT cpu_core_hours FROM job_metering WHERE job_id = $1`, jobID).Scan(&coreHours); err != nil {
		t.Fatalf("no metering row: %v", err)
	}
	if coreHours < 3.9 || coreHours > 4.1 {
		t.Errorf("cpu_core_hours = %v, want 4 (16 cores asked, capped at the node's 4, for 1 hour)", coreHours)
	}
}
