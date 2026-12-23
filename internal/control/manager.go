package control

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"os"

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

// DefaultConfig returns a starter configuration tailored for a single exit VPS.
func DefaultConfig(serverAddr string) (*config.DeploymentConfig, error) {
	if serverAddr == "" {
		serverAddr = "your-vps.example.com"
	}
	id, err := NewUUIDv4()
	if err != nil {
		return nil, err
	}
	return &config.DeploymentConfig{
		ListenHost: "0.0.0.0",
		ListenPort: 443,
		ServerAddr: serverAddr,
		ServerPort: 443,
		LogLevel:   "info",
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

// SaveConfig writes the config file with restricted permissions (0600) because it holds user UUIDs.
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
