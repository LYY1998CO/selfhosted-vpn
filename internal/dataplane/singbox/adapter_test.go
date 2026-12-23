package singbox

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/LYY1998CO/selfhosted-vpn/internal/config"
	"github.com/LYY1998CO/selfhosted-vpn/internal/control"
	"github.com/LYY1998CO/selfhosted-vpn/internal/dataplane"
)

func sampleConfig(t *testing.T) *config.DeploymentConfig {
	t.Helper()
	cfg, err := control.DefaultConfig("exit.example.com", 443, "www.cloudflare.com")
	if err != nil {
		t.Fatalf("DefaultConfig failed: %v", err)
	}
	cfg.Users[0].Name = "alice"
	cfg.Routing.ProxyDomains = []string{"example.org"}
	return cfg
}

func TestRenderServerWithReality(t *testing.T) {
	adapter := New()
	cfg := sampleConfig(t)
	raw, err := adapter.RenderServer(cfg)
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
	in := parsed.Inbounds[0]
	if in.TLS == nil || !in.TLS.Enabled || in.TLS.Reality == nil || !in.TLS.Reality.Enabled {
		t.Fatalf("expected Reality TLS to be enabled, got %+v", in.TLS)
	}
	if in.TLS.Reality.PrivateKey != cfg.Reality.PrivateKey {
		t.Fatalf("reality private key mismatch")
	}
	if len(in.Users) != 1 || in.Users[0].Flow != "xtls-rprx-vision" {
		t.Fatalf("expected xtls-rprx-vision flow, got %+v", in.Users)
	}
}

func TestRenderClientMixedAndTUN(t *testing.T) {
	adapter := New()
	cfg := sampleConfig(t)

	// Mixed proxy only
	raw, err := adapter.RenderClient(cfg, "alice", dataplane.ClientOptions{ListenPort: 10809})
	if err != nil {
		t.Fatalf("RenderClient failed: %v", err)
	}
	var mixed boxConfig
	if err := json.Unmarshal(raw, &mixed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(mixed.Inbounds) != 1 || mixed.Inbounds[0].ListenPort != 10809 {
		t.Fatalf("unexpected mixed inbounds: %+v", mixed.Inbounds)
	}
	if mixed.DNS != nil {
		t.Fatal("expected nil DNS when TUN is disabled")
	}
	if mixed.Outbounds[0].TLS == nil || mixed.Outbounds[0].TLS.Reality == nil {
		t.Fatal("expected Reality client TLS config")
	}

	// With TUN enabled
	rawTUN, err := adapter.RenderClient(cfg, "alice", dataplane.ClientOptions{EnableTUN: true})
	if err != nil {
		t.Fatalf("RenderClient TUN failed: %v", err)
	}
	var tunCfg boxConfig
	if err := json.Unmarshal(rawTUN, &tunCfg); err != nil {
		t.Fatalf("invalid TUN JSON: %v", err)
	}
	if len(tunCfg.Inbounds) != 2 || tunCfg.Inbounds[1].Type != "tun" {
		t.Fatalf("expected tun inbound, got %+v", tunCfg.Inbounds)
	}
	if tunCfg.DNS == nil || !tunCfg.Route.AutoDetectInterface {
		t.Fatal("expected DNS and auto_detect_interface when TUN is enabled")
	}
}

func TestExportURI(t *testing.T) {
	adapter := New()
	cfg := sampleConfig(t)
	uri, err := adapter.ExportURI(cfg, "alice")
	if err != nil {
		t.Fatalf("ExportURI failed: %v", err)
	}
	for _, want := range []string{
		"vless://" + cfg.Users[0].UUID + "@exit.example.com:443?",
		"security=reality",
		"pbk=",
		"sid=" + cfg.Reality.ShortID,
		"#selfhosted-vpn-alice",
	} {
		if !strings.Contains(uri, want) {
			t.Errorf("URI %q missing %q", uri, want)
		}
	}
}

func TestRenderClientUnknownUser(t *testing.T) {
	adapter := New()
	if _, err := adapter.RenderClient(sampleConfig(t), "bob", dataplane.ClientOptions{}); err == nil {
		t.Fatal("expected error for unknown user, got nil")
	}
}
