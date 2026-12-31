package orchestrator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/agent"
	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/types"
)

// newOnlineNode is a test helper that builds a NodeEntry with Status "online".
func newOnlineNode(id, country string, cpu, ramMB, storageGB int, gpu bool) NodeEntry {
	return NodeEntry{
		NodeID:        id,
		ParticipantID: "test-provider",
		NodeClass:     "A",
		CountryCode:   country,
		Status:        "online",
		LastHeartbeat: time.Now(),
		HardwareProfile: HardwareProfile{
			CPUCores:  cpu,
			RAMMB:     ramMB,
			StorageGB: storageGB,
			GPUPresent: gpu,
		},
	}
}

func TestNodeRegistry_FindMatch_NoNodesAvailable(t *testing.T) {
	r := NewNodeRegistry()

	_, err := r.FindMatch(MatchRequest{
		WorkloadType: types.MarketplaceAIInference,
		CPUCores:     2,
		RAMMB:        4096,
	})
	if err == nil {
		t.Fatal("expected error for empty registry, got nil")
	}
}

func TestNodeRegistry_FindMatch_NodeSelected(t *testing.T) {
	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-us-1", "US", 8, 16384, 100, false))

	candidates, err := r.FindMatch(MatchRequest{
		WorkloadType: types.MarketplaceBatchCompute,
		CPUCores:     4,
		RAMMB:        8192,
		StorageGB:    50,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(candidates) != 1 {
		t.Fatalf("expected 1 candidate, got %d", len(candidates))
	}
	if candidates[0].NodeID != "node-us-1" {
		t.Errorf("expected node-us-1, got %s", candidates[0].NodeID)
	}
}

func TestNodeRegistry_FindMatch_GeoConstraint(t *testing.T) {
	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-us-1", "US", 8, 16384, 100, false))
	r.Register(newOnlineNode("node-gb-1", "GB", 8, 16384, 100, false))

	candidates, err := r.FindMatch(MatchRequest{
		WorkloadType:      types.MarketplaceBatchCompute,
		CountryConstraint: "US",
		CPUCores:          2,
		RAMMB:             4096,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(candidates) != 1 {
		t.Fatalf("expected 1 candidate, got %d", len(candidates))
	}
	if candidates[0].CountryCode != "US" {
		t.Errorf("expected US node, got %s", candidates[0].CountryCode)
	}
}

func TestNodeRegistry_FindMatch_GPURequired(t *testing.T) {
	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-cpu-only", "US", 8, 16384, 100, false))
	r.Register(newOnlineNode("node-gpu-1", "US", 8, 16384, 100, true))

	candidates, err := r.FindMatch(MatchRequest{
		WorkloadType: types.MarketplaceAIInference,
		CPUCores:     2,
		RAMMB:        4096,
		GPURequired:  true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(candidates) != 1 {
		t.Fatalf("expected 1 GPU candidate, got %d", len(candidates))
	}
	if candidates[0].NodeID != "node-gpu-1" {
		t.Errorf("expected node-gpu-1, got %s", candidates[0].NodeID)
	}
}

func TestNodeRegistry_FindMatch_OfflineNodeExcluded(t *testing.T) {
	r := NewNodeRegistry()
	offline := newOnlineNode("node-offline", "US", 8, 16384, 100, false)
	offline.Status = "offline"
	r.Register(offline)

	_, err := r.FindMatch(MatchRequest{
		WorkloadType: types.MarketplaceBatchCompute,
		CPUCores:     2,
		RAMMB:        4096,
	})
	if err == nil {
		t.Fatal("expected error: offline node should not match")
	}
}

func TestNodeRegistry_FindMatch_InsufficientResources(t *testing.T) {
	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-small", "US", 2, 2048, 20, false))

	_, err := r.FindMatch(MatchRequest{
		WorkloadType: types.MarketplaceBatchCompute,
		CPUCores:     8,
		RAMMB:        16384,
		StorageGB:    100,
	})
	if err == nil {
		t.Fatal("expected error: node does not meet resource requirements")
	}
}

func TestNodeRegistry_Heartbeat_UnknownNode(t *testing.T) {
	r := NewNodeRegistry()
	err := r.Heartbeat("nonexistent-node")
	if err == nil {
		t.Fatal("expected error for heartbeat on unknown node")
	}
}

func TestNodeRegistry_Evict(t *testing.T) {
	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-1", "US", 4, 8192, 50, false))

	r.Evict("node-1")

	_, err := r.FindMatch(MatchRequest{CPUCores: 1, RAMMB: 1024})
	if err == nil {
		t.Fatal("expected error after eviction")
	}
}

func TestNodeRegistry_EvictStale(t *testing.T) {
	r := NewNodeRegistry()

	stale := newOnlineNode("node-stale", "US", 4, 8192, 50, false)
	stale.LastHeartbeat = time.Now().Add(-10 * time.Minute)
	r.Register(stale)

	fresh := newOnlineNode("node-fresh", "US", 4, 8192, 50, false)
	r.Register(fresh)

	// Evict anything older than 5 minutes.
	r.evictStale(5 * time.Minute)

	candidates, err := r.FindMatch(MatchRequest{CPUCores: 1, RAMMB: 1024})
	if err != nil {
		t.Fatalf("expected fresh node to survive eviction: %v", err)
	}
	if len(candidates) != 1 || candidates[0].NodeID != "node-fresh" {
		t.Errorf("expected only node-fresh, got %+v", candidates)
	}
}

func TestSubmitJobRequest_Validate(t *testing.T) {
	cases := []struct {
		name        string
		req         SubmitJobRequest
		wantErr     bool
		errContains string
	}{
		{
			name:    "valid",
			req:     SubmitJobRequest{ConsumerID: "c", WorkloadType: types.MarketplaceAppHosting, CPUCores: 1, RAMMB: 512},
			wantErr: false,
		},
		{
			name:        "compute job without cores",
			req:         SubmitJobRequest{ConsumerID: "c", WorkloadType: types.MarketplaceAppHosting, RAMMB: 512},
			wantErr:     true,
			errContains: "must be positive",
		},
		{
			name:        "storage job without memory",
			req:         SubmitJobRequest{ConsumerID: "c", WorkloadType: types.MarketplaceObjectStorage, CPUCores: 1},
			wantErr:     true,
			errContains: "must be positive",
		},
		{
			name:        "negative storage",
			req:         SubmitJobRequest{ConsumerID: "c", WorkloadType: types.MarketplaceBatchCompute, CPUCores: 1, RAMMB: 512, StorageGB: -1},
			wantErr:     true,
			errContains: "must be positive",
		},
		{
			name:        "print job without cores",
			req:         SubmitJobRequest{ConsumerID: "c", WorkloadType: types.MarketplacePrint3D},
			wantErr:     true,
			errContains: "must be positive",
		},
		{
			name:    "print job with cores and memory",
			req:     SubmitJobRequest{ConsumerID: "c", WorkloadType: types.MarketplacePrint3D, CPUCores: 1, RAMMB: 512},
			wantErr: false,
		},
		{
			name:        "empty consumer",
			req:         SubmitJobRequest{WorkloadType: types.MarketplaceAppHosting},
			wantErr:     true,
			errContains: "ConsumerID",
		},
		{
			name:        "empty workload type",
			req:         SubmitJobRequest{ConsumerID: "c"},
			wantErr:     true,
			errContains: "WorkloadType is required",
		},
		{
			name:        "unknown workload type",
			req:         SubmitJobRequest{ConsumerID: "c", WorkloadType: types.MarketplaceWorkloadType("banana")},
			wantErr:     true,
			errContains: "banana",
		},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if !strings.Contains(err.Error(), tc.errContains) {
					t.Errorf("error %q does not contain %q", err.Error(), tc.errContains)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
			}
		})
	}
}

// writeTempAllowlist marshals al to a temp file and returns its path.
func writeTempAllowlist(t *testing.T, al agent.Allowlist) string {
	t.Helper()
	data, err := json.Marshal(al)
	if err != nil {
		t.Fatalf("marshal allowlist: %v", err)
	}
	path := filepath.Join(t.TempDir(), "allowlist.json")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatalf("write allowlist: %v", err)
	}
	return path
}

func TestSubmitJob_RejectsImageNotInAllowlist(t *testing.T) {
	path := writeTempAllowlist(t, agent.Allowlist{
		Version:  1,
		IssuedAt: time.Now(),
		Entries: []agent.AllowlistEntry{
			{
				Name:   "soholink/compute-worker",
				Digest: "sha256:0000000000000000000000000000000000000000000000000000000000000000",
				Type:   agent.WorkloadCompute,
				Egress: agent.EgressOutbound,
			},
		},
	})
	orch := New(nil, NewNodeRegistry(), nil, nil, path, false, 0)

	_, err := orch.SubmitJob(context.Background(), SubmitJobRequest{
		ConsumerID:     "c1",
		WorkloadType:   types.MarketplaceAppHosting,
		ContainerImage: "soholink/other-worker@sha256:1111111111111111111111111111111111111111111111111111111111111111",
		CPUCores:       1,
		RAMMB:          512,
	})
	if err == nil {
		t.Fatal("expected error for image not in allowlist, got nil")
	}
	if !strings.Contains(err.Error(), "image not in allowlist") {
		t.Errorf("expected 'image not in allowlist' in error, got: %v", err)
	}
}

func TestSubmitJob_RejectsMappingInconsistency(t *testing.T) {
	// Allowlist declares image as storage, but ai_inference maps to compute.
	path := writeTempAllowlist(t, agent.Allowlist{
		Version:  1,
		IssuedAt: time.Now(),
		Entries: []agent.AllowlistEntry{
			{
				Name:   "soholink/storage-worker",
				Digest: "sha256:1111111111111111111111111111111111111111111111111111111111111111",
				Type:   agent.WorkloadStorage,
				Egress: agent.EgressOutbound,
			},
		},
	})
	orch := New(nil, NewNodeRegistry(), nil, nil, path, false, 0)

	_, err := orch.SubmitJob(context.Background(), SubmitJobRequest{
		ConsumerID:     "c1",
		WorkloadType:   types.MarketplaceAIInference,
		ContainerImage: "soholink/storage-worker@sha256:1111111111111111111111111111111111111111111111111111111111111111",
		CPUCores:       1,
		RAMMB:          512,
	})
	if err == nil {
		t.Fatal("expected error for workload type mismatch, got nil")
	}
	if !strings.Contains(err.Error(), "workload type mismatch") {
		t.Errorf("expected 'workload type mismatch' in error, got: %v", err)
	}
}

// ── UpdateOptOut + opt-out filter (B6) ───────────────────────────────────────

func TestNodeRegistry_UpdateOptOut_ErrorOnUnknownNode(t *testing.T) {
	r := NewNodeRegistry()
	err := r.UpdateOptOut("ghost-node", NodeOptOutState{OptOutCompute: true})
	if err == nil {
		t.Fatal("expected error for unknown node, got nil")
	}
}

func TestNodeRegistry_UpdateOptOut_PersistsState(t *testing.T) {
	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-1", "US", 8, 16384, 100, false))

	if err := r.UpdateOptOut("node-1", NodeOptOutState{
		OptOutCompute:     true,
		HasEnabledPrinter: true,
	}); err != nil {
		t.Fatalf("UpdateOptOut: %v", err)
	}

	// Read back via FindMatch with WorkloadType="" so opt-out filter is bypassed.
	candidates, err := r.FindMatch(MatchRequest{CPUCores: 1, RAMMB: 1024})
	if err != nil {
		t.Fatalf("FindMatch: %v", err)
	}
	if len(candidates) != 1 {
		t.Fatalf("expected 1 candidate, got %d", len(candidates))
	}
	if !candidates[0].OptOutCompute {
		t.Errorf("OptOutCompute = false, want true")
	}
	if !candidates[0].HasEnabledPrinter {
		t.Errorf("HasEnabledPrinter = false, want true")
	}
}

func TestNodeRegistry_FindMatch_ExcludesOptOutCompute(t *testing.T) {
	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-1", "US", 8, 16384, 100, false))
	if err := r.UpdateOptOut("node-1", NodeOptOutState{OptOutCompute: true}); err != nil {
		t.Fatalf("UpdateOptOut: %v", err)
	}

	_, err := r.FindMatch(MatchRequest{
		WorkloadType: types.MarketplaceBatchCompute,
		CPUCores:     1,
		RAMMB:        1024,
	})
	if err == nil {
		t.Fatal("expected no candidates: node opted out of compute")
	}
}

func TestNodeRegistry_FindMatch_OptOutDoesNotAffectOtherCategory(t *testing.T) {
	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-1", "US", 8, 16384, 100, false))
	if err := r.UpdateOptOut("node-1", NodeOptOutState{OptOutCompute: true}); err != nil {
		t.Fatalf("UpdateOptOut: %v", err)
	}

	// Storage workload — node opted out of compute, not storage. Should match.
	candidates, err := r.FindMatch(MatchRequest{
		WorkloadType: types.MarketplaceObjectStorage,
		CPUCores:     1,
		RAMMB:        1024,
	})
	if err != nil {
		t.Fatalf("FindMatch: %v", err)
	}
	if len(candidates) != 1 || candidates[0].NodeID != "node-1" {
		t.Errorf("expected node-1 to match storage workload, got %v", candidates)
	}
}

func TestNodeRegistry_FindMatch_PrintingRequiresEnabledPrinter(t *testing.T) {
	// Temporarily remap MarketplaceAppHosting → WorkloadPrintTraditional so
	// FindMatch's HasEnabledPrinter gate can be exercised via a workload type
	// whose nodes the test helper can construct without a real node_printers row.
	// MarketplacePrintTraditional now routes to printing natively, but
	// the in-memory NodeEntry has no printer-state helper — this remap keeps
	// the test self-contained at the registry layer.
	original := marketplaceToAgent[types.MarketplaceAppHosting]
	marketplaceToAgent[types.MarketplaceAppHosting] = agent.WorkloadPrintTraditional
	defer func() { marketplaceToAgent[types.MarketplaceAppHosting] = original }()

	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-1", "US", 8, 16384, 100, false))
	// Default: HasEnabledPrinter = false; OptOutPrinting = false.

	// First call: should fail because no enabled printer.
	if _, err := r.FindMatch(MatchRequest{
		WorkloadType: types.MarketplaceAppHosting,
		CPUCores:     1,
		RAMMB:        1024,
	}); err == nil {
		t.Fatal("expected no candidates: node has no enabled printers")
	}

	// Enable a printer; should now match.
	if err := r.UpdateOptOut("node-1", NodeOptOutState{HasEnabledPrinter: true}); err != nil {
		t.Fatalf("UpdateOptOut: %v", err)
	}
	candidates, err := r.FindMatch(MatchRequest{
		WorkloadType: types.MarketplaceAppHosting,
		CPUCores:     1,
		RAMMB:        1024,
	})
	if err != nil {
		t.Fatalf("FindMatch after enable: %v", err)
	}
	if len(candidates) != 1 {
		t.Errorf("expected 1 candidate after enabling printer, got %d", len(candidates))
	}

	// Now opt out of printing; should fail again even with enabled printer.
	if err := r.UpdateOptOut("node-1", NodeOptOutState{
		OptOutPrinting:    true,
		HasEnabledPrinter: true,
	}); err != nil {
		t.Fatalf("UpdateOptOut: %v", err)
	}
	if _, err := r.FindMatch(MatchRequest{
		WorkloadType: types.MarketplaceAppHosting,
		CPUCores:     1,
		RAMMB:        1024,
	}); err == nil {
		t.Fatal("expected no candidates: node opted out of printing")
	}
}

// ── B4 commit 5: ExcludedNodeIDs filter ──────────────────────────────────────

func TestFindMatch_ExcludedNodeIDs(t *testing.T) {
	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-A", "US", 8, 16384, 100, false))
	r.Register(newOnlineNode("node-B", "US", 8, 16384, 100, false))

	req := MatchRequest{CPUCores: 1, RAMMB: 1024}

	// Both nodes visible without exclusion.
	all, err := r.FindMatch(req)
	if err != nil {
		t.Fatalf("FindMatch without exclusion: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("expected 2 candidates, got %d", len(all))
	}

	// Exclude node-A — only node-B should remain.
	req.ExcludedNodeIDs = []string{"node-A"}
	one, err := r.FindMatch(req)
	if err != nil {
		t.Fatalf("FindMatch with one excluded: %v", err)
	}
	if len(one) != 1 {
		t.Fatalf("expected 1 candidate after excluding node-A, got %d", len(one))
	}
	if one[0].NodeID != "node-B" {
		t.Errorf("expected node-B, got %s", one[0].NodeID)
	}

	// Exclude both — expect no candidates.
	req.ExcludedNodeIDs = []string{"node-A", "node-B"}
	if _, err := r.FindMatch(req); err == nil {
		t.Fatal("expected error when all nodes excluded, got nil")
	}
}

// ── B4: print confirmation gate (canonical hash + flag routing) ───────────────

func TestCanonicalJobSpecHash_Deterministic(t *testing.T) {
	req := SubmitJobRequest{
		WorkloadType:      types.MarketplacePrintTraditional,
		ContainerImage:    "soholink/print-worker@sha256:aaaa",
		CPUCores:          4,
		RAMMB:             8192,
		StorageGB:         50,
		GPURequired:       false,
		CountryConstraint: "US",
	}
	h1, err := canonicalJobSpecHash(req)
	if err != nil {
		t.Fatalf("canonicalJobSpecHash: %v", err)
	}
	h2, err := canonicalJobSpecHash(req)
	if err != nil {
		t.Fatalf("canonicalJobSpecHash second call: %v", err)
	}
	if string(h1) != string(h2) {
		t.Error("canonicalJobSpecHash is not deterministic for identical inputs")
	}
}

func TestCanonicalJobSpecHash_ContainerImageAffectsHash(t *testing.T) {
	base := SubmitJobRequest{
		WorkloadType:   types.MarketplacePrintTraditional,
		ContainerImage: "soholink/print-worker@sha256:aaaa",
		CPUCores:       4,
		RAMMB:          8192,
	}
	different := base
	different.ContainerImage = "soholink/print-worker@sha256:bbbb"

	h1, err := canonicalJobSpecHash(base)
	if err != nil {
		t.Fatalf("canonicalJobSpecHash: %v", err)
	}
	h2, err := canonicalJobSpecHash(different)
	if err != nil {
		t.Fatalf("canonicalJobSpecHash different image: %v", err)
	}
	if string(h1) == string(h2) {
		t.Error("expected different hashes for different container images")
	}
}

func TestCanonicalJobSpecHash_ConsumerIDExcluded(t *testing.T) {
	// ConsumerID is an orchestrator-internal identity, not part of the spec
	// a contributor acknowledges. Changing it must not change the hash.
	base := SubmitJobRequest{
		ConsumerID:     "consumer-A",
		WorkloadType:   types.MarketplacePrintTraditional,
		ContainerImage: "soholink/print-worker@sha256:aaaa",
		CPUCores:       4,
		RAMMB:          8192,
	}
	different := base
	different.ConsumerID = "consumer-B"

	h1, err := canonicalJobSpecHash(base)
	if err != nil {
		t.Fatalf("canonicalJobSpecHash: %v", err)
	}
	h2, err := canonicalJobSpecHash(different)
	if err != nil {
		t.Fatalf("canonicalJobSpecHash different consumer: %v", err)
	}
	if string(h1) != string(h2) {
		t.Error("ConsumerID should not affect the spec hash")
	}
}

func TestSubmitJob_PrintConfirmGate_FlagOff_WritesScheduled(t *testing.T) {
	// When printConfirmEnabled is false, a print job takes the scheduled path.
	// With an empty registry FindMatch returns before any DB access, confirming
	// the code did not branch into the confirmation path on its own.
	path := writeTempAllowlist(t, agent.Allowlist{
		Version:  1,
		IssuedAt: time.Now(),
		Entries: []agent.AllowlistEntry{
			{
				Name:   "soholink/print-worker",
				Digest: "sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
				Type:   agent.WorkloadPrintTraditional,
				Egress: agent.EgressOutbound,
			},
		},
	})
	orch := New(nil, NewNodeRegistry(), nil, nil, path, false, 0)

	_, err := orch.SubmitJob(context.Background(), SubmitJobRequest{
		ConsumerID:     "c1",
		WorkloadType:   types.MarketplacePrintTraditional,
		ContainerImage: "soholink/print-worker@sha256:cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc",
		CPUCores:       1,
		RAMMB:          512,
	})
	// Expected: fails at FindMatch ("find nodes: no available nodes match request"),
	// not at any print-confirmation-specific path.
	if err == nil {
		t.Fatal("expected error from empty registry, got nil")
	}
	if !strings.Contains(err.Error(), "find nodes") {
		t.Errorf("expected 'find nodes' error (scheduled path), got: %v", err)
	}
}

// ── C5: ExcludeConsumerParticipantID self-print filter ───────────────────────

func TestNodeRegistry_FindMatch_ExcludesConsumerOwnNode_PrintTraditional(t *testing.T) {
	r := NewNodeRegistry()

	consumerNode := newOnlineNode("node-consumer", "US", 4, 8192, 50, false)
	consumerNode.ParticipantID = "consumer-participant-id"
	consumerNode.HasEnabledPrinter = true
	r.Register(consumerNode)

	otherNode := newOnlineNode("node-other", "US", 4, 8192, 50, false)
	otherNode.ParticipantID = "other-participant-id"
	otherNode.HasEnabledPrinter = true
	r.Register(otherNode)

	candidates, err := r.FindMatch(MatchRequest{
		WorkloadType:                 types.MarketplacePrintTraditional,
		CPUCores:                     1,
		RAMMB:                        1024,
		ExcludeConsumerParticipantID: "consumer-participant-id",
	})
	if err != nil {
		t.Fatalf("FindMatch: %v", err)
	}
	if len(candidates) != 1 {
		t.Fatalf("expected 1 candidate after self-print exclusion, got %d", len(candidates))
	}
	if candidates[0].NodeID == "node-consumer" {
		t.Errorf("FindMatch returned consumer's own node — self-print exclusion failed")
	}
}

func TestNodeRegistry_FindMatch_ExcludesConsumerOwnNode_Print3D(t *testing.T) {
	r := NewNodeRegistry()

	consumerNode := newOnlineNode("node-consumer-3d", "US", 4, 8192, 50, false)
	consumerNode.ParticipantID = "consumer-participant-id"
	consumerNode.HasEnabledPrinter = true
	r.Register(consumerNode)

	otherNode := newOnlineNode("node-other-3d", "US", 4, 8192, 50, false)
	otherNode.ParticipantID = "other-participant-id"
	otherNode.HasEnabledPrinter = true
	r.Register(otherNode)

	candidates, err := r.FindMatch(MatchRequest{
		WorkloadType:                 types.MarketplacePrint3D,
		CPUCores:                     1,
		RAMMB:                        1024,
		ExcludeConsumerParticipantID: "consumer-participant-id",
	})
	if err != nil {
		t.Fatalf("FindMatch: %v", err)
	}
	if len(candidates) != 1 {
		t.Fatalf("expected 1 candidate after self-print exclusion, got %d", len(candidates))
	}
	if candidates[0].NodeID == "node-consumer-3d" {
		t.Errorf("FindMatch returned consumer's own node — self-print exclusion failed for print_3d")
	}
}

// ── B1: same-owner exclusion for ALL workload types ──────────────────────────
// The C5 print-only carve-out is superseded: compute/storage/empty workload
// requests also never match a node owned by the requesting participant.

func registerOwnerPair(t *testing.T, r *NodeRegistry) {
	t.Helper()
	consumerNode := newOnlineNode("node-consumer", "US", 4, 8192, 50, false)
	consumerNode.ParticipantID = "consumer-participant-id"
	r.Register(consumerNode)

	otherNode := newOnlineNode("node-other", "US", 4, 8192, 50, false)
	otherNode.ParticipantID = "other-participant-id"
	r.Register(otherNode)
}

func TestNodeRegistry_FindMatch_ExcludesConsumerOwnNode_Compute(t *testing.T) {
	r := NewNodeRegistry()
	registerOwnerPair(t, r)

	candidates, err := r.FindMatch(MatchRequest{
		WorkloadType:                 types.MarketplaceAppHosting,
		CPUCores:                     1,
		RAMMB:                        1024,
		ExcludeConsumerParticipantID: "consumer-participant-id",
	})
	if err != nil {
		t.Fatalf("FindMatch: %v", err)
	}
	if len(candidates) != 1 || candidates[0].NodeID != "node-other" {
		t.Errorf("expected only node-other for compute (same-owner excluded), got %+v", candidates)
	}
}

func TestNodeRegistry_FindMatch_ExcludesConsumerOwnNode_Storage(t *testing.T) {
	r := NewNodeRegistry()
	registerOwnerPair(t, r)

	candidates, err := r.FindMatch(MatchRequest{
		WorkloadType:                 types.MarketplaceObjectStorage,
		CPUCores:                     1,
		RAMMB:                        1024,
		ExcludeConsumerParticipantID: "consumer-participant-id",
	})
	if err != nil {
		t.Fatalf("FindMatch: %v", err)
	}
	if len(candidates) != 1 || candidates[0].NodeID != "node-other" {
		t.Errorf("expected only node-other for storage (same-owner excluded), got %+v", candidates)
	}
}

func TestNodeRegistry_FindMatch_ExcludesConsumerOwnNode_EmptyWorkloadType(t *testing.T) {
	r := NewNodeRegistry()
	registerOwnerPair(t, r)

	candidates, err := r.FindMatch(MatchRequest{
		CPUCores:                     1,
		RAMMB:                        1024,
		ExcludeConsumerParticipantID: "consumer-participant-id",
	})
	if err != nil {
		t.Fatalf("FindMatch: %v", err)
	}
	if len(candidates) != 1 || candidates[0].NodeID != "node-other" {
		t.Errorf("expected only node-other for empty workload type (same-owner excluded), got %+v", candidates)
	}
}

func TestNodeRegistry_FindMatch_NonOwnerStillMatches(t *testing.T) {
	r := NewNodeRegistry()
	registerOwnerPair(t, r)

	candidates, err := r.FindMatch(MatchRequest{
		WorkloadType:                 types.MarketplaceAppHosting,
		CPUCores:                     1,
		RAMMB:                        1024,
		ExcludeConsumerParticipantID: "unrelated-participant-id",
	})
	if err != nil {
		t.Fatalf("FindMatch: %v", err)
	}
	if len(candidates) != 2 {
		t.Errorf("expected both nodes when requester owns neither, got %d", len(candidates))
	}
}

// ── B2: UpdateLoad ────────────────────────────────────────────────────────────

func TestNodeRegistry_UpdateLoad_ErrorOnUnknownNode(t *testing.T) {
	r := NewNodeRegistry()
	err := r.UpdateLoad("ghost-node", NodeLoadState{CPUUtilPct: 50})
	if err == nil {
		t.Fatal("expected error for unknown node, got nil")
	}
}

func TestNodeRegistry_UpdateLoad_PersistsState(t *testing.T) {
	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-1", "US", 8, 16384, 100, false))

	sampledAt := time.Now()
	if err := r.UpdateLoad("node-1", NodeLoadState{
		OwnerActive: true,
		CPUUtilPct:  42.5,
		SampledAt:   sampledAt,
	}); err != nil {
		t.Fatalf("UpdateLoad: %v", err)
	}

	entry, ok := r.Get("node-1")
	if !ok {
		t.Fatal("Get: node-1 missing")
	}
	if !entry.OwnerActive {
		t.Errorf("OwnerActive = false, want true")
	}
	if entry.CPUUtilPct != 42.5 {
		t.Errorf("CPUUtilPct = %v, want 42.5", entry.CPUUtilPct)
	}
	if !entry.LoadSampledAt.Equal(sampledAt) {
		t.Errorf("LoadSampledAt = %v, want %v", entry.LoadSampledAt, sampledAt)
	}
}

// ── B4: AddInFlight / IsOnline / Get ─────────────────────────────────────────

func TestNodeRegistry_AddInFlight_ClampsAtZero(t *testing.T) {
	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-1", "US", 8, 16384, 100, false))

	r.AddInFlight("node-1", -5)
	if entry, _ := r.Get("node-1"); entry.InFlight != 0 {
		t.Errorf("InFlight after negative-only delta = %d, want 0 (clamped)", entry.InFlight)
	}

	r.AddInFlight("node-1", +3)
	r.AddInFlight("node-1", -1)
	if entry, _ := r.Get("node-1"); entry.InFlight != 2 {
		t.Errorf("InFlight = %d, want 2", entry.InFlight)
	}

	r.AddInFlight("node-1", -10)
	if entry, _ := r.Get("node-1"); entry.InFlight != 0 {
		t.Errorf("InFlight after over-decrement = %d, want 0 (clamped)", entry.InFlight)
	}

	// Missing node is a silent no-op, never a panic.
	r.AddInFlight("ghost-node", +1)
}

func TestNodeRegistry_AddInFlight_Concurrent(t *testing.T) {
	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-1", "US", 8, 16384, 100, false))

	const workers = 8
	const perWorker = 100
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				r.AddInFlight("node-1", +1)
			}
		}()
	}
	wg.Wait()

	if entry, _ := r.Get("node-1"); entry.InFlight != workers*perWorker {
		t.Errorf("InFlight = %d, want %d", entry.InFlight, workers*perWorker)
	}
}

// A node re-registering with refreshed hardware still has its placed jobs.
// The registry owns InFlight, so Register must keep it rather than reset it
// to the caller's zero value.
func TestNodeRegistry_Register_KeepsInFlight(t *testing.T) {
	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-busy", "US", 8, 16384, 100, false))
	r.Register(newOnlineNode("node-idle", "US", 8, 16384, 100, false))
	r.AddInFlight("node-busy", +1)

	r.Register(newOnlineNode("node-busy", "US", 16, 32768, 200, false))

	inFlight := func() map[string]int {
		t.Helper()
		candidates, err := r.FindMatch(MatchRequest{CPUCores: 1})
		if err != nil {
			t.Fatalf("FindMatch: %v", err)
		}
		got := make(map[string]int, len(candidates))
		for _, c := range candidates {
			got[c.NodeID] = c.InFlight
		}
		return got
	}

	got := inFlight()
	if got["node-busy"] != 1 || got["node-idle"] != 0 {
		t.Fatalf("InFlight after hardware refresh = %v, want node-busy 1, node-idle 0", got)
	}
	if entry, _ := r.Get("node-busy"); entry.HardwareProfile.CPUCores != 16 {
		t.Errorf("CPUCores = %d, want the refreshed 16", entry.HardwareProfile.CPUCores)
	}

	r.AddInFlight("node-busy", -1)
	if got := inFlight(); got["node-busy"] != 0 {
		t.Errorf("InFlight after completion = %d, want 0", got["node-busy"])
	}
}

func TestNodeRegistry_IsOnline(t *testing.T) {
	r := NewNodeRegistry()
	r.Register(newOnlineNode("node-online", "US", 8, 16384, 100, false))

	offline := newOnlineNode("node-offline", "US", 8, 16384, 100, false)
	offline.Status = "offline"
	r.Register(offline)

	if !r.IsOnline("node-online") {
		t.Error("IsOnline(node-online) = false, want true")
	}
	if r.IsOnline("node-offline") {
		t.Error("IsOnline(node-offline) = true, want false")
	}
	if r.IsOnline("node-missing") {
		t.Error("IsOnline(node-missing) = true, want false")
	}
}
