package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// RegistryNodeRecord is the stored part of a node's registry entry: what the
// orchestrator needs to put a node back into its in-memory registry after a
// restart. HardwareProfile is the nodes.hardware_profile JSON as stored.
type RegistryNodeRecord struct {
	ParticipantID   string // empty for an operator-owned node
	OperatorID      string // empty for a participant-owned node
	NodeClass       string
	CountryCode     string
	Region          string
	Status          string // nodes.status: online, offline or draining
	HardwareProfile []byte
	// Stored opt-outs, as the heartbeat handler reads them, so a restored node
	// is never matchable for work its owner opted out of.
	OptOutCompute     bool
	OptOutStorage     bool
	OptOutPrinting    bool
	HasEnabledPrinter bool
	// InFlight counts the node's jobs that are placed and not yet finished
	// (awaiting confirmation, scheduled, dispatched or running): the
	// registry's advisory in-flight counter, rebuilt from the jobs table.
	InFlight int
}

// LoadRegistryNode reads a node's stored record for the registry. It returns
// ErrNodeNotFound when no node has this ID.
func LoadRegistryNode(ctx context.Context, db *DB, nodeID string) (RegistryNodeRecord, error) {
	var rec RegistryNodeRecord
	var inFlight int64
	err := db.Pool.QueryRow(ctx,
		`SELECT COALESCE(n.participant_id::text, ''), COALESCE(n.operator_id, ''),
		        n.node_class::text, n.country_code, COALESCE(n.region, ''), n.status::text,
		        n.hardware_profile,
		        n.opt_out_compute, n.opt_out_storage, n.opt_out_printing,
		        EXISTS (SELECT 1 FROM node_printers p WHERE p.node_id = n.id AND p.enabled = TRUE),
		        (SELECT COUNT(*) FROM jobs j
		         WHERE j.node_id = n.id
		           AND j.status IN ('awaiting_confirmation'::job_status, 'scheduled'::job_status,
		                            'dispatched'::job_status, 'running'::job_status))
		 FROM nodes n WHERE n.id = $1`,
		nodeID,
	).Scan(&rec.ParticipantID, &rec.OperatorID, &rec.NodeClass, &rec.CountryCode, &rec.Region,
		&rec.Status, &rec.HardwareProfile,
		&rec.OptOutCompute, &rec.OptOutStorage, &rec.OptOutPrinting, &rec.HasEnabledPrinter,
		&inFlight)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.Is(err, pgx.ErrNoRows) || (errors.As(err, &pgErr) && pgErr.Code == "22P02") {
			return RegistryNodeRecord{}, ErrNodeNotFound
		}
		return RegistryNodeRecord{}, fmt.Errorf("load registry node %s: %w", nodeID, err)
	}
	rec.InFlight = int(inFlight)
	return rec, nil
}
