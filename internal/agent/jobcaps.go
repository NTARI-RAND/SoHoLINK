package agent

// JobCaps returns the container limits for job: the share of this host that
// the control plane bills the job for (job.CPUCores, job.RAMMB), never more
// than the host has. A host value that was not detected (zero) does not cap.
//
// ok is false when the share is zero or negative. Docker reads a zero limit as
// "no limit", so such a job must not run. A job from a control plane older
// than these fields carries no share (nil); it keeps the old limit, the host.
func JobCaps(job JobAssignment, hw HardwareProfile) (caps CapProfile, ok bool) {
	caps = CapProfile{CPUEnabled: true, CPUCores: hw.CPUCores, RAMBytes: hw.RAMMB * 1024 * 1024}
	if job.CPUCores == nil || job.RAMMB == nil {
		return caps, true
	}
	if *job.CPUCores <= 0 || *job.RAMMB <= 0 {
		return CapProfile{}, false
	}
	if hw.CPUCores <= 0 || *job.CPUCores < hw.CPUCores {
		caps.CPUCores = *job.CPUCores
	}
	if ramBytes := *job.RAMMB * 1024 * 1024; hw.RAMMB <= 0 || ramBytes < caps.RAMBytes {
		caps.RAMBytes = ramBytes
	}
	return caps, true
}
