package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/orchestrator"
	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/store"
	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/types"
)

// operatorJobSubmitter is the subset of *orchestrator.Orchestrator the
// operator-jobs route needs, so tests can substitute a fake.
type operatorJobSubmitter interface {
	SubmitOperatorJob(ctx context.Context, req orchestrator.OperatorJobRequest) (orchestrator.OperatorJobResponse, error)
}

// operatorJobRequest is the JSON body for POST /operators/jobs. It names the
// node and the work, and nothing else: no buyer, no price. The buyer and the
// price live in the operator's frontend (Cloudy decisions 0002, 0003); an
// unknown field is refused so neither can be attached here. job_id is
// optional: the operator's own choice of id, so a repeated request finds the
// same job instead of placing a second one.
type operatorJobRequest struct {
	JobID          string `json:"job_id,omitempty"`
	NodeID         string `json:"node_id"`
	WorkloadType   string `json:"workload_type"`
	ContainerImage string `json:"container_image"`
	CPUCores       int    `json:"cpu_cores"`
	RAMMB          int    `json:"ram_mb"`
	StorageGB      int    `json:"storage_gb"`
	GPURequired    bool   `json:"gpu_required"`
}

// handleSubmitOperatorJob lets a verified operator place a job on one of its
// own nodes (slice 2). Mounted behind OperatorAuth only; it also refuses on
// its own without a verified operator, so a mis-wiring fails closed.
//
// 201: job placed, {"job_id","node_id"}. 200: the same request was already
// placed under this job_id; the existing job is returned and nothing new is
// written. 400: bad request or image not allowed. 409: job_id already used for
// another job or different work; or the node is not this operator's (unknown or someone else's,
// one answer for both), or cannot take the job now (not listed, offline, too
// small, opted out).
func handleSubmitOperatorJob(sub operatorJobSubmitter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		op, ok := OperatorFromContext(r.Context())
		if !ok || op.OperatorID == "" {
			writeError(w, http.StatusUnauthorized, "operator transmission required")
			return
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
		dec.DisallowUnknownFields()
		var req operatorJobRequest
		if err := dec.Decode(&req); err != nil || dec.More() {
			writeError(w, http.StatusBadRequest, "invalid JSON body: one object with only job_id (optional), node_id, workload_type, container_image, cpu_cores, ram_mb, storage_gb and gpu_required")
			return
		}
		id, err := uuid.Parse(req.NodeID)
		if err != nil || id.String() != req.NodeID {
			writeError(w, http.StatusBadRequest, "node_id must be a lowercase canonical UUID")
			return
		}
		if req.JobID != "" {
			if jid, err := uuid.Parse(req.JobID); err != nil || jid.String() != req.JobID {
				writeError(w, http.StatusBadRequest, "job_id must be a lowercase canonical UUID")
				return
			}
		}

		resp, err := sub.SubmitOperatorJob(r.Context(), orchestrator.OperatorJobRequest{
			JobID:          req.JobID,
			OperatorID:     op.OperatorID,
			NodeID:         req.NodeID,
			WorkloadType:   types.MarketplaceWorkloadType(req.WorkloadType),
			ContainerImage: req.ContainerImage,
			CPUCores:       req.CPUCores,
			RAMMB:          req.RAMMB,
			StorageGB:      req.StorageGB,
			GPURequired:    req.GPURequired,
		})
		switch {
		case errors.Is(err, orchestrator.ErrOperatorJobInvalid):
			writeError(w, http.StatusBadRequest, err.Error())
			return
		case errors.Is(err, store.ErrNodeNotFound), errors.Is(err, store.ErrNodeOwnedElsewhere):
			// One answer for both, so a caller learns nothing about nodes it
			// does not own.
			writeError(w, http.StatusConflict, "node is not registered by this operator")
			return
		case errors.Is(err, orchestrator.ErrJobIDConflict):
			writeError(w, http.StatusConflict, err.Error())
			return
		case errors.Is(err, orchestrator.ErrNodeUnavailable):
			writeError(w, http.StatusConflict, err.Error())
			return
		case err != nil:
			writeError(w, http.StatusInternalServerError, "could not place job")
			return
		}
		status := http.StatusCreated
		if resp.Existing {
			status = http.StatusOK
		}
		writeJSON(w, status, map[string]string{"job_id": resp.JobID, "node_id": resp.NodeID})
	}
}
