package identity

import (
	"context"
	"crypto/tls"
	"fmt"

	"github.com/spiffe/go-spiffe/v2/bundle/x509bundle"
	"github.com/spiffe/go-spiffe/v2/spiffeid"
	"github.com/spiffe/go-spiffe/v2/spiffetls/tlsconfig"
	"github.com/spiffe/go-spiffe/v2/workloadapi"
)

// Source wraps a SPIRE workload API X.509 source.
// It implements both x509svid.Source and x509bundle.Source and auto-rotates
// SVIDs as SPIRE issues new ones (default 1hr TTL).
type Source struct {
	x509Source *workloadapi.X509Source
}

// NewSource connects to the SPIRE agent socket at socketPath and returns a
// Source that streams live X.509 SVIDs. If socketPath is empty the library
// falls back to the SPIFFE_ENDPOINT_SOCKET environment variable.
func NewSource(ctx context.Context, socketPath string) (*Source, error) {
	var opts []workloadapi.X509SourceOption
	if socketPath != "" {
		opts = append(opts, workloadapi.WithClientOptions(workloadapi.WithAddr(socketPath)))
	}
	x509Source, err := workloadapi.NewX509Source(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("create x509 source: %w", err)
	}
	return &Source{x509Source: x509Source}, nil
}

// TLSClientConfig returns a *tls.Config for mTLS outbound calls that presents
// our SVID and requires the server to present serverID.
func TLSClientConfig(source *Source, serverID spiffeid.ID) *tls.Config {
	cfg := tlsconfig.MTLSClientConfig(source.x509Source, source.x509Source, tlsconfig.AuthorizeID(serverID))
	cfg.CurvePreferences = keyExchangeGroups()
	return cfg
}

// TLSServerConfigOptional returns a *tls.Config that presents our SVID as
// the server certificate and requests (but does not require) a client
// certificate. Routes that need SPIFFE authentication check
// r.TLS.PeerCertificates at the HTTP layer via RequireSPIFFE. This allows
// plain-HTTPS clients (Compose healthcheck, Cloudflare tunnel proxy,
// external monitors) to reach /health and /allowlist without a SPIFFE
// identity, while SPIFFE agents presenting their SVID in the TLS handshake
// are still authenticated by RequireSPIFFE.
func TLSServerConfigOptional(source *Source) *tls.Config {
	cfg := tlsconfig.TLSServerConfig(source.x509Source)
	cfg.ClientAuth = tls.RequestClientCert
	cfg.CurvePreferences = keyExchangeGroups()
	return cfg
}

// keyExchangeGroups enables the standardized hybrid exchange explicitly.
// Keep traditional groups available during mixed-version operation.
func keyExchangeGroups() []tls.CurveID {
	return []tls.CurveID{tls.X25519MLKEM768, tls.X25519, tls.CurveP256, tls.CurveP384, tls.CurveP521}
}

// BundleSource exposes the SPIRE trust-bundle source (the underlying
// X509Source satisfies x509bundle.Source). RequireSPIFFE uses it to verify a
// presented client certificate chains to the trust domain before trusting its
// SPIFFE SAN.
func (s *Source) BundleSource() x509bundle.Source {
	return s.x509Source
}

// Close shuts down the X.509 source and releases its SPIRE connection.
func Close(source *Source) error {
	return source.x509Source.Close()
}
