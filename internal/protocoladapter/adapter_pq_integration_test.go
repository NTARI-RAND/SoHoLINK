//go:build integration

package protocoladapter

import (
	"crypto/mldsa"
	"errors"

	"testing"

	protoidentity "github.com/NTARI-RAND/sohocloud-protocol/identity"
)

func TestAdapterListingUsesEnrolledMLDSA65Key(t *testing.T) {
	fixture := setupAdapterFixture(t, stubFees{decl: testFeeDecl()})
	key, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fixture.db.Pool.Exec(fixture.ctx, "UPDATE node_protocol_keys SET public_key = $2, algo = 'ml-dsa-65' WHERE node_id = $1", fixture.nodeID, key.PublicKey().Bytes()); err != nil {
		t.Fatal(err)
	}
	classical := fixture.signedListing(1)
	if err := fixture.adapter.SubmitListing(fixture.ctx, classical); !errors.Is(err, ErrBadSignature) {
		t.Errorf("classical listing with quantum-resistant enrollment: %v, want ErrBadSignature", err)
	}
	listing := fixture.signedListing(1)
	if err := listing.SignMLDSA65(key); err != nil {
		t.Fatal(err)
	}
	if err := fixture.adapter.SubmitListing(fixture.ctx, listing); err != nil {
		t.Fatalf("valid ML-DSA listing rejected: %v", err)
	}
}

func TestAdapterPollPublishesMLDSA65Assignments(t *testing.T) {
	fee := testFeeDecl()
	key, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	if err := fee.SignMLDSA65(key); err != nil {
		t.Fatal(err)
	}
	fixture := setupAdapterFixture(t, stubFees{decl: fee})
	adapter, err := NewMLDSA65(fixture.db, fixture.registry, stubFees{decl: fee}, "soholink", key, nil)
	if err != nil {
		t.Fatal(err)
	}
	fixture.seedScheduledJob(t)
	assignments, err := adapter.PollJobs(fixture.ctx, protoidentity.NodeID(fixture.nodeID))
	if err != nil {
		t.Fatal(err)
	}
	if len(assignments) != 1 || !assignments[0].VerifyMLDSA65(key.PublicKey().Bytes()) {
		t.Fatal("expected a verifiable ML-DSA-65 assignment")
	}
}
