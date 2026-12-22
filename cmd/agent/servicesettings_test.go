package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMergeServiceEnvironment(t *testing.T) {
	env := map[string]string{
		"AGENT_CONTROL_PLANE_ADDR": "https://api.example",
		"AGENT_NODE_CLASS":         "B",
		"AGENT_TOKEN_SECRET":       "never-copied",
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

	t.Run("secret never copied", func(t *testing.T) {
		for _, line := range mergeServiceEnvironment(nil, getenv) {
			if strings.HasPrefix(line, "AGENT_TOKEN_SECRET=") {
				t.Errorf("AGENT_TOKEN_SECRET copied into the service environment: %q", line)
			}
		}
	})
}

func TestRotatingLog(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "agent.log")
	l, err := newRotatingLog(path, 10)
	if err != nil {
		t.Fatalf("newRotatingLog: %v", err)
	}
	for _, s := range []string{"aaaaaa", "bbbbbb", "cccccc"} {
		if _, err := l.Write([]byte(s)); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}
	l.f.Close()

	cur, err := os.ReadFile(path)
	if err != nil || string(cur) != "cccccc" {
		t.Errorf("agent.log = %q, %v; want the newest write only", cur, err)
	}
	old, err := os.ReadFile(path + ".1")
	if err != nil || string(old) != "bbbbbb" {
		t.Errorf("agent.log.1 = %q, %v; want the previous file", old, err)
	}
}
