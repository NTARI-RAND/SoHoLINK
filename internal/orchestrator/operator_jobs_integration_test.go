//go:build integration

package orchestrator_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/orchestrator"
	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/store"
)

// operatorJobFixture adds an operator, one of its nodes and a scheduled
// operator job on that node to the standard fixture, whose participant node
// stays online in the registry as the only other candidate.
func operatorJobFixture(t *testing.T) (f *orchFixture, opNode, jobID string) {
	t.Helper()
	f = setupOrchFixture(t, writeOrchAllowlist(t), false)
	ctx := context.Background()
	if _, err := f.db.Pool.Exec(ctx, `INSERT INTO operators (id, name, email) VALUES ('op-reap','op-reap','op-reap@test.internal')`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		bg := context.Background()
		f.db.Pool.Exec(bg, `DELETE FROM jobs WHERE operator_id = 'op-reap'`)  //nolint:errcheck
		f.db.Pool.Exec(bg, `DELETE FROM nodes WHERE operator_id = 'op-reap'`) //nolint:errcheck
		f.db.Pool.Exec(bg, `DELETE FROM operators WHERE id = 'op-reap'`)      //nolint:errcheck
	})
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	opNode = uuid.NewString()
	if _, err := store.RegisterOperatorNode(ctx, f.db, "op-reap", opNode, pub); err != nil {
		t.Fatal(err)
	}
	jobID = uuid.NewString()
	if err := store.CreateOperatorJob(ctx, f.db, store.OperatorJob{
		ID: jobID, OperatorID: "op-reap", NodeID: opNode, WorkloadType: "batch_compute",
		ContainerImage: "soholink/compute-worker@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		CPUCores:       1, RAMMB: 512,
	}, "tok-"+jobID); err != nil {
		t.Fatal(err)
	}
	return f, opNode, jobID
}

func jobState(t *testing.T, f *orchFixture, jobID string) (status, node string) {
	t.Helper()
	if err := f.db.Pool.QueryRow(context.Background(),
		`SELECT status::text, COALESCE(node_id::text, '') FROM jobs WHERE id = $1`, jobID,
	).Scan(&status, &node); err != nil {
		t.Fatal(err)
	}
	return status, node
}

// The operator's node goes offline (it is not in the registry) while its job
// is scheduled. The stale-job reaper must leave the job where it is — never
// move it to the participant's node, the only other candidate.
func TestOperatorJob_NodeOffline_StaysOnOperatorNode(t *testing.T) {
	f, opNode, jobID := operatorJobFixture(t)
	ctx := context.Background()

	f.orch.RescheduleStaleOnce(ctx)
	if err := f.orch.RescheduleStaleJob(ctx, jobID, opNode); err != nil {
		t.Fatalf("direct reschedule: %v", err)
	}
	status, node := jobState(t, f, jobID)
	if status != "scheduled" || node != opNode {
		t.Errorf("after the reaper: %s on %s; want scheduled on the operator's node %s (participant node is %s)", status, node, opNode, f.nodeID)
	}
}

