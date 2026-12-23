package main

import (
	"log"
	"os"
)

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// agentPortSetting is the agent port from the environment. AGENT_PORT was
// TCP_SERVER_PORT before v0.10.0, and the old name keeps working.
func agentPortSetting() string {
	port, old := os.Getenv("AGENT_PORT"), os.Getenv("TCP_SERVER_PORT")
	if port != "" && old != "" && port != old {
		log.Printf("Warning: using AGENT_PORT=%s, not TCP_SERVER_PORT=%s (its old name); remove one\n", port, old)
	}
	return envOr("AGENT_PORT", envOr("TCP_SERVER_PORT", "55001"))
}
