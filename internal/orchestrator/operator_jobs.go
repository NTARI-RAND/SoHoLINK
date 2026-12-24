package orchestrator

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/agent"
	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/store"
	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/types"
)

// Errors from SubmitOperatorJob. The api layer maps them to statuses.
var (
	// ErrOperatorJobInvalid: the request itself is wrong (400).
	ErrOperatorJobInvalid = errors.New("invalid operator job")
	// ErrNodeUnavailable: the named node cannot take this job now — not
	// listed, offline, too small, or opted out of the work (409).
	ErrNodeUnavailable = errors.New("node cannot take this job now")
	// ErrJobIDConflict: the chosen job id is already used, by another job
	// or for different work (409).
	ErrJobIDConflict = errors.New("job_id is already used for a different job")
)

// OperatorJobRequest is a job an operator places on one of its own nodes
// (slice 2). The buyer chose the producer — and so the node — in the
// operator's frontend, where prices live (Cloudy decision 0003); the
// coordinator does no matching and no pricing for it.
type OperatorJobRequest struct {
	// JobID, if set, is the operator's own choice of id (a lowercase
	// canonical UUID). Sending the same request again with the same id
	// returns the job already placed instead of placing a second one, so an
	// operator that lost the first answer can safely ask again.
	JobID          string
	OperatorID     string
	NodeID         string
	WorkloadType   types.MarketplaceWorkloadType
	ContainerImage string
	CPUCores       int
	RAMMB          int
	StorageGB      int
	GPURequired    bool
}

// OperatorJobResponse carries the placed job's identity.
type OperatorJobResponse struct {
	JobID  string
	NodeID string
	// Existing is true when JobID named a job already placed by this request
	// (a repeat); nothing new was written.
	Existing bool
}

