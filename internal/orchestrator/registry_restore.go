package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/store"
)

// RestoreNode puts a node back into the registry from its stored record
// (store.LoadRegistryNode) and counts the call as a heartbeat. It reports
// false, with no error, when no node has this ID.
//
// The registry lives in memory, so an orchestrator restart empties it, and
// agents do not register again on their own. Callers must first prove that
// the request comes from this node (the SPIFFE ID check in the heartbeat
// handler): RestoreNode trusts the node ID it is given.
//
// The restored entry has the stored hardware, owner, class, place and
// opt-outs, and an in-flight count rebuilt from the jobs table, so it is never
// matchable for work its owner opted out of. Load state starts empty and is
// filled by the heartbeat that called RestoreNode. A node stored as draining
// stays draining; any other node is online, since it is heartbeating now.
func RestoreNode(ctx context.Context, db *store.DB, registry *NodeRegistry, nodeID string) (bool, error) {
	rec, err := store.LoadRegistryNode(ctx, db, nodeID)
	if errors.Is(err, store.ErrNodeNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	var hw HardwareProfile
	if len(rec.HardwareProfile) > 0 {
		if err := json.Unmarshal(rec.HardwareProfile, &hw); err != nil {
			return false, fmt.Errorf("restore node %s: hardware profile: %w", nodeID, err)
		}
	}

	status := "online"
	if rec.Status == "draining" {
		status = "draining"
	}

	added := registry.RegisterIfAbsent(NodeEntry{
		NodeID:          nodeID,
		ParticipantID:   rec.ParticipantID,
		OperatorID:      rec.OperatorID,
		NodeClass:       rec.NodeClass,
		CountryCode:     rec.CountryCode,
		Region:          rec.Region,
		HardwareProfile: hw,
		LastHeartbeat:   time.Now(),
		Status:          status,
		InFlight:        rec.InFlight,

		OptOutCompute:     rec.OptOutCompute,
		OptOutStorage:     rec.OptOutStorage,
		OptOutPrinting:    rec.OptOutPrinting,
		HasEnabledPrinter: rec.HasEnabledPrinter,
	})
	if !added {
		// Registered meanwhile: count this call as its heartbeat.
		if err := registry.Heartbeat(nodeID); err != nil {
			return false, fmt.Errorf("restore node %s: %w", nodeID, err)
		}
	}
	return true, nil
}
