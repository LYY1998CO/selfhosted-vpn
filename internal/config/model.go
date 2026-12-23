package config

import (
	"errors"
	"fmt"
	"strings"
)

// User represents a single client identity managed by the control plane.
type User struct {
	Name string `json:"name"`
	UUID string `json:"uuid"`
}

// RealityConfig configures TLS 1.3 + Reality transport so no paid domain/certificate is required.
type RealityConfig struct {
	Enabled         bool   `json:"enabled"`
	ServerName      string `json:"server_name"`
	HandshakeServer string `json:"handshake_server"`
	HandshakePort   int    `json:"handshake_port"`
	PrivateKey      string `json:"private_key"`
	PublicKey       string `json:"public_key"`
	ShortID         string `json:"short_id"`
	Fingerprint     string `json:"fingerprint"` // e.g., "chrome"
}

// RoutingRules defines split-tunnel behavior for clients.
type RoutingRules struct {
	ProxyDomains []string `json:"proxy_domains,omitempty"`
	ProxyCIDRs   []string `json:"proxy_cidrs,omitempty"`
	DirectCIDRs  []string `json:"direct_cidrs,omitempty"`
	DefaultRoute string   `json:"default_route"` // "proxy" or "direct"
}

// DeploymentConfig holds the declarative state used to render server and client configs.
type DeploymentConfig struct {
	ListenHost string        `json:"listen_host"`
	ListenPort int           `json:"listen_port"`
	ServerAddr string        `json:"server_addr"`
	ServerPort int           `json:"server_port"`
	Reality    RealityConfig `json:"reality"`
	Users      []User        `json:"users"`
	Routing    RoutingRules  `json:"routing"`
	LogLevel   string        `json:"log_level"`
}

// Validate checks that required fields are present and within safe bounds.
func (c *DeploymentConfig) Validate() error {
	if c == nil {
		return errors.New("config is nil")
	}
	if c.ListenPort <= 0 || c.ListenPort > 65535 {
		return fmt.Errorf("invalid listen_port: %d", c.ListenPort)
	}
	if strings.TrimSpace(c.ServerAddr) == "" {
		return errors.New("server_addr is required")
	}
	if c.ServerPort <= 0 || c.ServerPort > 65535 {
		return fmt.Errorf("invalid server_port: %d", c.ServerPort)
	}
	if c.Reality.Enabled {
		if strings.TrimSpace(c.Reality.ServerName) == "" {
			return errors.New("reality.server_name is required when reality is enabled")
		}
		if strings.TrimSpace(c.Reality.HandshakeServer) == "" {
			return errors.New("reality.handshake_server is required when reality is enabled")
		}
		if c.Reality.HandshakePort <= 0 || c.Reality.HandshakePort > 65535 {
			return fmt.Errorf("invalid reality.handshake_port: %d", c.Reality.HandshakePort)
		}
		if strings.TrimSpace(c.Reality.PrivateKey) == "" || strings.TrimSpace(c.Reality.PublicKey) == "" {
			return errors.New("reality private_key and public_key are required when reality is enabled")
		}
		if strings.TrimSpace(c.Reality.ShortID) == "" {
			return errors.New("reality.short_id is required when reality is enabled")
		}
	}
	if len(c.Users) == 0 {
		return errors.New("at least one user is required")
	}
	seen := make(map[string]bool, len(c.Users))
	for i, u := range c.Users {
		if strings.TrimSpace(u.Name) == "" || strings.TrimSpace(u.UUID) == "" {
			return fmt.Errorf("user[%d] must have non-empty name and uuid", i)
		}
		if seen[u.Name] {
			return fmt.Errorf("duplicate user name: %q", u.Name)
		}
		seen[u.Name] = true
	}
	switch c.Routing.DefaultRoute {
	case "", "proxy", "direct":
	default:
		return fmt.Errorf("invalid default_route: %q (must be \"proxy\" or \"direct\")", c.Routing.DefaultRoute)
	}
	return nil
}
