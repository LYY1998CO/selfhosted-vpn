package config

import (
	"errors"
	"fmt"
)

// User represents a single client identity managed by the control plane.
type User struct {
	Name string `json:"name"`
	UUID string `json:"uuid"`
}

// RoutingRules defines simple split-tunnel behavior for clients.
type RoutingRules struct {
	ProxyDomains []string `json:"proxy_domains,omitempty"`
	ProxyCIDRs   []string `json:"proxy_cidrs,omitempty"`
	DirectCIDRs  []string `json:"direct_cidrs,omitempty"`
	DefaultRoute string   `json:"default_route"` // "proxy" or "direct"
}

// DeploymentConfig holds the declarative state used to render server and client configs.
type DeploymentConfig struct {
	ListenHost string       `json:"listen_host"`
	ListenPort int          `json:"listen_port"`
	ServerAddr string       `json:"server_addr"`
	ServerPort int          `json:"server_port"`
	Users      []User       `json:"users"`
	Routing    RoutingRules `json:"routing"`
	LogLevel   string       `json:"log_level"`
}

// Validate checks that required fields are present and within safe bounds.
func (c *DeploymentConfig) Validate() error {
	if c == nil {
		return errors.New("config is nil")
	}
	if c.ListenPort <= 0 || c.ListenPort > 65535 {
		return fmt.Errorf("invalid listen_port: %d", c.ListenPort)
	}
	if c.ServerAddr == "" {
		return errors.New("server_addr is required")
	}
	if c.ServerPort <= 0 || c.ServerPort > 65535 {
		return fmt.Errorf("invalid server_port: %d", c.ServerPort)
	}
	if len(c.Users) == 0 {
		return errors.New("at least one user is required")
	}
	for i, u := range c.Users {
		if u.Name == "" || u.UUID == "" {
			return fmt.Errorf("user[%d] must have non-empty name and uuid", i)
		}
	}
	switch c.Routing.DefaultRoute {
	case "", "proxy", "direct":
	default:
		return fmt.Errorf("invalid default_route: %q (must be \"proxy\" or \"direct\")", c.Routing.DefaultRoute)
	}
	return nil
}
