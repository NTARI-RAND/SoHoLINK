package api

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"

	"net/http"
	"time"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/operator"
	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/sounding"

	"github.com/NTARI-RAND/sohocloud-protocol/signature"
	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/identity"
)

// OperatorHeader carries the base64 JSON transmission. ML-DSA uses detached
// signature headers so each field fits within common proxy limits and no
// request body is needed for authentication on GET routes.
const OperatorHeader = "X-SohoCloud-Operator"

const (
	operatorSignature0Header = "X-SohoCloud-Operator-Signature-0"
	operatorSignature1Header = "X-SohoCloud-Operator-Signature-1"
)

// SwapRequiredHeader is set on a successful response when one of the two signing
// keys has reached its expiration threshold, signalling the operator to rotate.
const SwapRequiredHeader = "X-Operator-Swap-Required"

// operatorTimestampWindow is the +/- freshness window applied to the signed
// TsUnixNano. Checked against the exact signed int64, never round-tripped
// through time.Time (SPEC §11.1 / design §6 step 4).
const operatorTimestampWindow = 5 * time.Minute

// operatorNonceRetention is how long a consumed nonce is retained in
// operator_nonces. It must be >= operatorTimestampWindow so a nonce cannot be
// replayed within the freshness window after its row would otherwise be pruned.
const operatorNonceRetention = 10 * time.Minute

// operatorTransmissionWire is the JSON shape carried (base64-encoded) in the
// OperatorHeader. It maps 1:1 onto operator.OperatorTransmission. Byte fields
// are base64 std-encoded.
type operatorTransmissionWire struct {
	OperatorID string `json:"operator_id"`
	TsUnixNano int64  `json:"ts_unix_nano"`
	Nonce      string `json:"nonce"` // base64 std
	Seq        uint64 `json:"seq"`
	Algo       string `json:"algo"`
	Idx0       int    `json:"idx0"`
	Idx1       int    `json:"idx1"`
	Sig0       string `json:"sig0"` // base64 std
	Sig1       string `json:"sig1"` // base64 std
}

// operatorContextKey is the private context key under which a verified
// operator's identity + signing indices are stored for RequireOperator.
type operatorContextKey struct{}

// VerifiedOperator is the identity a successful OperatorAuth places in the
// request context, analogous to the SPIFFE ID placed by RequireSPIFFE.
type VerifiedOperator struct {
	OperatorID string
	Idx0, Idx1 int
}

// operatorVerifier is the subset of *operator.Repository the middleware needs.
// Defined as an interface so tests can substitute a fake without a database.
type operatorVerifier interface {
	GetActiveKeyMap(ctx context.Context, operatorID string) (map[int]operator.KeyRecord, error)
	CheckAndAdvance(ctx context.Context, operatorID, coordinatorID string, seq uint64, nonce []byte, scope string, nonceExpiry time.Time) error
	RecordUsageAndExpire(ctx context.Context, operatorID string, idx0, idx1 int) (bool, error)
}

