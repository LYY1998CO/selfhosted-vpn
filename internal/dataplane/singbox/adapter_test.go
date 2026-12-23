package singbox

import (
	"encoding/json"
	"testing"

	"github.com/LYY1998CO/selfhosted-vpn/internal/config"
)

func sampleConfig() *config.DeploymentConfig {
	return &config.DeploymentConfig{
		ListenHost: "0.0.0.0",
		ListenPort: 443,
		ServerAddr: "exit.example.com",
		ServerPort: 443,
		LogLevel:   "info",
		Users: []config.User{
			{Name: "alice", UUID: "11111111-2222-4333-8444-555555555555"},
		},
		Routing: config.RoutingRules{
			DefaultRoute: "proxy",
			DirectCIDRs:  []string{"192.168.0.0/16"},
			ProxyDomains: []string{"example.org"},
		},
	}
}

func TestRenderServer(t *testing.T) {
	adapter := New()
	raw, err := adapter.RenderServer(sampleConfig())
	if err != nil {
		t.Fatalf("RenderServer failed: %v", err)
	}

	var parsed boxConfig
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}
	if len(parsed.Inbounds) != 1 || parsed.Inbounds[0].ListenPort != 443 {
		t.Fatalf("unexpected inbounds: %+v", parsed.Inbounds)
	}
	if len(parsed.Inbounds[0].Users) != 1 || parsed.Inbounds[0].Users[0].Name != "alice" {
		t.Fatalf("unexpected users: %+v", parsed.Inbounds[0].Users)
	}
	if parsed.Route.Final != "direct" {
		t.Fatalf("expected final=direct, got %q", parsed.Route.Final)
	}
}

func TestRenderClient(t *testing.T) {
	adapter := New()
	raw, err := adapter.RenderClient(sampleConfig(), "alice")
	if err != nil {
		t.Fatalf("RenderClient failed: %v", err)
	}

	var parsed boxConfig
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}
	if len(parsed.Outbounds) == 0 || parsed.Outbounds[0].Server != "exit.example.com" {
		t.Fatalf("unexpected outbounds: %+v", parsed.Outbounds)
	}
	if len(parsed.Route.Rules) != 2 {
		t.Fatalf("expected 2 routing rules, got %d", len(parsed.Route.Rules))
	}
	if parsed.Route.Final != "proxy" {
		t.Fatalf("expected final=proxy, got %q", parsed.Route.Final)
	}
}

func TestRenderClientUnknownUser(t *testing.T) {
	adapter := New()
	if _, err := adapter.RenderClient(sampleConfig(), "bob"); err == nil {
		t.Fatal("expected error for unknown user, got nil")
	}
}
