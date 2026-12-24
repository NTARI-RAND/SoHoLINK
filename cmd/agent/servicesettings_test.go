package main

import (
	"bytes"
	"log/slog"
	"reflect"
	"strings"
	"testing"
)

func TestMergeServiceEnvironment(t *testing.T) {
	env := map[string]string{
		"AGENT_CONTROL_PLANE_ADDR": "https://api.example",
		"AGENT_NODE_CLASS":         "B",
		"AGENT_TOKEN_SECRET":       "never-copied",
		"AGENT_REGISTER_TOKEN":     "never-copied-either",
	}
	getenv := func(k string) string { return env[k] }

	t.Run("fresh service", func(t *testing.T) {
		got := mergeServiceEnvironment(nil, getenv)
		want := []string{"AGENT_CONTROL_PLANE_ADDR=https://api.example", "AGENT_NODE_CLASS=B"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("existing lines kept, set ones replaced, empty dropped", func(t *testing.T) {
		existing := []string{"AGENT_NODE_CLASS=C", "", "AGENT_COUNTRY_CODE=DE", "OTHER=1"}
		got := mergeServiceEnvironment(existing, getenv)
		want := []string{"AGENT_NODE_CLASS=B", "AGENT_COUNTRY_CODE=DE", "OTHER=1", "AGENT_CONTROL_PLANE_ADDR=https://api.example"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %q, want %q", got, want)
		}
	})

	t.Run("secrets never copied", func(t *testing.T) {
		for _, line := range mergeServiceEnvironment(nil, getenv) {
			if strings.HasPrefix(line, "AGENT_TOKEN_SECRET=") || strings.HasPrefix(line, "AGENT_REGISTER_TOKEN=") {
				t.Errorf("secret copied into the service environment: %q", line)
			}
		}
	})
}

func TestWithoutSetting(t *testing.T) {
	lines := []string{"AGENT_NODE_CLASS=C", "AGENT_REGISTER_TOKEN=abc", "AGENT_REGISTER_TOKEN_OLD=x"}
	got, removed := withoutSetting(lines, "AGENT_REGISTER_TOKEN")
	want := []string{"AGENT_NODE_CLASS=C", "AGENT_REGISTER_TOKEN_OLD=x"}
	if !removed || !reflect.DeepEqual(got, want) {
		t.Errorf("got %q, %v; want %q, true", got, removed, want)
	}
	if _, removed := withoutSetting(want, "AGENT_REGISTER_TOKEN"); removed {
		t.Error("removed = true with no token line")
	}
}

// TestEventKind checks the kind against real records from the text handler
// the service uses, so a change in slog's format shows up here.
func TestEventKind(t *testing.T) {
	var buf bytes.Buffer
	l := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{ReplaceAttr: dropTime}))
	cases := []struct {
		log  func(string, ...any)
		want string
	}{
		{l.Error, "error"},
		{l.Warn, "warning"},
		{l.Info, "info"},
	}
	for _, c := range cases {
		buf.Reset()
		c.log("required environment variable X is not set", "k", "v")
		rec := buf.String()
		if strings.Contains(rec, "time=") {
			t.Errorf("record keeps the time: %q", rec)
		}
		if got := eventKind(rec); got != c.want {
			t.Errorf("eventKind(%q) = %q, want %q", rec, got, c.want)
		}
	}
	if got := eventKind("plain text"); got != "info" {
		t.Errorf("eventKind(plain text) = %q, want info", got)
	}
}
