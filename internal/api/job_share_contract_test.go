package api

import (
	"encoding/json"
	"testing"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/agent"
)

// The agent holds a container to the share it receives with the job, so the
// server's field names must be the ones the agent reads.
func TestJobEntry_ShareReachesAgent(t *testing.T) {
	data, err := json.Marshal([]jobEntry{{JobID: "job-1", Image: "img", CPUCores: 2, RAMMB: 4096}})
	if err != nil {
		t.Fatal(err)
	}
	var got []agent.JobAssignment
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].CPUCores == nil || got[0].RAMMB == nil ||
		*got[0].CPUCores != 2 || *got[0].RAMMB != 4096 {
		t.Fatalf("agent read %+v from %s", got, data)
	}
	caps, ok := agent.JobCaps(got[0], agent.HardwareProfile{CPUCores: 8, RAMMB: 16384})
	if !ok || caps.CPUCores != 2 || caps.RAMBytes != 4096*1024*1024 {
		t.Errorf("caps = %+v (ok %v), want 2 cores and 4096 MB", caps, ok)
	}
}
