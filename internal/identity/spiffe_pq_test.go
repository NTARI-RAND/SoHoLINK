package identity

import (
	"crypto/tls"
	"crypto/x509"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/spiffe/go-spiffe/v2/spiffeid"
)

func TestSPIFFEConfigsOfferHybridKeyAgreement(t *testing.T) {
	t.Setenv("GODEBUG", "tlsmlkem=0,tlssecpmlkem=0")

	for _, test := range []struct {
		name   string
		server *tls.Config
		client *tls.Config
	}{
		{
			name:   "server accepts a hybrid-only client",
			server: TLSServerConfigOptional(&Source{}),
			client: &tls.Config{CurvePreferences: []tls.CurveID{tls.X25519MLKEM768}},
		},
		{
			name:   "client reaches a hybrid-only server",
			server: &tls.Config{CurvePreferences: []tls.CurveID{tls.X25519MLKEM768}},
			client: TLSClientConfig(&Source{}, spiffeid.ID{}),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			// httptest supplies a real certificate in place of a running SPIRE agent.
			test.server.GetCertificate = nil
			test.client.GetClientCertificate = nil
			test.client.VerifyPeerCertificate = nil
			test.client.VerifyConnection = nil
			test.client.InsecureSkipVerify = false
			server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNoContent)
			}))
			server.TLS = test.server
			server.StartTLS()
			defer server.Close()

			test.client.RootCAs = x509.NewCertPool()
			test.client.RootCAs.AddCert(server.Certificate())
			client := &http.Client{Transport: &http.Transport{TLSClientConfig: test.client}}
			defer client.CloseIdleConnections()
			resp, err := client.Get(server.URL)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			_, _ = io.Copy(io.Discard, resp.Body)
			if resp.TLS == nil || resp.TLS.Version != tls.VersionTLS13 || resp.StatusCode != http.StatusNoContent {
				t.Fatalf("expected TLS 1.3 and HTTP 204, got %+v and HTTP %d", resp.TLS, resp.StatusCode)
			}
		})
	}
}
