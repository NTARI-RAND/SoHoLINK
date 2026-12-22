package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// ErrNotNodeOwner is returned when a participant changes a node they do not own.
var ErrNotNodeOwner = errors.New("store: node belongs to another participant")

// ErrNodeBusy is returned when a node's default resource profile would change
// while a job is dispatched to the node or running on it. The default profile
// sets the job's share (jobShareSQL): the agent holds the container to the
// share sent at dispatch, and metering bills the share read at completion. A
// change between the two would bill a different share from the one the job
// was held to.
var ErrNodeBusy = errors.New("store: node has a dispatched or running job")

// ResourceProfileInput is one resource profile that an owner adds to a node.
type ResourceProfileInput struct {
	NodeID          string
	Name            string
	IsDefault       bool
	CPUEnabled      bool
	RAMPct          int
	StorageGB       int
	BandwidthMbps   int
	PriceMultiplier float64
}

// AddResourceProfile adds a resource profile to a node owned by ownerID. A new
// default profile replaces the old default, and it is refused with ErrNodeBusy
// while a job is dispatched to the node or running on it. A profile that is not
// the default changes no job's share, so it is always accepted.
//
// The node row is locked FOR UPDATE for the whole change. PollScheduledJobs
// takes FOR KEY SHARE on the same row before it reads the share, so a dispatch
// and a default change cannot interleave: either the dispatch sees the new
// default, or the change sees the dispatched job and is refused.
func AddResourceProfile(ctx context.Context, db *DB, ownerID string, p ResourceProfileInput) error {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("add resource profile: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit

	var participantID string
	err = tx.QueryRow(ctx,
		`SELECT COALESCE(participant_id::text, '') FROM nodes WHERE id = $1 FOR UPDATE`,
		p.NodeID,
	).Scan(&participantID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.Is(err, pgx.ErrNoRows) || (errors.As(err, &pgErr) && pgErr.Code == "22P02") {
			return ErrNodeNotFound
		}
		return fmt.Errorf("add resource profile: read node: %w", err)
	}
	if participantID == "" {
		// An operator-owned node has no participant owner, and no participant
		// may change it here.
		return ErrNodeNotFound
	}
	if participantID != ownerID {
		return ErrNotNodeOwner
	}

	if p.IsDefault {
		var busy bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS (
			     SELECT 1 FROM jobs
			     WHERE node_id = $1
			       AND status IN ('dispatched'::job_status, 'running'::job_status)
			 )`,
			p.NodeID,
		).Scan(&busy); err != nil {
			return fmt.Errorf("add resource profile: check jobs: %w", err)
		}
		if busy {
			return ErrNodeBusy
		}
		if _, err := tx.Exec(ctx,
			`UPDATE resource_profiles SET is_default = FALSE WHERE node_id = $1`,
			p.NodeID,
		); err != nil {
			return fmt.Errorf("add resource profile: clear default: %w", err)
		}
	}

	if _, err := tx.Exec(ctx,
		`INSERT INTO resource_profiles
		 (node_id, name, is_default, cpu_enabled, gpu_pct, ram_pct, storage_gb, bandwidth_mbps, price_multiplier)
		 VALUES ($1, $2, $3, $4, 0, $5, $6, $7, $8)`,
		p.NodeID, p.Name, p.IsDefault, p.CPUEnabled, p.RAMPct, p.StorageGB, p.BandwidthMbps, p.PriceMultiplier,
	); err != nil {
		return fmt.Errorf("add resource profile: insert: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("add resource profile: commit: %w", err)
	}
	return nil
}
