package control

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/LYY1998CO/selfhosted-vpn/internal/config"
)

// NewUUIDv4 generates a random RFC 4122 version 4 UUID using crypto/rand.
func NewUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("read random bytes: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// GenerateRealityKeypair generates an X25519 keypair encoded with unpadded base64url,
// matching the format expected by sing-box Reality.
func GenerateRealityKeypair() (privateKey, publicKey string, err error) {
	priv, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return "", "", fmt.Errorf("generate x25519 keypair: %w", err)
	}
	privateKey = base64.RawURLEncoding.EncodeToString(priv.Bytes())
	publicKey = base64.RawURLEncoding.EncodeToString(priv.PublicKey().Bytes())
	return privateKey, publicKey, nil
}

// GenerateShortID generates a random 8-byte hex short ID for Reality.
func GenerateShortID() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("read random bytes for short_id: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

// DefaultConfig returns a production-ready starter configuration for a single exit VPS
// using VLESS + Reality so no paid domain name or TLS certificate is required.
func DefaultConfig(serverAddr string, serverPort int, sni string) (*config.DeploymentConfig, error) {
	if strings.TrimSpace(serverAddr) == "" {
		serverAddr = "your-vps.example.com"
	}
	if serverPort <= 0 {
		serverPort = 443
	}
	if strings.TrimSpace(sni) == "" {
		sni = "www.cloudflare.com"
	}

	id, err := NewUUIDv4()
	if err != nil {
		return nil, err
	}
	priv, pub, err := GenerateRealityKeypair()
	if err != nil {
		return nil, err
	}
	shortID, err := GenerateShortID()
	if err != nil {
		return nil, err
	}

	return &config.DeploymentConfig{
		ListenHost: "0.0.0.0",
		ListenPort: serverPort,
		ServerAddr: serverAddr,
		ServerPort: serverPort,
		LogLevel:   "info",
		Reality: config.RealityConfig{
			Enabled:         true,
			ServerName:      sni,
			HandshakeServer: sni,
			HandshakePort:   443,
			PrivateKey:      priv,
			PublicKey:       pub,
			ShortID:         shortID,
			Fingerprint:     "chrome",
		},
		Users: []config.User{
			{
				Name: "default",
				UUID: id,
			},
		},
		Routing: config.RoutingRules{
			DefaultRoute: "proxy",
			DirectCIDRs: []string{
				"10.0.0.0/8",
				"172.16.0.0/12",
				"192.168.0.0/16",
			},
		},
	}, nil
}

// AddUser appends a new user with a fresh UUIDv4 to cfg.
func AddUser(cfg *config.DeploymentConfig, name string) (config.User, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return config.User{}, errors.New("user name cannot be empty")
	}
	for _, u := range cfg.Users {
		if u.Name == name {
			return config.User{}, fmt.Errorf("user %q already exists", name)
		}
	}
	id, err := NewUUIDv4()
	if err != nil {
		return config.User{}, err
	}
	user := config.User{Name: name, UUID: id}
	cfg.Users = append(cfg.Users, user)
	return user, nil
}

// RevokeUser removes a user by name from cfg, refusing to remove the last remaining user.
func RevokeUser(cfg *config.DeploymentConfig, name string) error {
	idx := -1
	for i, u := range cfg.Users {
		if u.Name == name {
			idx = i
			break
		}
	}
	if idx == -1 {
		return fmt.Errorf("user %q not found", name)
	}
	if len(cfg.Users) <= 1 {
		return errors.New("cannot revoke the last remaining user")
	}
	cfg.Users = append(cfg.Users[:idx], cfg.Users[idx+1:]...)
	return nil
}

// FindUser locates a user by name.
func FindUser(cfg *config.DeploymentConfig, name string) (*config.User, error) {
	for i := range cfg.Users {
		if cfg.Users[i].Name == name {
			return &cfg.Users[i], nil
		}
	}
	return nil, fmt.Errorf("user %q not found", name)
}

// SaveConfig writes the config file with restricted permissions (0600) because it holds secrets.
func SaveConfig(path string, cfg *config.DeploymentConfig) error {
	if err := cfg.Validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o600)
}

// LoadConfig reads and validates a deployment config JSON file.
func LoadConfig(path string) (*config.DeploymentConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg config.DeploymentConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}
