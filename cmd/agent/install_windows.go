//go:build windows

package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"syscall"

	"github.com/NetworkTheoryAppliedResearchInstitute/soholink/internal/agent"
	"golang.org/x/sys/windows/registry"
	"golang.org/x/sys/windows/svc/eventlog"
	"golang.org/x/sys/windows/svc/mgr"
)

// serviceKeyPath is the service's key under HKLM, which holds its
// Environment value.
const serviceKeyPath = `SYSTEM\CurrentControlSet\Services\` + serviceName

// installService registers the agent binary as a Windows service set to
// auto-start, run with --service as the MSI does, and copies the agent
// settings set in this shell into the service's environment
// (writeServiceEnvironment). Safe to call if the service already exists — it
// updates the config. Requires administrator privileges.
func installService() error {
	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("install service: locate executable: %w", err)
	}
	exePath, err = filepath.Abs(exePath)
	if err != nil {
		return fmt.Errorf("install service: abs path: %w", err)
	}

	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("install service: connect to SCM: %w", err)
	}
	defer m.Disconnect() //nolint:errcheck

	s, err := m.OpenService(serviceName)
	if err == nil {
		// Service already exists — update config and exit.
		defer s.Close()
		cfg, cfgErr := s.Config()
		if cfgErr != nil {
			return fmt.Errorf("install service: read config: %w", cfgErr)
		}
		// --service makes the binary answer the service control manager;
		// without it Windows stops the service as not responding.
		cfg.BinaryPathName = syscall.EscapeArg(exePath) + " --service"
		cfg.StartType = mgr.StartAutomatic
		cfg.DisplayName = "SoHoLINK Node Agent"
		cfg.Description = "Contributes compute capacity to the SoHoLINK network."
		if err := s.UpdateConfig(cfg); err != nil {
			return fmt.Errorf("install service: update config: %w", err)
		}
		return finishInstall()
	}

	s, err = m.CreateService(serviceName, exePath, mgr.Config{
		StartType:   mgr.StartAutomatic,
		DisplayName: "SoHoLINK Node Agent",
		Description: "Contributes compute capacity to the SoHoLINK network.",
	}, "--service")
	if err != nil {
		return fmt.Errorf("install service: create: %w", err)
	}
	defer s.Close()
	return finishInstall()
}

// finishInstall writes the service's settings and registers its Event Log
// source, as the MSI does.
func finishInstall() error {
	if err := writeServiceEnvironment(); err != nil {
		return err
	}
	return installEventSource()
}

// installEventSource registers the SoHoLINKAgent source in the Application
// log, with EventCreate.exe as its message file, unless the MSI or an
// earlier --install already did.
func installEventSource() error {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE,
		`SYSTEM\CurrentControlSet\Services\EventLog\Application\`+serviceName, registry.QUERY_VALUE)
	if err == nil {
		k.Close()
		return nil
	}
	if err := eventlog.InstallAsEventCreate(serviceName, eventlog.Error|eventlog.Warning|eventlog.Info); err != nil {
		return fmt.Errorf("install service: register event source: %w", err)
	}
	return nil
}

// dropRegisterToken removes the one-time registration token from the
// service's Environment value once the node is claimed. Any local user can
// read the service's key, and the token is no longer needed. A failure is
// logged and is not fatal: the token is already used.
func dropRegisterToken() {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, serviceKeyPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		slog.Warn("remove registration token from service settings", "err", err)
		return
	}
	defer k.Close()
	lines, _, err := k.GetStringsValue("Environment")
	if err != nil {
		if !errors.Is(err, registry.ErrNotExist) {
			slog.Warn("remove registration token from service settings", "err", err)
		}
		return
	}
	kept, removed := withoutSetting(lines, "AGENT_REGISTER_TOKEN")
	if !removed {
		return
	}
	if err := k.SetStringsValue("Environment", kept); err != nil {
		slog.Warn("remove registration token from service settings", "err", err)
		return
	}
	slog.Info("registration token removed from the service settings")
}

// writeServiceEnvironment copies the agent settings that are set in this
// shell (serviceEnvKeys) into the service's Environment value: a multi-string
// value on the service's own key, the one place Windows reads a service's
// environment from. Settings already there and not set in this shell stay,
// except a registration token once the node is claimed: it is used, and any
// local user can read the key.
func writeServiceEnvironment() error {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, serviceKeyPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("install service: open service key: %w", err)
	}
	defer k.Close()

	existing, _, err := k.GetStringsValue("Environment")
	if err != nil && !errors.Is(err, registry.ErrNotExist) {
		return fmt.Errorf("install service: read environment: %w", err)
	}
	env := mergeServiceEnvironment(existing, os.Getenv)
	if _, err := agent.LoadConfig(agent.DefaultConfigPath()); err == nil {
		env, _ = withoutSetting(env, "AGENT_REGISTER_TOKEN")
	}
	if len(env) == 0 && len(existing) == 0 {
		return nil
	}
	if err := k.SetStringsValue("Environment", env); err != nil {
		return fmt.Errorf("install service: write environment: %w", err)
	}
	return nil
}

// removeService stops and removes the Windows service. Requires administrator
// privileges. Returns nil if the service does not exist.
func removeService() error {
	m, err := mgr.Connect()
	if err != nil {
		return fmt.Errorf("remove service: connect to SCM: %w", err)
	}
	defer m.Disconnect() //nolint:errcheck

	s, err := m.OpenService(serviceName)
	if err != nil {
		// Service not installed — nothing to do.
		return nil
	}
	defer s.Close()

	if err := s.Delete(); err != nil {
		return fmt.Errorf("remove service: delete: %w", err)
	}
	_ = eventlog.Remove(serviceName) // not there if never installed
	return nil
}
