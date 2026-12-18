package agent

import "testing"

func TestJobCaps(t *testing.T) {
	ptr := func(v int) *int { return &v }
	ptr64 := func(v int64) *int64 { return &v }
	const gib = int64(1024 * 1024 * 1024)
	host := HardwareProfile{CPUCores: 8, RAMMB: 16384}

	cases := []struct {
		name      string
		job       JobAssignment
		hw        HardwareProfile
		wantOK    bool
		wantCores int
		wantRAM   int64
	}{
		{"share fits the host", JobAssignment{CPUCores: ptr(2), RAMMB: ptr64(4096)}, host, true, 2, 4 * gib},
		{"share larger than the host", JobAssignment{CPUCores: ptr(32), RAMMB: ptr64(65536)}, host, true, 8, 16 * gib},
		{"host not detected", JobAssignment{CPUCores: ptr(2), RAMMB: ptr64(4096)}, HardwareProfile{}, true, 2, 4 * gib},
		{"older control plane sends no share", JobAssignment{}, host, true, 8, 16 * gib},
		{"zero cores", JobAssignment{CPUCores: ptr(0), RAMMB: ptr64(4096)}, host, false, 0, 0},
		{"negative memory", JobAssignment{CPUCores: ptr(2), RAMMB: ptr64(-1)}, host, false, 0, 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			caps, ok := JobCaps(c.job, c.hw)
			if ok != c.wantOK {
				t.Fatalf("ok = %v, want %v", ok, c.wantOK)
			}
			if !ok {
				return
			}
			if !caps.CPUEnabled || caps.CPUCores != c.wantCores || caps.RAMBytes != c.wantRAM {
				t.Errorf("caps = %+v, want %d cores and %d bytes", caps, c.wantCores, c.wantRAM)
			}
		})
	}
}
