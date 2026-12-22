package store

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// jobShareSQL is a job's share of its node: the cores and memory the job asked
// for (jobs.cpu_cores, jobs.ram_mb), capped at what the node offers (its
// CPUCores, and its RAMMB times the default profile's ram_pct). The node's
// hardware is self-reported, so it can only lower the share, never raise it.
// LEAST skips a missing (NULL) node value; GREATEST(0, ...) stops a negative
// report from turning a bill into a credit.
//
// It expects the aliases j (jobs), n (the job's node) and rp (the node's
// default resource_profiles row, LEFT JOINed). ComputeMetering bills this share
// and PollScheduledJobs sends it to the agent as the container's limit, so what
// a job pays for and what it may use come from one formula.
const jobShareSQL = `
		    SELECT GREATEST(0, LEAST(COALESCE(j.cpu_cores, 0),
		                             (n.hardware_profile->>'CPUCores')::int))   AS cores,
		           GREATEST(0, LEAST(COALESCE(j.ram_mb, 0)::bigint,
		                             (n.hardware_profile->>'RAMMB')::bigint
		                                 * COALESCE(rp.ram_pct, 100) / 100))    AS ram_mb`

// ComputeMetering calculates resource consumption and earnings for a completed
// job and writes a record to job_metering. It bills the job's share (see
// jobShareSQL), the same share the agent holds the job's container to.
//
// It is idempotent — calling it twice for the same job is safe. Returns nil if the job is not found or not yet
// completed (started_at / completed_at not set).
// meteringQuerier is what metering needs from the database: the pool, or a
// transaction (CompleteJob meters inside the transaction that ends the job).
type meteringQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func ComputeMetering(ctx context.Context, db *DB, jobID string) error {
	return computeMetering(ctx, db.Pool, jobID)
}

func computeMetering(ctx context.Context, q meteringQuerier, jobID string) error {
	var (
		startedAt, completedAt time.Time
		cpuEnabled             bool
		storageGB              int
		billedCores            int
		billedRAMMB            int64
		priceMultiplier        float64
	)

	err := q.QueryRow(ctx, `
		SELECT j.started_at, j.completed_at,
		       COALESCE(rp.cpu_enabled, true),
		       COALESCE(rp.storage_gb, 0),
		       COALESCE(rp.price_multiplier, 1.0),
		       share.cores, share.ram_mb
		FROM jobs j
		JOIN nodes n ON n.id = j.node_id
		LEFT JOIN resource_profiles rp ON rp.node_id = n.id AND rp.is_default = TRUE
		CROSS JOIN LATERAL (`+jobShareSQL+`
		) share
		WHERE j.id = $1
		  AND j.started_at IS NOT NULL
		  AND j.completed_at IS NOT NULL`,
		jobID,
	).Scan(&startedAt, &completedAt,
		&cpuEnabled, &storageGB,
		&priceMultiplier, &billedCores, &billedRAMMB)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}

	durationHours := completedAt.Sub(startedAt).Hours()

	var cpuCoreHours float64
	if cpuEnabled {
		cpuCoreHours = float64(billedCores) * durationHours
	}
	ramGBHours := float64(billedRAMMB) / 1024.0 * durationHours
	storageGBMonths := float64(storageGB) / 730.0 * durationHours

	// Fetch current platform rates.
	rateRows, err := q.Query(ctx, `
		SELECT resource_type, base_rate, contributor_share
		FROM resource_pricing
		WHERE (effective_until IS NULL OR effective_until > NOW())
		ORDER BY resource_type, effective_from DESC`)
	if err != nil {
		return err
	}
	defer rateRows.Close()

	rates := make(map[string]float64)
	var contributorShare float64 = 0.65 // fallback if no row found
	for rateRows.Next() {
		var rt string
		var rate, share float64
		if err := rateRows.Scan(&rt, &rate, &share); err != nil {
			return err
		}
		if _, seen := rates[rt]; !seen {
			rates[rt] = rate
			if rt == "cpu_core_hr" {
				contributorShare = share
			}
		}
	}
	if err := rateRows.Err(); err != nil {
		return err
	}

	totalCost := (cpuCoreHours*rates["cpu_core_hr"] +
		ramGBHours*rates["ram_gb_hr"] +
		storageGBMonths*rates["storage_gb_mo"]) * priceMultiplier

	consumerPaidCents := int64(math.Round(totalCost * 100))
	contributorEarnedCents := int64(math.Round(float64(consumerPaidCents) * contributorShare))
	platformFeeCents := consumerPaidCents - contributorEarnedCents

	_, err = q.Exec(ctx, `
		INSERT INTO job_metering
		    (job_id, cpu_core_hours, ram_gb_hours, storage_gb_months,
		     consumer_paid_cents, contributor_earned_cents, platform_fee_cents)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (job_id) DO NOTHING`,
		jobID, cpuCoreHours, ramGBHours, storageGBMonths,
		consumerPaidCents, contributorEarnedCents, platformFeeCents,
	)
	return err
}
