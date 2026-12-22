package orchestrator

import (
	"testing"
	"time"
)

func TestRegisterIfAbsent(t *testing.T) {
	r := NewNodeRegistry()
	first := NodeEntry{NodeID: "n1", Status: "online", NodeClass: "C", LastHeartbeat: time.Now()}
	if !r.RegisterIfAbsent(first) {
		t.Fatal("RegisterIfAbsent on an empty registry = false, want true")
	}
	if r.RegisterIfAbsent(NodeEntry{NodeID: "n1", Status: "online", NodeClass: "A"}) {
		t.Fatal("RegisterIfAbsent on a registered node = true, want false")
	}
	got, ok := r.Get("n1")
	if !ok || got.NodeClass != "C" {
		t.Errorf("entry = %+v, want the first registration (class C) kept", got)
	}
}
