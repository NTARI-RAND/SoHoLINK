package main

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// serviceEnvKeys are the agent settings that `--install` copies from the
// installing shell into the Windows service. The first five are the ones the
// MSI writes (installer/windows/SoHoLINK.wxs, component ServiceEnvVars).
// AGENT_TOKEN_SECRET is left out on purpose: any local user can read a
// service's registry key, and that secret belongs in agent.conf.
var serviceEnvKeys = []string{
	"AGENT_CONTROL_PLANE_ADDR",
	"SPIFFE_ENDPOINT_SOCKET",
	"AGENT_REGISTER_TOKEN",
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

// serviceLogDir is where the agent service writes agent.log: the data folder
// the MSI creates, next to agent.conf.
func serviceLogDir() string {
	if dir := os.Getenv("PROGRAMDATA"); dir != "" {
		return filepath.Join(dir, "SoHoLINK")
	}
	return "."
}

// rotatingLog is an append-only log file that moves itself to path+".1"
// (replacing an older one) before a write would take it past max bytes, so it
// keeps at most about twice max on disk. A Windows service has no console, so
// without a file the agent's messages, including why it stopped, are lost.
type rotatingLog struct {
	mu   sync.Mutex
	path string
	max  int64
	f    *os.File
	size int64
}

func newRotatingLog(path string, max int64) (*rotatingLog, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	l := &rotatingLog{path: path, max: max}
	if err := l.open(); err != nil {
		return nil, err
	}
	return l, nil
}

func (l *rotatingLog) open() error {
	f, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	st, err := f.Stat()
	if err != nil {
		f.Close()
		return err
	}
	l.f, l.size = f, st.Size()
	return nil
}

func (l *rotatingLog) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.size > 0 && l.size+int64(len(p)) > l.max {
		l.f.Close()
		_ = os.Remove(l.path + ".1") // Windows cannot rename over a file
		_ = os.Rename(l.path, l.path+".1")
		if err := l.open(); err != nil {
			return 0, err
		}
	}
	n, err := l.f.Write(p)
	l.size += int64(n)
	return n, err
}