// OperatorAuth wraps a node-side handler so it REQUIRES a valid 2-of-7 operator
// transmission. This is mutually exclusive per route, NOT additive: a handler
// wrapped with OperatorAuth demands a present-and-valid token; absence is a hard
// 401, never a fall-through to a weaker authenticator. An attacker therefore
// cannot strip the header to downgrade the route.
//
// coordinatorID identifies this coordinator for the per-(operator,coordinator)
// anti-replay window. The verify order mirrors design §6:
//
//  1. header present and decodable,
//     2-7. pure protocol Verify against GetActiveKeyMap (nonce length, algo,
//     distinct indices, index range, key presence, algo-pin, sig validity),
//     where a nil keymap (non-active operator) fails closed,
//  8. anti-replay CAS (CheckAndAdvance) in one fail-closed transaction,
//  9. RecordUsageAndExpire (downstream of CAS => exactly-once), setting
//     X-Operator-Swap-Required on threshold crossing.
func OperatorAuth(repo operatorVerifier, coordinatorID string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hasOperatorHeaders(r.Header) {
			// REQUIRED, not additive: absence is a hard reject.
			writeError(w, http.StatusUnauthorized, "operator transmission required")
			return
		}

		tx, err := decodeOperatorHeaders(r.Header)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "malformed operator transmission")
			return
		}

		// Freshness on the EXACT signed int64 (never through time.Time). Done
		// before the DB/verify work so a stale transmission is cheap to reject.
		nowNano := time.Now().UnixNano()
		windowNano := int64(operatorTimestampWindow)
		if delta := nowNano - tx.TsUnixNano; delta > windowNano || delta < -windowNano {
			writeError(w, http.StatusUnauthorized, "operator transmission timestamp outside freshness window")
			return
		}

		// Steps 5-7: obtain keys via the single chokepoint and run pure Verify.
		// A nil keymap (pending/verified-but-not-active/revoked operator, or a
		// mixed-algo active set) means "authenticate nothing" — Verify against a
		// nil map fails closed (no key at any index). A DB error is also
		// fail-closed.
		km, err := repo.GetActiveKeyMap(r.Context(), tx.OperatorID)
		if err != nil {
			writeError(w, http.StatusUnauthorized, "operator not authenticated")
			return
		}
		if err := tx.Verify(km); err != nil {
			writeError(w, http.StatusUnauthorized, "operator transmission verification failed")
			return
		}

		// Step 8: anti-replay CAS in one fail-closed transaction. Any error
		// (replay or DB failure) rejects — never fail open.
		nonceExpiry := time.Now().Add(operatorNonceRetention)
		if err := repo.CheckAndAdvance(r.Context(), tx.OperatorID, coordinatorID, tx.Seq, tx.Nonce, "production", nonceExpiry); err != nil {
			writeError(w, http.StatusUnauthorized, "operator transmission replay rejected")
			return
		}

		// Step 9: usage accounting + lazy expiry, downstream of the CAS so a
		// replayed transmission (already rejected) never double-counts. A
		// failure here does not undo the accepted transmission; log-and-proceed
		// would leave usage under-counted, so treat a failure as fail-closed to
		// keep expiry accounting sound.
		swapRequired, err := repo.RecordUsageAndExpire(r.Context(), tx.OperatorID, tx.Idx0, tx.Idx1)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "operator usage accounting failed")
			return
		}
		if swapRequired {
			w.Header().Set(SwapRequiredHeader, "true")
		}

		ctx := context.WithValue(r.Context(), operatorContextKey{}, VerifiedOperator{
			OperatorID: tx.OperatorID,
			Idx0:       tx.Idx0,
			Idx1:       tx.Idx1,
		})
		// Bridge the verified operator identity onto the demand-sounding context
		// key so instrumentation deep in the call stack (e.g. orchestrator
		// SubmitJob, which cannot import this package) records the real
		// operator_id without any further plumbing. Observation only.
		ctx = sounding.ContextWithOperatorID(ctx, tx.OperatorID)
		// The verified operator, for authorization below the api package: the
		// protocol adapter binds each /v0 node message to the operator that
		// registered the node (identity.OperatorIDFromContext).
		ctx = identity.WithOperatorID(ctx, tx.OperatorID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// OperatorFromContext retrieves the VerifiedOperator stored by OperatorAuth.
// Returns false if the request did not pass through OperatorAuth.
func OperatorFromContext(ctx context.Context) (VerifiedOperator, bool) {
	v, ok := ctx.Value(operatorContextKey{}).(VerifiedOperator)
	return v, ok
}

func hasOperatorHeaders(header http.Header) bool {
	return len(header.Values(OperatorHeader)) != 0 ||
		len(header.Values(operatorSignature0Header)) != 0 ||
		len(header.Values(operatorSignature1Header)) != 0
}

func decodeOperatorHeaders(header http.Header) (operator.OperatorTransmission, error) {
	reject := errors.New("invalid operator signature headers")
	metadata := header.Values(OperatorHeader)
	if len(metadata) != 1 {
		return operator.OperatorTransmission{}, reject
	}
	tx, err := decodeOperatorHeader(metadata[0])
	if err != nil {
		return operator.OperatorTransmission{}, err
	}
	detached := [2][]string{header.Values(operatorSignature0Header), header.Values(operatorSignature1Header)}
	if tx.Algo != signature.MLDSA65 {
		if len(detached[0])+len(detached[1]) != 0 {
			return operator.OperatorTransmission{}, reject
		}
		return tx, nil
	}
	if len(metadata[0]) > 4096 || len(tx.Sig0)+len(tx.Sig1) != 0 {
		return operator.OperatorTransmission{}, reject
	}
	signatureSize := signature.Size(signature.MLDSA65)
	for i, values := range detached {
		if len(values) != 1 || len(values[0]) != base64.StdEncoding.EncodedLen(signatureSize) {
			return operator.OperatorTransmission{}, reject
		}
		decoded, err := base64.StdEncoding.Strict().DecodeString(values[0])
		if err != nil || len(decoded) != signatureSize {
			return operator.OperatorTransmission{}, reject
		}
		if i == 0 {
			tx.Sig0 = decoded
		} else {
			tx.Sig1 = decoded
		}
	}
	return tx, nil
}

// decodeOperatorHeader base64-decodes and JSON-parses the OperatorHeader into a
// protocol OperatorTransmission. It decodes the byte fields (nonce, sigs) but
// performs NO cryptographic checks — those are the protocol Verify's job.
func decodeOperatorHeader(raw string) (operator.OperatorTransmission, error) {
	jsonBytes, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return operator.OperatorTransmission{}, err
	}
	var wire operatorTransmissionWire
	if err := json.Unmarshal(jsonBytes, &wire); err != nil {
		return operator.OperatorTransmission{}, err
	}
	nonce, err := base64.StdEncoding.DecodeString(wire.Nonce)
	if err != nil {
		return operator.OperatorTransmission{}, err
	}
	sig0, err := base64.StdEncoding.DecodeString(wire.Sig0)
	if err != nil {
		return operator.OperatorTransmission{}, err
	}
	sig1, err := base64.StdEncoding.DecodeString(wire.Sig1)
	if err != nil {
		return operator.OperatorTransmission{}, err
	}
	return operator.OperatorTransmission{
		OperatorID: wire.OperatorID,
		TsUnixNano: wire.TsUnixNano,
		Nonce:      nonce,
		Seq:        wire.Seq,
		Algo:       wire.Algo,
		Idx0:       wire.Idx0,
		Idx1:       wire.Idx1,
		Sig0:       sig0,
		Sig1:       sig1,
	}, nil
}

