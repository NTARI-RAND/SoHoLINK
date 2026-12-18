package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// ErrNodeNotFound is returned by UpdateNodeCapabilities when the node id has
// no row. The protocol adapter maps this to "unknown node": SubmitListing
// updates capabilities on an EXISTING node only — bespoke /nodes/claim
// remains the onboarding path transitionally.
var ErrNodeNotFound = errors.New("store: node not found")

// NodePlacementRow carries the identity/geo columns the in-memory registry
// needs when refreshing a node entry from a capability listing.
type NodePlacementRow struct {
	ParticipantID string // empty for an operator-owned node (migration 030)
	CountryCode   string // empty for an operator-owned node
	Region        string
	OperatorID    string // empty for a participant-owned node
}

// UpdateNodeCapabilities updates a node's certified class and merges the
// listed capacity into its hardware_profile JSONB, under the record's names
// (see orchestrator.HardwareProfile). The merge (||) touches only CPUCores /
// RAMMB / StorageGB — GPUPresent and BandwidthMbps are unknown to a protocol
// CapabilityListing and are preserved as-is.
func UpdateNodeCapabilities(ctx context.Context, db *DB, nodeID, nodeClass string, cpuCores, ramMB, storageGB int) (NodePlacementRow, error) {
	var row NodePlacementRow
	err := db.Pool.QueryRow(ctx,
		`UPDATE nodes
		 SET node_class       = $2::node_class,
		     hardware_profile = hardware_profile || jsonb_build_object(
		         'CPUCores', $3::int, 'RAMMB', $4::int, 'StorageGB', $5::int),
		     updated_at       = NOW()
		 WHERE id = $1
		 RETURNING COALESCE(participant_id::text, ''), COALESCE(country_code, ''),
		           COALESCE(region, ''), COALESCE(operator_id, '')`,
		nodeID, nodeClass, cpuCores, ramMB, storageGB,
	).Scan(&row.ParticipantID, &row.CountryCode, &row.Region, &row.OperatorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return NodePlacementRow{}, fmt.Errorf("update node capabilities %s: %w", nodeID, ErrNodeNotFound)
		}
		return NodePlacementRow{}, fmt.Errorf("update node capabilities %s: %w", nodeID, err)
	}
	return row, nil
}
