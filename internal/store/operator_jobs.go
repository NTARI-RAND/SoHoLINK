package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

var (
	// ErrJobIDTaken is returned by CreateOperatorJob when a job with the
	// same id already exists. Nothing is written; the caller reads the
	// existing job with OperatorJobByID to decide whether it is the same one.
	ErrJobIDTaken = errors.New("store: job id already used")
	// ErrJobNotFound is returned by OperatorJobByID for an unknown id.
	ErrJobNotFound = errors.New("store: job not found")
)

// OperatorJob is a job an operator submits for one of its own nodes
// (migration 031). It carries no participant and no price: the buyer pays the
// producer through the operator's own settlement (Cloudy decisions 0002, 0003).
type OperatorJob struct {
	ID             string
	OperatorID     string
	NodeID         string
	WorkloadType   string // a marketplace workload type, validated by the caller
	ContainerImage string
	CPUCores       int
	RAMMB          int
	StorageGB      int
	GPURequired    bool
}

// CreateOperatorJob writes an operator job as 'scheduled' with its job token,
// in one transaction that first checks, under a row lock, that the node exists
// and belongs to the operator. A node owned by anyone else, or by a
// participant, returns ErrNodeOwnedElsewhere and writes nothing; an unknown
// node returns ErrNodeNotFound. If a job with the same id already exists, for
// anyone, it returns ErrJobIDTaken and writes nothing (an operator may choose
// the id, so that a repeated request finds the same job).
func CreateOperatorJob(ctx context.Context, db *DB, j OperatorJob, jobToken string) error {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("create operator job: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // rollback on non-commit paths is intentional

	var owner *string
	err = tx.QueryRow(ctx,
		`SELECT operator_id FROM nodes WHERE id = $1 FOR SHARE`, j.NodeID,
	).Scan(&owner)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNodeNotFound
	}
	if err != nil {
		return fmt.Errorf("create operator job: read node: %w", err)
	}
	if owner == nil || *owner != j.OperatorID {
		return ErrNodeOwnedElsewhere
	}

	tag, err := tx.Exec(ctx, `
		INSERT INTO jobs (
			id, operator_id, node_id, workload_type, status,
			cpu_cores, ram_mb, storage_gb, gpu_required, container_image, job_token
		) VALUES (
			$1, $2, $3, $4::workload_type, 'scheduled'::job_status,
			$5, $6, $7, $8, $9, $10
		)
		ON CONFLICT (id) DO NOTHING`,
		j.ID, j.OperatorID, j.NodeID, j.WorkloadType,
		j.CPUCores, j.RAMMB, j.StorageGB, j.GPURequired, j.ContainerImage, jobToken,
	)
	if err != nil {
		return fmt.Errorf("create operator job: insert: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrJobIDTaken
	}
	return tx.Commit(ctx)
}

// OperatorJobByID reads the job with this id as an OperatorJob, so a repeated
// request can be compared with what was first placed. A job submitted by a
// participant comes back with an empty OperatorID; a job whose node was
// deleted comes back with an empty NodeID. An unknown id returns
// ErrJobNotFound.
func OperatorJobByID(ctx context.Context, db *DB, id string) (OperatorJob, error) {
	var (
		j                  OperatorJob
		operatorID, nodeID *string
		image              *string
		cpu, ram, storage  *int
	)
	err := db.Pool.QueryRow(ctx, `
		SELECT id::text, operator_id, node_id::text, workload_type::text,
		       container_image, cpu_cores, ram_mb, storage_gb, gpu_required
		FROM jobs WHERE id = $1`, id,
	).Scan(&j.ID, &operatorID, &nodeID, &j.WorkloadType, &image, &cpu, &ram, &storage, &j.GPURequired)
	if errors.Is(err, pgx.ErrNoRows) {
		return OperatorJob{}, ErrJobNotFound
	}
	if err != nil {
		return OperatorJob{}, fmt.Errorf("read operator job: %w", err)
	}
	str := func(p *string) string {
		if p == nil {
			return ""
		}
		return *p
	}
	num := func(p *int) int {
		if p == nil {
			return 0
		}
		return *p
	}
	j.OperatorID, j.NodeID, j.ContainerImage = str(operatorID), str(nodeID), str(image)
	j.CPUCores, j.RAMMB, j.StorageGB = num(cpu), num(ram), num(storage)
	return j, nil
}
