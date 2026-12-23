package control

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateRealityKeypairAndShortID(t *testing.T) {
	priv, pub, err := GenerateRealityKeypair()
	if err != nil {
		t.Fatalf("GenerateRealityKeypair failed: %v", err)
	}
	if len(priv) != 43 || len(pub) != 43 {
		t.Fatalf("expected 43-char unpadded base64url X25519 keys, got priv=%d pub=%d", len(priv), len(pub))
	}
	if priv == pub {
		t.Fatal("private and public keys must differ")
	}

	sid, err := GenerateShortID()
	if err != nil {
		t.Fatalf("GenerateShortID failed: %v", err)
	}
	if len(sid) != 16 {
		t.Fatalf("expected 16-char hex short_id, got %q", sid)
	}
}

func TestUserLifecycle(t *testing.T) {
	cfg, err := DefaultConfig("exit.example.com", 443, "www.cloudflare.com")
	if err != nil {
		t.Fatalf("DefaultConfig failed: %v", err)
	}

	u, err := AddUser(cfg, "phone")
	if err != nil {
		t.Fatalf("AddUser failed: %v", err)
	}
	if u.Name != "phone" || u.UUID == "" {
		t.Fatalf("unexpected user: %+v", u)
	}
	if _, err := AddUser(cfg, "phone"); err == nil {
		t.Fatal("expected duplicate user error")
	}
	if err := RevokeUser(cfg, "default"); err != nil {
		t.Fatalf("RevokeUser failed: %v", err)
	}
	if err := RevokeUser(cfg, "phone"); err == nil {
		t.Fatal("expected error revoking last remaining user")
	}
}

func TestSaveAndLoadConfigPermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.local.json")

	cfg, err := DefaultConfig("exit.example.com", 443, "www.cloudflare.com")
	if err != nil {
		t.Fatalf("DefaultConfig failed: %v", err)
	}
	if err := SaveConfig(path, cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("expected 0600 permissions, got %o", info.Mode().Perm())
	}

	loaded, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}
	if loaded.Reality.PublicKey != cfg.Reality.PublicKey {
		t.Fatal("loaded public key mismatch")
	}
}