// SubmitOperatorJob validates an operator job, checks the image against the
// allowlist (Defense 3) and the node against the live registry with the same
// placement checks the matcher uses, then writes it as 'scheduled' for the
// node to pick up on its next poll. No participant, Stripe lookup or metering
// is involved: the frontend settles the trade (Cloudy decisions 0002, 0003).
//
// Only compute workloads are accepted for now. Print jobs need the
// contributor-confirmation lifecycle, and storage runs on leases rather than
// jobs; both are refused with ErrOperatorJobInvalid until built for operator
// nodes.
//
// With a chosen JobID, a repeat of the same request (same operator, node and
// work) returns the job already placed, with Existing set, whatever its state
// now; the same id with different work, or an id used by another job, returns
// ErrJobIDConflict. A repeat skips the live placement checks: the job was
// placed when they passed.
func (o *Orchestrator) SubmitOperatorJob(ctx context.Context, req OperatorJobRequest) (OperatorJobResponse, error) {
	if req.OperatorID == "" || req.NodeID == "" {
		return OperatorJobResponse{}, fmt.Errorf("%w: operator and node are required", ErrOperatorJobInvalid)
	}
	if !req.WorkloadType.IsValid() {
		return OperatorJobResponse{}, fmt.Errorf("%w: unknown workload type %q", ErrOperatorJobInvalid, req.WorkloadType)
	}
	if kind, _ := MarketplaceToAgent(req.WorkloadType); kind != agent.WorkloadCompute {
		return OperatorJobResponse{}, fmt.Errorf("%w: workload type %q is not offered for operator nodes yet (compute only)", ErrOperatorJobInvalid, req.WorkloadType)
	}
	if req.CPUCores <= 0 || req.RAMMB <= 0 || req.StorageGB < 0 {
		return OperatorJobResponse{}, fmt.Errorf("%w: cpu_cores and ram_mb must be greater than 0, storage_gb not negative", ErrOperatorJobInvalid)
	}
	if err := o.checkImage(req.WorkloadType, req.ContainerImage); err != nil {
		return OperatorJobResponse{}, fmt.Errorf("%w: %v", ErrOperatorJobInvalid, err)
	}
	if req.JobID != "" {
		if id, err := uuid.Parse(req.JobID); err != nil || id.String() != req.JobID {
			return OperatorJobResponse{}, fmt.Errorf("%w: job_id must be a lowercase canonical UUID", ErrOperatorJobInvalid)
		}
	}

	// Ownership first, from the database, with one answer for "unknown" and
	// "someone else's": a caller learns nothing about nodes it does not own,
	// not even whether they exist or are listed.
	owner, err := store.NodeOperator(ctx, o.db, req.NodeID)
	if err != nil && !errors.Is(err, store.ErrNodeNotFound) {
		return OperatorJobResponse{}, fmt.Errorf("read node owner: %w", err)
	}
	if err != nil || owner != req.OperatorID {
		return OperatorJobResponse{}, store.ErrNodeOwnedElsewhere
	}
	if req.JobID != "" {
		if resp, found, err := o.existingOperatorJob(ctx, req); found || err != nil {
			return resp, err
		}
	}
	node, ok := o.registry.Get(req.NodeID)
	if !ok || node.OperatorID != req.OperatorID {
		return OperatorJobResponse{}, fmt.Errorf("%w: node has not listed itself since the coordinator started", ErrNodeUnavailable)
	}
	if code := placementBlocker(node, MatchRequest{
		WorkloadType: req.WorkloadType,
		CPUCores:     req.CPUCores,
		RAMMB:        req.RAMMB,
		StorageGB:    req.StorageGB,
		GPURequired:  req.GPURequired,
	}); code != "" {
		return OperatorJobResponse{}, fmt.Errorf("%w: %s", ErrNodeUnavailable, code)
	}

	jobID := req.JobID
	if jobID == "" {
		jobID = uuid.New().String()
	}
	token, err := GenerateJobToken(jobID, req.NodeID, jobTokenTTL, o.tokenSecret)
	if err != nil {
		return OperatorJobResponse{}, fmt.Errorf("generate job token: %w", err)
	}
	if err := store.CreateOperatorJob(ctx, o.db, store.OperatorJob{
		ID:             jobID,
		OperatorID:     req.OperatorID,
		NodeID:         req.NodeID,
		WorkloadType:   string(req.WorkloadType),
		ContainerImage: req.ContainerImage,
		CPUCores:       req.CPUCores,
		RAMMB:          req.RAMMB,
		StorageGB:      req.StorageGB,
		GPURequired:    req.GPURequired,
	}, token); err != nil {
		if errors.Is(err, store.ErrJobIDTaken) && req.JobID != "" {
			// A concurrent repeat won the insert; answer as that repeat would.
			resp, found, rerr := o.existingOperatorJob(ctx, req)
			if rerr != nil {
				return OperatorJobResponse{}, rerr
			}
			if found {
				return resp, nil
			}
			return OperatorJobResponse{}, ErrJobIDConflict
		}
		return OperatorJobResponse{}, err
	}
	o.registry.AddInFlight(req.NodeID, +1)
	return OperatorJobResponse{JobID: jobID, NodeID: req.NodeID}, nil
}

// existingOperatorJob looks up req.JobID. Not found: found=false. Found and
// the same request: the job, Existing set. Found but another operator's, a
// participant's, or different work: ErrJobIDConflict.
func (o *Orchestrator) existingOperatorJob(ctx context.Context, req OperatorJobRequest) (OperatorJobResponse, bool, error) {
	j, err := store.OperatorJobByID(ctx, o.db, req.JobID)
	if errors.Is(err, store.ErrJobNotFound) {
		return OperatorJobResponse{}, false, nil
	}
	if err != nil {
		return OperatorJobResponse{}, false, fmt.Errorf("read job %s: %w", req.JobID, err)
	}
	same := j.OperatorID == req.OperatorID &&
		j.NodeID == req.NodeID &&
		j.WorkloadType == string(req.WorkloadType) &&
		j.ContainerImage == req.ContainerImage &&
		j.CPUCores == req.CPUCores &&
		j.RAMMB == req.RAMMB &&
		j.StorageGB == req.StorageGB &&
		j.GPURequired == req.GPURequired
	if !same {
		return OperatorJobResponse{}, true, ErrJobIDConflict
	}
	return OperatorJobResponse{JobID: j.ID, NodeID: j.NodeID, Existing: true}, true, nil
}
