package main

import (
	"log/slog"
	"strings"
)

// serviceEnvKeys are the agent settings that `--install` copies from the
// installing shell into the Windows service's Environment value.
//
// Any local user can read a service's registry key, so no secret is copied:
// not AGENT_TOKEN_SECRET (it belongs in agent.conf), and not
// AGENT_REGISTER_TOKEN. A service installed with --install therefore needs an
// agent.conf already: claim the node first by running the agent once in an
// elevated console with AGENT_REGISTER_TOKEN set, then run --install. The MSI
// does write the token for the first claim, and the service removes it once
// the node is claimed (onClaimed).
var serviceEnvKeys = []string{
	"AGENT_CONTROL_PLANE_ADDR",
	"SPIFFE_ENDPOINT_SOCKET",
	"AGENT_COUNTRY_CODE",
	"AGENT_NODE_CLASS",
	"AGENT_PROVIDER_ID",
	"AGENT_REGION",
}

// mergeServiceEnvironment returns the service's new Environment lines
// (NAME=value). It keeps the existing lines, replaces those whose setting is
// set in getenv, and appends the set settings that were missing, in
// serviceEnvKeys order. A setting that getenv leaves empty is not changed.
func mergeServiceEnvironment(existing []string, getenv func(string) string) []string {
	set := map[string]string{}
	for _, k := range serviceEnvKeys {
		if v := getenv(k); v != "" {
			set[k] = v
		}
	}
	out := make([]string, 0, len(existing)+len(set))
	for _, line := range existing {
		name, _, _ := strings.Cut(line, "=")
		if v, ok := set[name]; ok {
			out = append(out, name+"="+v)
			delete(set, name)
			continue
		}
		if line != "" {
			out = append(out, line)
		}
	}
	for _, k := range serviceEnvKeys {
		if v, ok := set[k]; ok {
			out = append(out, k+"="+v)
		}
	}
	return out
}

// onClaimed runs on every start, once the node is claimed (agent.conf was
// loaded or just saved). The Windows service sets it to remove the one-time
// registration token from the service's Environment value, which any local
// user can read. Running it on every start also removes a token that a
// reinstall wrote again, and retries a removal that failed.
var onClaimed = func() {}

// withoutSetting returns lines without the NAME=value line for name, and
// whether there was one.
func withoutSetting(lines []string, name string) ([]string, bool) {
	out := make([]string, 0, len(lines))
	removed := false
	for _, line := range lines {
		if n, _, _ := strings.Cut(line, "="); n == name {
			removed = true
			continue
		}
		out = append(out, line)
	}
	return out, removed
}

// dropTime leaves the time out of a log record. The Windows Event Log
// stamps each event with its own time.
func dropTime(groups []string, a slog.Attr) slog.Attr {
	if len(groups) == 0 && a.Key == slog.TimeKey {
		return slog.Attr{}
	}
	return a
}

// eventKind is the Windows Event Log kind for one record from a slog text
// handler that uses dropTime: "error", "warning" or "info".
func eventKind(record string) string {
	switch {
	case strings.HasPrefix(record, "level=ERROR"):
		return "error"
	case strings.HasPrefix(record, "level=WARN"):
		return "warning"
	default:
		return "info"
	}
}
