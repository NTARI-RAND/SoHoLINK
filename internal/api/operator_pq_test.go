package api

import (
	"bytes"
	"crypto/mldsa"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/operator"
)

func TestOperatorAuthAcceptsMLDSA65DetachedSignatures(t *testing.T) {
	km := make(map[int]operator.KeyRecord)
	keys := make([]*mldsa.PrivateKey, 2)
	for i := range keys {
		key, err := mldsa.GenerateKey(mldsa.MLDSA65())
		if err != nil {
			t.Fatal(err)
		}
		keys[i] = key
		km[i] = operator.KeyRecord{Algo: "ml-dsa-65", PublicKey: key.PublicKey().Bytes()}
	}
	tx := operator.OperatorTransmission{OperatorID: "cloudy", TsUnixNano: time.Now().UnixNano(), Seq: 1, Nonce: bytes.Repeat([]byte{1}, 16)}
	if err := tx.SignMLDSA65(keys[0], keys[1], 0, 1); err != nil {
		t.Fatal(err)
	}

	for _, withBothSignatures := range []bool{true, false} {
		var ran bool
		verifier := &fakeVerifier{km: km}
		handler := OperatorAuth(verifier, "soholink", okHandler(&ran))
		req := httptest.NewRequest(http.MethodGet, "/jobs/poll", nil)
		meta := tx
		meta.Sig0, meta.Sig1 = nil, nil
		req.Header.Set(OperatorHeader, EncodeOperatorHeader(meta))
		req.Header.Set("X-SohoCloud-Operator-Signature-0", base64.StdEncoding.EncodeToString(tx.Sig0))
		if withBothSignatures {
			req.Header.Set("X-SohoCloud-Operator-Signature-1", base64.StdEncoding.EncodeToString(tx.Sig1))
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		want := http.StatusUnauthorized
		if withBothSignatures {
			want = http.StatusOK
		}
		if rec.Code != want || ran != withBothSignatures {
			t.Errorf("complete=%v: got %d and ran=%v, want %d: %s", withBothSignatures, rec.Code, ran, want, rec.Body.String())
		}
	}
}
