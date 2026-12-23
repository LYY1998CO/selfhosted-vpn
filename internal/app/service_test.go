package app

import (
	"path/filepath"
	"testing"

	"github.com/LYY1998CO/selfhosted-vpn/internal/config"
	"github.com/LYY1998CO/selfhosted-vpn/internal/dataplane"
)

func TestServiceLifecycle(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "state.json")
	svc, err := NewService(cfgPath)
	if err != nil {
		t.Fatalf("NewService failed: %v", err)
	}
	defer svc.Close()

	st := svc.Status()
	if st.UserCount != 1 {
		t.Fatalf("expected 1 default user, got %d", st.UserCount)
	}

	if err := svc.UpdateServerSettings("203.0.113.20", 8443, "www.microsoft.com", "warn", true); err != nil {
		t.Fatalf("UpdateServerSettings failed: %v", err)
	}
	cfg := svc.GetConfig()
	if cfg.ServerAddr != "203.0.113.20" || cfg.ServerPort != 8443 || cfg.Reality.ServerName != "www.microsoft.com" {
		t.Fatalf("unexpected updated config: %+v", cfg)
	}

	u, err := svc.AddUser("windows-pc")
	if err != nil {
		t.Fatalf("AddUser failed: %v", err)
	}
	uri, err := svc.ExportURI(u.Name)
	if err != nil || uri == "" {
		t.Fatalf("ExportURI failed: %v", err)
	}

	if err := svc.UpdateRouting(config.RoutingRules{
		DefaultRoute: "direct",
		ProxyDomains: []string{"github.com"},
		DirectCIDRs:  []string{"192.168.0.0/16"},
	}); err != nil {
		t.Fatalf("UpdateRouting failed: %v", err)
	}

	if _, err := svc.RenderServerConfig(); err != nil {
		t.Fatalf("RenderServerConfig failed: %v", err)
	}
	if _, err := svc.RenderClientConfig(u.Name, dataplane.ClientOptions{EnableTUN: true}); err != nil {
		t.Fatalf("RenderClientConfig failed: %v", err)
	}

	if err := svc.RevokeUser("default"); err != nil {
		t.Fatalf("RevokeUser failed: %v", err)
	}
	if len(svc.Logs()) == 0 {
		t.Fatal("expected runtime logs to be recorded")
	}
}