// The operator's node declines the job. The reroute reaper must fail it so
// the frontend can choose again — never move it to the participant's node.
func TestOperatorJob_NodeDeclines_FailsInPlace(t *testing.T) {
	f, opNode, jobID := operatorJobFixture(t)
	ctx := context.Background()
	decline := func() {
		t.Helper()
		if _, err := f.db.Pool.Exec(ctx, `UPDATE jobs SET status = 'declined' WHERE id = $1`, jobID); err != nil {
			t.Fatal(err)
		}
		if _, err := f.db.Pool.Exec(ctx, `INSERT INTO job_node_declines (job_id, node_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, jobID, opNode); err != nil {
			t.Fatal(err)
		}
	}

	decline()
	f.orch.RerouteDeclinedOnce(ctx)
	status, node := jobState(t, f, jobID)
	if status != "failed" || node != opNode {
		t.Errorf("after the reaper: %s on %s; want failed on the operator's node %s (participant node is %s)", status, node, opNode, f.nodeID)
	}

	// A direct call cannot move it either.
	decline()
	if err := f.orch.RerouteDeclinedJob(ctx, jobID); err != nil {
		t.Fatalf("direct reroute: %v", err)
	}
	status, node = jobState(t, f, jobID)
	if status != "failed" || node != opNode {
		t.Errorf("after a direct reroute: %s on %s; want failed on %s", status, node, opNode)
	}
}

// An operator may choose the job id, so that asking again after a lost answer
// finds the same job. A repeat returns the job already placed (even when the
// node is now offline), writes nothing new, and different work under the same
// id, or an id another job already uses, is refused.
func TestOperatorJob_ChosenJobID_Repeatable(t *testing.T) {
	f, opNode, jobID := operatorJobFixture(t)
	ctx := context.Background()
	same := orchestrator.OperatorJobRequest{
		JobID: jobID, OperatorID: "op-reap", NodeID: opNode, WorkloadType: "batch_compute",
		ContainerImage: "soholink/compute-worker@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		CPUCores:       1, RAMMB: 512,
	}

	// The node is not in the registry (offline); the repeat still finds the job.
	resp, err := f.orch.SubmitOperatorJob(ctx, same)
	if err != nil || !resp.Existing || resp.JobID != jobID || resp.NodeID != opNode {
		t.Fatalf("repeat = %+v, %v; want the existing job", resp, err)
	}
	countJobs := func() int {
		t.Helper()
		var n int
		if err := f.db.Pool.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE operator_id = 'op-reap'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if n := countJobs(); n != 1 {
		t.Errorf("jobs after a repeat = %d, want 1", n)
	}

	bigger := same
	bigger.CPUCores = 2
	if _, err := f.orch.SubmitOperatorJob(ctx, bigger); !errors.Is(err, orchestrator.ErrJobIDConflict) {
		t.Errorf("same id, different work = %v; want ErrJobIDConflict", err)
	}

	var participantJob string
	if err := f.db.Pool.QueryRow(ctx,
		`INSERT INTO jobs (participant_id, node_id, workload_type) VALUES ($1, $2, 'batch_compute') RETURNING id::text`,
		f.consumerID, f.nodeID).Scan(&participantJob); err != nil {
		t.Fatal(err)
	}
	taken := same
	taken.JobID = participantJob
	if _, err := f.orch.SubmitOperatorJob(ctx, taken); !errors.Is(err, orchestrator.ErrJobIDConflict) {
		t.Errorf("id of a participant's job = %v; want ErrJobIDConflict", err)
	}

	upper := same
	upper.JobID = strings.ToUpper(jobID)
	if _, err := f.orch.SubmitOperatorJob(ctx, upper); !errors.Is(err, orchestrator.ErrOperatorJobInvalid) {
		t.Errorf("uppercase id = %v; want ErrOperatorJobInvalid", err)
	}
	if n := countJobs(); n != 1 {
		t.Errorf("jobs after refusals = %d, want 1", n)
	}
}

// Many repeats at once with a new id place exactly one job: one call places
// it, every other call gets it back as existing.
func TestOperatorJob_ChosenJobID_ConcurrentRepeats(t *testing.T) {
	f, opNode, _ := operatorJobFixture(t)
	ctx := context.Background()
	f.registry.Register(orchestrator.NodeEntry{NodeID: opNode, OperatorID: "op-reap", NodeClass: "A", Status: "online",
		LastHeartbeat: time.Now(), HardwareProfile: orchestrator.HardwareProfile{CPUCores: 8, RAMMB: 16384, StorageGB: 100}})
	req := orchestrator.OperatorJobRequest{
		JobID: uuid.NewString(), OperatorID: "op-reap", NodeID: opNode, WorkloadType: "batch_compute",
		ContainerImage: "soholink/compute-worker@sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		CPUCores:       1, RAMMB: 512,
	}
	const n = 8
	var wg sync.WaitGroup
	results := make([]orchestrator.OperatorJobResponse, n)
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i], errs[i] = f.orch.SubmitOperatorJob(ctx, req)
		}(i)
	}
	wg.Wait()
	placed := 0
	for i := range results {
		if errs[i] != nil || results[i].JobID != req.JobID {
			t.Errorf("call %d = %+v, %v", i, results[i], errs[i])
		}
		if !results[i].Existing {
			placed++
		}
	}
	if placed != 1 {
		t.Errorf("%d calls placed the job, want exactly 1", placed)
	}
	var rows int
	if err := f.db.Pool.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE id = $1`, req.JobID).Scan(&rows); err != nil || rows != 1 {
		t.Errorf("rows = %d (%v), want 1", rows, err)
	}
	if e, _ := f.registry.Get(opNode); e.InFlight != 1 {
		t.Errorf("in-flight count = %d, want 1 (repeats must not count)", e.InFlight)
	}
}
