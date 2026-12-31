//go:build integration

package store_test

import (
	"context"
	"testing"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/store"
)

// The share sent to the agent as the container's limit is the share metering
// bills, so a job cannot use more than it pays for.
func TestPollScheduledJobs_SendsTheBilledShare(t *testing.T) {
	db := connectTestDB(t)
	ctx := context.Background()

	var pid, nodeID, jobID string
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO participants (email, display_name, soho_name)
		 VALUES ('share_poll@test.com', 'share_poll', 'share-poll') RETURNING id`,
	).Scan(&pid); err != nil {
		t.Fatalf("seed participant: %v", err)
	}
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO nodes (participant_id, hostname, status, node_class, country_code, hardware_profile, uptime_pct)
		 VALUES ($1, 'share-poll-host', 'online', 'C', 'US', '{"CPUCores": 4, "RAMMB": 8192}', 100.0) RETURNING id`, pid,
	).Scan(&nodeID); err != nil {
		t.Fatalf("seed node: %v", err)
	}
	if _, err := db.Pool.Exec(ctx,
		`INSERT INTO resource_profiles (node_id, name, is_default, cpu_enabled, gpu_pct, ram_pct,
		                                storage_gb, bandwidth_mbps, price_multiplier)
		 VALUES ($1, 'default', TRUE, TRUE, 0, 50, 0, 100, 1.0)`, nodeID,
	); err != nil {
		t.Fatalf("seed resource profile: %v", err)
	}
	// The job asks for more than the node offers: 16 of 4 cores, 8192 of the
	// 4096 MB the owner shares (50% of 8192).
	if err := db.Pool.QueryRow(ctx,
		`INSERT INTO jobs (participant_id, node_id, workload_type, status, amount_cents,
		                   cpu_cores, ram_mb, container_image)
		 VALUES ($1, $2, 'batch_compute', 'scheduled', 0, 16, 8192, 'img') RETURNING id`, pid, nodeID,
	).Scan(&jobID); err != nil {
		t.Fatalf("seed job: %v", err)
	}

	jobs, err := store.PollScheduledJobs(ctx, db, nodeID)
	if err != nil {
		t.Fatalf("PollScheduledJobs: %v", err)
	}
	if len(jobs) != 1 || jobs[0].JobID != jobID {
		t.Fatalf("polled %+v, want the one job", jobs)
	}
	if jobs[0].CPUCores != 4 || jobs[0].RAMMB != 4096 {
		t.Errorf("sent share = %d cores and %d MB, want 4 and 4096", jobs[0].CPUCores, jobs[0].RAMMB)
	}

	if _, err := db.Pool.Exec(ctx,
		`UPDATE jobs SET status = 'completed', started_at = NOW() - INTERVAL '1 hour', completed_at = NOW() WHERE id = $1`, jobID,
	); err != nil {
		t.Fatalf("complete job: %v", err)
	}
	if err := store.ComputeMetering(ctx, db, jobID); err != nil {
		t.Fatalf("ComputeMetering: %v", err)
	}
	var coreHours, ramGBHours float64
	if err := db.Pool.QueryRow(ctx,
		`SELECT cpu_core_hours, ram_gb_hours FROM job_metering WHERE job_id = $1`, jobID,
	).Scan(&coreHours, &ramGBHours); err != nil {
		t.Fatalf("read metering: %v", err)
	}
	if coreHours < 3.99 || coreHours > 4.01 || ramGBHours < 3.99 || ramGBHours > 4.01 {
		t.Errorf("billed %.3f core-hours and %.3f GB-hours, want the sent share for 1 hour: 4 and 4", coreHours, ramGBHours)
	}
}
