//go:build integration

package store_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/store"
)

// Metering bills the job's own share: the cores and memory it asked for,
// capped at what the node offers. The node's hardware is self-reported, so it
// may lower the bill but never raise it.
func TestComputeMetering_BillsJobShare(t *testing.T) {
	cases := []struct {
		name       string
		hardware   string // the node's stored hardware_profile
		ramPct     int    // the default resource profile's ram_pct
		jobCores   int
		jobRAMMB   int
		coreHours  float64 // for a 2-hour job
		ramGBHours float64
	}{
		{"job fits the node", `{"CPUCores": 4, "RAMMB": 8192}`, 100, 2, 4096, 4, 8},
		{"node claims huge hardware", `{"CPUCores": 512, "RAMMB": 1048576}`, 100, 2, 4096, 4, 8},
		{"job asks more than the node has", `{"CPUCores": 4, "RAMMB": 8192}`, 100, 16, 32768, 8, 16},
		{"owner shares half the memory", `{"CPUCores": 4, "RAMMB": 8192}`, 50, 2, 8192, 4, 8},
		{"node hardware missing", `{}`, 100, 2, 4096, 4, 8},
		{"negative hardware report", `{"CPUCores": -4, "RAMMB": -1}`, 100, 2, 4096, 0, 0},
	}

	db := connectTestDB(t)
	ctx := context.Background()
	for i, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var pid, nodeID, jobID string
			if err := db.Pool.QueryRow(ctx,
				`INSERT INTO participants (email, display_name, soho_name)
				 VALUES ($1, $1, $1) RETURNING id`, fmt.Sprintf("share%d@test.com", i),
			).Scan(&pid); err != nil {
				t.Fatalf("seed participant: %v", err)
			}
			if err := db.Pool.QueryRow(ctx,
				`INSERT INTO nodes (participant_id, hostname, status, node_class, country_code, hardware_profile, uptime_pct)
				 VALUES ($1, 'share-host', 'online', 'C', 'US', $2, 100.0) RETURNING id`, pid, c.hardware,
			).Scan(&nodeID); err != nil {
				t.Fatalf("seed node: %v", err)
			}
			if _, err := db.Pool.Exec(ctx,
				`INSERT INTO resource_profiles (node_id, name, is_default, cpu_enabled, gpu_pct, ram_pct,
				                                storage_gb, bandwidth_mbps, price_multiplier)
				 VALUES ($1, 'default', TRUE, TRUE, 0, $2, 0, 100, 1.0)`, nodeID, c.ramPct,
			); err != nil {
				t.Fatalf("seed resource profile: %v", err)
			}
			if err := db.Pool.QueryRow(ctx,
				`INSERT INTO jobs (participant_id, node_id, workload_type, status, amount_cents,
				                   cpu_cores, ram_mb, started_at, completed_at)
				 VALUES ($1, $2, 'app_hosting', 'completed', 0, $3, $4, NOW() - INTERVAL '2 hours', NOW())
				 RETURNING id`, pid, nodeID, c.jobCores, c.jobRAMMB,
			).Scan(&jobID); err != nil {
				t.Fatalf("seed job: %v", err)
			}

			if err := store.ComputeMetering(ctx, db, jobID); err != nil {
				t.Fatalf("ComputeMetering: %v", err)
			}
			var coreHours, ramGBHours float64
			var paid int64
			if err := db.Pool.QueryRow(ctx,
				`SELECT cpu_core_hours, ram_gb_hours, consumer_paid_cents FROM job_metering WHERE job_id = $1`, jobID,
			).Scan(&coreHours, &ramGBHours, &paid); err != nil {
				t.Fatalf("read metering: %v", err)
			}
			near := func(got, want float64) bool { return got > want-0.01 && got < want+0.01 }
			if !near(coreHours, c.coreHours) || !near(ramGBHours, c.ramGBHours) {
				t.Errorf("billed %.3f core-hours and %.3f GB-hours, want %v and %v",
					coreHours, ramGBHours, c.coreHours, c.ramGBHours)
			}
			if paid < 0 {
				t.Errorf("consumer_paid_cents = %d, a bill must never be a credit", paid)
			}
		})
	}
}
