package protocoladapter

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/NTARI-RAND/sohocloud-protocol/transport/httpjson"
	"github.com/spiffe/go-spiffe/v2/bundle/x509bundle"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/identity"
	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/operator"
)

// NewHandler mounts the reference httpjson transport for the adapter behind
// SoHoLINK's SPIFFE middleware, per SPEC §7: "SPIFFE binding is applied by
// middleware in front of the handler; the reference handler wires routes and
// JSON only and is not the authenticator." The middleware chain is what gives
// 401/403 their correct statuses — the reference fail() can only 500.
//
// GET /v0/fees is registered PLAIN (SPEC §6: anyone → coord) as an exact
// pattern, which shadows the reference handler's own /v0/fees route so
// operator.ErrNoFeeDeclaration maps to an honest 404 ("nothing published
// yet") instead of a 500.
//
// degraded (SPIRE Workload API unreachable at startup, nil idSource) serves
// 503 on the SPIFFE path while fees stay reachable — mirroring the bespoke
// server's degraded posture. Operator transmissions (via gate) are still
// served: they never depended on SPIRE.
// gate, when non-nil, composes the transport authenticator for the node-side
// /v0 subtree from its two ingredients: `bare` (the reference handler with NO
// transport auth — node authenticity comes from each message's own signature,
// which the adapter verifies) and `spiffeGated` (the RequireSPIFFE+bindNodeID
// path for direct/satellite nodes). It exists so the operator-or-SPIFFE
// selection (which lives in the api package) is injected from cmd/orchestrator,
// keeping this package free of an api import. A nil gate preserves the
// pre-operator behavior: SPIFFE-only.
func NewHandler(a *Adapter, idSource *identity.Source, degraded bool, gate func(bare, spiffeGated http.Handler) http.Handler) http.Handler {
	top := http.NewServeMux()

	top.HandleFunc("GET /v0/fees", func(w http.ResponseWriter, r *http.Request) {
		decl, err := a.Fees(r.Context())
		if err != nil {
			if errors.Is(err, operator.ErrNoFeeDeclaration) {
				http.Error(w, "no fee declaration published", http.StatusNotFound)
				return
			}
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(decl)
	})

	bare := httpjson.Handler(a)
	if degraded {
		// Without SPIRE, the SPIFFE path cannot authenticate anyone and
		// serves 503. The operator path never needed SPIRE: each operator
		// transmission is verified against the operator's registered keys,
		// and each node message against the node's own key, exactly as the
		// /operators/* routes already work in degraded mode (api.New). So
		// with a gate, operator transmissions are still served; everything
		// else gets the 503.
		if gate != nil {
			top.Handle("/v0/", gate(bare, identity.UnavailableHandler()))
		} else {
			top.Handle("/v0/", identity.UnavailableHandler())
		}
		return top
	}
	// idSource is non-nil in production (non-degraded is only reached with a
	// live SPIRE source). Guard anyway: a nil source yields a nil bundle rather
	// than a panic, and RequireSPIFFE then fails every presented cert closed
	// while still 401-ing the no-cert case before it touches the bundle.
	var bundle x509bundle.Source
	if idSource != nil {
		bundle = idSource.BundleSource()
	}
	spiffeGated := identity.RequireSPIFFE(bundle, bindNodeID(bare))
	if gate != nil {
		top.Handle("/v0/", gate(bare, spiffeGated))
	} else {
		top.Handle("/v0/", spiffeGated)
	}
	return top
}
