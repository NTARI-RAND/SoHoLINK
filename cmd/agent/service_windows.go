//go:build windows

package main

import (
	"context"
	"log"
	"log/slog"
	"strings"

	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/eventlog"
)

const serviceName = "SoHoLINKAgent"

// eventIDAgent is the event ID of every agent message. The event source uses
// EventCreate.exe as its message file, which takes IDs 1 to 1000.
const eventIDAgent = 1

// maxEventText keeps one message inside the Event Log's limit for a string.
const maxEventText = 31000

// eventLogWriter sends each write (one log record) to the Windows Event Log.
// kind is "error", "warning" or "info"; empty means take it from the record.
type eventLogWriter struct {
	el   *eventlog.Log
	kind string
}

func (w eventLogWriter) Write(p []byte) (int, error) {
	msg := strings.TrimRight(string(p), "\r\n")
	if len(msg) > maxEventText {
		msg = msg[:maxEventText]
	}
	kind := w.kind
	if kind == "" {
		kind = eventKind(msg)
	}
	var err error
	switch kind {
	case "error":
		err = w.el.Error(eventIDAgent, msg)
	case "warning":
		err = w.el.Warning(eventIDAgent, msg)
	default:
		err = w.el.Info(eventIDAgent, msg)
	}
	if err != nil {
		return 0, err
	}
	return len(p), nil
}

// agentService implements svc.Handler so the agent binary can run as a
// Windows service. The Execute method bridges the service control manager
// signals into the existing context-based shutdown mechanism.
type agentService struct {
	cancel context.CancelFunc
}

func (s *agentService) Execute(_ []string, req <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	status <- svc.Status{
		State:   svc.Running,
		Accepts: svc.AcceptStop | svc.AcceptShutdown,
	}

	for cr := range req {
		switch cr.Cmd {
		case svc.Stop, svc.Shutdown:
			status <- svc.Status{State: svc.StopPending}
			s.cancel()
			return false, 0
		default:
			slog.Warn("unexpected service control command", "cmd", cr.Cmd)
		}
	}
	return false, 0
}

// runAsService starts the Windows service control loop. It calls runMain
// with a cancellable context so Stop/Shutdown signals propagate cleanly.
func runAsService() error {
	// A service has no console, so the agent's messages, including why it
	// stops (for example a missing setting), go to the Windows Event Log:
	// the Application log, source SoHoLINKAgent. No file is opened, so there
	// is no path another user could redirect. If the log cannot be opened,
	// the old behavior stays.
	if el, err := eventlog.Open(serviceName); err == nil {
		defer el.Close()
		slog.SetDefault(slog.New(slog.NewTextHandler(eventLogWriter{el: el},
			&slog.HandlerOptions{ReplaceAttr: dropTime})))
		// After slog.SetDefault, so it is not routed through slog at the
		// info level. In the agent, the log package reports only failures.
		log.SetOutput(eventLogWriter{el: el, kind: "error"})
	}
	afterClaim = dropRegisterToken
	slog.Info("agent service starting")

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		runMain(ctx)
		cancel()
	}()
	return svc.Run(serviceName, &agentService{cancel: cancel})
}
