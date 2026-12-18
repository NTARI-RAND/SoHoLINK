package orchestrator

import (
	"encoding/json"
	"reflect"
	"sort"
	"testing"
)

// The stored hardware record uses the Go field names. Metering and the
// marketplace read CPUCores and RAMMB from nodes.hardware_profile, so a json
// tag added here would silently break both.
func TestHardwareProfile_StoredNames(t *testing.T) {
	data, err := json.Marshal(HardwareProfile{CPUCores: 4, RAMMB: 8192})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(got))
	for k := range got {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	want := []string{"BandwidthMbps", "CPUCores", "GPUPresent", "RAMMB", "StorageGB"}
	if !reflect.DeepEqual(keys, want) {
		t.Errorf("stored keys = %v, want %v", keys, want)
	}
}
