package main

import (
	"bytes"
	"log"
	"testing"
)

func TestAgentPortSetting(t *testing.T) {
	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(prev) })

	for _, tc := range []struct {
		name, port, old, want string
		warns                 bool
	}{
		{"neither", "", "", "55001", false},
		{"old name only", "", "6000", "6000", false},
		{"new name only", "7000", "", "7000", false},
		{"both the same", "7000", "7000", "7000", false},
		{"both, different", "7000", "6000", "7000", true},
	} {
		t.Setenv("AGENT_PORT", tc.port)
		t.Setenv("TCP_SERVER_PORT", tc.old)
		buf.Reset()
		if got := agentPortSetting(); got != tc.want {
			t.Errorf("%s: port %s, want %s", tc.name, got, tc.want)
		}
		if warned := buf.Len() > 0; warned != tc.warns {
			t.Errorf("%s: warned %v, want %v: %s", tc.name, warned, tc.warns, buf.String())
		}
	}
}