// EncodeOperatorHeader is the client-side counterpart to decodeOperatorHeader:
// it serializes a signed transmission to the base64 header value. Exported so
// the conformance harness (Suite B) and tests can build the header exactly as a
// real operator would.
func EncodeOperatorHeader(tx operator.OperatorTransmission) string {
	wire := operatorTransmissionWire{
		OperatorID: tx.OperatorID,
		TsUnixNano: tx.TsUnixNano,
		Nonce:      base64.StdEncoding.EncodeToString(tx.Nonce),
		Seq:        tx.Seq,
		Algo:       tx.Algo,
		Idx0:       tx.Idx0,
		Idx1:       tx.Idx1,
		Sig0:       base64.StdEncoding.EncodeToString(tx.Sig0),
		Sig1:       base64.StdEncoding.EncodeToString(tx.Sig1),
	}
	jsonBytes, _ := json.Marshal(wire) //nolint:errcheck // wire has no unmarshalable fields
	return base64.StdEncoding.EncodeToString(jsonBytes)
}

// EncodeOperatorHeaders writes the credential for the transmission's suite.
func EncodeOperatorHeaders(header http.Header, tx operator.OperatorTransmission) {
	header.Del(operatorSignature0Header)
	header.Del(operatorSignature1Header)
	if tx.Algo == signature.MLDSA65 {
		header.Set(operatorSignature0Header, base64.StdEncoding.EncodeToString(tx.Sig0))
		header.Set(operatorSignature1Header, base64.StdEncoding.EncodeToString(tx.Sig1))
		tx.Sig0, tx.Sig1 = nil, nil
	}
	header.Set(OperatorHeader, EncodeOperatorHeader(tx))
}

// OperatorOrSPIFFE gates a route by EITHER a valid operator transmission OR a
// SPIFFE SVID, selected solely by the presence of the OperatorHeader:
//
//   - header present  -> OperatorAuth(operatorNext): the caller authenticates
//     as an OPERATOR (2-of-7 transmission). This is the operator-relay model,
//     where one front end relays many members' nodes and per-node SPIFFE SVIDs
//     do not exist; each message's OWN ed25519 signature carries node
//     authenticity downstream (the adapter verifies it against node_protocol_keys).
//   - header absent   -> spiffeGated: the existing RequireSPIFFE path, for
//     direct/satellite nodes that hold their own SVID.
//
// Neither path is downgradable to the other. Presence of the header alone
// selects the operator path, and OperatorAuth then HARD-rejects a
// malformed/invalid/expired/replayed transmission (401) — it never falls back
// to SPIFFE. Absence never invokes OperatorAuth. An attacker therefore cannot
// strip the header to reach a weaker authenticator, nor add one to bypass SPIFFE.
func OperatorOrSPIFFE(repo operatorVerifier, coordinatorID string, spiffeGated, operatorNext http.Handler) http.Handler {
	operatorPath := OperatorAuth(repo, coordinatorID, operatorNext)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hasOperatorHeaders(r.Header) {
			operatorPath.ServeHTTP(w, r)
			return
		}
		spiffeGated.ServeHTTP(w, r)
	})
}
