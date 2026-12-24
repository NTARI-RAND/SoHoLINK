package operator

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/NTARI-RAND/sohocloud-protocol/canon"
	protoop "github.com/NTARI-RAND/sohocloud-protocol/operator"
	"github.com/jackc/pgx/v5"
)

var (
	ErrKeysetUpgradeRejected = errors.New("operator: keyset upgrade rejected")
	ErrOperatorReplayCheck   = errors.New("operator: transmission replay check failed")
	ErrOperatorUsage         = errors.New("operator: transmission usage accounting failed")
	ErrKeysetUpgradeStale    = errors.New("operator: outgoing keyset changed during conformance")
)

const keysetUpgradeFreshness = 5 * time.Minute

// StartKeysetUpgrade verifies an active legacy operator's request and creates a
// conformance run against the exact proposed keys. The live keys remain active.
func (r *Repository) StartKeysetUpgrade(ctx context.Context, coordinatorID string, request protoop.OperatorTransmission, keys [][]byte, expiration []int) (string, []ChallengeA, []ChallengeB, error) {
	if !freshOperatorTimestamp(request.TsUnixNano) || request.Seq > math.MaxInt64 || len(expiration) != KeyIndexCount {
		return "", nil, nil, ErrKeysetUpgradeRejected
	}
	thresholds := make([]int32, KeyIndexCount)
	for i, value := range expiration {
		if value <= 0 || value > math.MaxInt32 {
			return "", nil, nil, ErrKeysetUpgradeRejected
		}
		thresholds[i] = int32(value)
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", nil, nil, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := lockActiveOperator(ctx, tx, request.OperatorID); err != nil {
		return "", nil, nil, err
	}
	current, err := r.activeKeyMapTx(ctx, tx, request.OperatorID)
	if err != nil {
		return "", nil, nil, err
	}
	if err := request.VerifyKeysetUpgrade(current, coordinatorID, keys); err != nil {
		return "", nil, nil, fmt.Errorf("%w: %v", ErrKeysetUpgradeRejected, err)
	}
	if !freshOperatorTimestamp(request.TsUnixNano) {
		return "", nil, nil, ErrKeysetUpgradeRejected
	}
	if err := checkAndAdvance(ctx, tx, request.OperatorID, coordinatorID, request.Seq, request.Nonce, "production", time.Now().Add(2*keysetUpgradeFreshness)); err != nil {
		return "", nil, nil, err
	}

	var runID string
	err = tx.QueryRow(ctx, `
		INSERT INTO conformance_runs (operator_id, upgrade_keys, upgrade_source_hash, upgrade_thresholds)
		VALUES ($1, $2, $3, $4) RETURNING run_id`,
		request.OperatorID, keys, indexedKeysetHash(current), thresholds).Scan(&runID)
	if err != nil {
		return "", nil, nil, err
	}
	a, b, err := r.issueChallengePair(ctx, tx, runID, request.OperatorID, protoop.AlgoMLDSA65)
	if err != nil {
		return "", nil, nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", nil, nil, err
	}
	return runID, []ChallengeA{a}, []ChallengeB{b}, nil
}

func freshOperatorTimestamp(timestamp int64) bool {
	now := time.Now()
	return timestamp >= now.Add(-keysetUpgradeFreshness).UnixNano() &&
		timestamp <= now.Add(keysetUpgradeFreshness).UnixNano()
}

func lockActiveOperator(ctx context.Context, tx pgx.Tx, operatorID string) error {
	var status, onboarding string
	err := tx.QueryRow(ctx, `SELECT status, onboarding_state FROM operators WHERE id = $1 FOR UPDATE`, operatorID).Scan(&status, &onboarding)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrKeysetUpgradeRejected
	}
	if err != nil {
		return err
	}
	if status != "active" || onboarding != "active" {
		return ErrKeysetUpgradeRejected
	}
	return nil
}

func indexedKeysetHash(keys map[int]KeyRecord) []byte {
	payload := canon.New("soholink/operator-active-keyset/v1")
	for i := 0; i < KeyIndexCount; i++ {
		key := keys[i]
		payload.String(key.Algo)
		payload.Bytes(key.PublicKey)
	}
	hash := sha256.Sum256(payload.Sum())
	return hash[:]
}

func upgradeKeyMap(keys [][]byte) map[int]KeyRecord {
	records := make(map[int]KeyRecord, len(keys))
	for i, key := range keys {
		records[i] = KeyRecord{Algo: protoop.AlgoMLDSA65, PublicKey: key}
	}
	return records
}

// activateKeysetUpgrade runs inside the conformance finalization transaction.
func (r *Repository) activateKeysetUpgrade(ctx context.Context, tx pgx.Tx, operatorID string, previousHash []byte, keys [][]byte, thresholds []int32) error {
	if err := lockActiveOperator(ctx, tx, operatorID); err != nil {
		return err
	}
	current, err := r.activeKeyMapTx(ctx, tx, operatorID)
	if err != nil {
		return err
	}
	if !bytes.Equal(indexedKeysetHash(current), previousHash) {
		return ErrKeysetUpgradeStale
	}
	if _, err := tx.Exec(ctx, `UPDATE operator_keys SET state = 'retired'
		WHERE operator_id = $1 AND state = 'active'`, operatorID); err != nil {
		return err
	}
	for i, key := range keys {
		if _, err := tx.Exec(ctx, `INSERT INTO operator_keys
			(operator_id, key_index, public_key, algo, expiration_threshold)
			VALUES ($1, $2, $3, $4, $5)`, operatorID, i, key, protoop.AlgoMLDSA65, thresholds[i]); err != nil {
			return err
		}
	}
	return nil
}

// AuthenticateTransmission validates the live keys, records replay state, and
// accounts for usage under the same operator lock as a whole-set cutover.
func (r *Repository) AuthenticateTransmission(ctx context.Context, coordinatorID string, message protoop.OperatorTransmission, nonceExpiry time.Time) (bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if err := lockActiveOperator(ctx, tx, message.OperatorID); err != nil {
		return false, err
	}
	if !freshOperatorTimestamp(message.TsUnixNano) || message.Seq > math.MaxInt64 {
		return false, ErrOperatorReplayCheck
	}
	current, err := r.activeKeyMapTx(ctx, tx, message.OperatorID)
	if err != nil {
		return false, err
	}
	for _, key := range current {
		if key.Algo != message.Algo {
			return false, protoop.ErrAlgoMismatch
		}
	}
	if err := message.Verify(current); err != nil {
		return false, err
	}
	if err := checkAndAdvance(ctx, tx, message.OperatorID, coordinatorID, message.Seq, message.Nonce, "production", nonceExpiry); err != nil {
		return false, fmt.Errorf("%w: %w", ErrOperatorReplayCheck, err)
	}
	swap, err := recordUsageAndExpire(ctx, tx, message.OperatorID, message.Idx0, message.Idx1)
	if err != nil {
		return false, fmt.Errorf("%w: %w", ErrOperatorUsage, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("%w: %w", ErrOperatorReplayCheck, err)
	}
	return swap, nil
}
