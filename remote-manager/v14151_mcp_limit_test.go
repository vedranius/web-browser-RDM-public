package main

import (
	"fmt"
	"strings"
	"testing"
)

// An AI connection may include more than 50 servers; the limit is the policy
// ai_mcp_max_connections (default 1000).
func TestMCPMaxConnectionsPolicy(t *testing.T) {
	e := newMCPEnv(t)
	ids := []int{e.connID}
	for i := 1; i < 120; i++ {
		ids = append(ids, e.addConn(fmt.Sprintf("demo-web-%d", i)))
	}
	body := map[string]interface{}{"name": "many", "conn_ids": ids, "mode": "read_only", "scopes": []string{"read_logs"}}
	code, v := e.user.aiDo("POST", "/api/mcp/grants", body)
	if code != 200 {
		t.Fatalf("120 servers must be allowed by default: %d %v", code, v)
	}
	if n := len(asMap(asMap(v)["grant"])["connections"].([]interface{})); n != 120 {
		t.Fatalf("grant keeps %d servers, want 120", n)
	}
	t.Setenv("WRM_AI_MCP_MAX_CONNECTIONS", "100")
	code, v = e.user.aiDo("POST", "/api/mcp/grants", body)
	if code == 200 || !strings.Contains(fmt.Sprint(v), "at most 100 connections") {
		t.Fatalf("the policy must limit the servers: %d %v", code, v)
	}
}
