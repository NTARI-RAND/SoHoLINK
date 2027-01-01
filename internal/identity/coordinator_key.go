package identity

import (
	"crypto/mldsa"
	"encoding/hex"
	"errors"
	"os"

	"github.com/NTARI-RAND/sohocloud-protocol/signature"
)

// CoordinatorMLDSA65Key loads the optional coordinator signing secret and
// verifies it before either command can publish signatures.
func CoordinatorMLDSA65Key() (*mldsa.PrivateKey, error) {
	encoded := os.Getenv("COORDINATOR_MLDSA65_SEED")
	if encoded == "" {
		return nil, nil
	}
	seed, err := hex.DecodeString(encoded)
	if err != nil || len(seed) != mldsa.PrivateKeySize {
		return nil, errors.New("COORDINATOR_MLDSA65_SEED must contain 32 hex-encoded bytes")
	}
	key, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seed)
	if err != nil {
		return nil, errors.New("COORDINATOR_MLDSA65_SEED could not initialize the signing key")
	}
	probe := []byte("soholink-coordinator-key-self-test-v1")
	sig, err := signature.SignMLDSA65(key, probe)
	if err != nil || !signature.Verify(signature.MLDSA65, key.PublicKey().Bytes(), probe, sig) {
		return nil, errors.New("COORDINATOR_MLDSA65_SEED failed the signing self-test")
	}
	return key, nil
}
