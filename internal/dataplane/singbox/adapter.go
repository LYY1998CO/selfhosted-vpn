package singbox

import (
	"encoding/json"
	"fmt"

	"github.com/LYY1998CO/selfhosted-vpn/internal/config"
)

// Adapter implements dataplane.Adapter for sing-box.
type Adapter struct{}

// New returns a new sing-box configuration adapter.
func New() *Adapter {
	return &Adapter{}
}

func (a *Adapter) Name() string {
	return "sing-box"
}

type logConfig struct {
	Level     string `json:"level"`
	Timestamp bool   `json:"timestamp"`
}

type vlessUser struct {
	Name string `json:"name,omitempty"`
	UUID string `json:"uuid"`
}

type inbound struct {
	Type       string      `json:"type"`
	Tag        string      `json:"tag"`
	Listen     string      `json:"listen,omitempty"`
	ListenPort int         `json:"listen_port,omitempty"`
	Users      []vlessUser `json:"users,omitempty"`
	// Client TUN / mixed options can be extended here as needed.
}

type outbound struct {
	Type       string `json:"type"`
	Tag        string `json:"tag"`
	Server     string `json:"server,omitempty"`
	ServerPort int    `json:"server_port,omitempty"`
	UUID       string `json:"uuid,omitempty"`
}

type routeRule struct {
	DomainSuffix []string `json:"domain_suffix,omitempty"`
	IPCIDR       []string `json:"ip_cidr,omitempty"`
	Outbound     string   `json:"outbound"`
}

type routeConfig struct {
	Rules []routeRule `json:"rules,omitempty"`
	Final string      `json:"final"`
}

type boxConfig struct {
	Log       logConfig  `json:"log"`
	Inbounds  []inbound  `json:"inbounds"`
	Outbounds []outbound `json:"outbounds"`
	Route     routeConfig `json:"route"`
}

// RenderServer builds a minimal sing-box server configuration.
// TLS/Reality parameters should be layered in via deployment secrets before production use.
func (a *Adapter) RenderServer(cfg *config.DeploymentConfig) ([]byte, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	listenHost := cfg.ListenHost
	if listenHost == "" {
		listenHost = "0.0.0.0"
	}
	level := cfg.LogLevel
	if level == "" {
		level = "info"
	}

	users := make([]vlessUser, 0, len(cfg.Users))
	for _, u := range cfg.Users {
		users = append(users, vlessUser{Name: u.Name, UUID: u.UUID})
	}

	bc := boxConfig{
		Log: logConfig{Level: level, Timestamp: true},
		Inbounds: []inbound{
			{
				Type:       "vless",
				Tag:        "vless-in",
				Listen:     listenHost,
				ListenPort: cfg.ListenPort,
				Users:      users,
			},
		},
		Outbounds: []outbound{
			{Type: "direct", Tag: "direct"},
			{Type: "block", Tag: "block"},
		},
		Route: routeConfig{
			Final: "direct",
		},
	}
	return json.MarshalIndent(bc, "", "  ")
}

// RenderClient builds a starter sing-box client configuration for a single user.
func (a *Adapter) RenderClient(cfg *config.DeploymentConfig, userName string) ([]byte, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	var target *config.User
	for i := range cfg.Users {
		if cfg.Users[i].Name == userName {
			target = &cfg.Users[i]
			break
		}
	}
	if target == nil {
		return nil, fmt.Errorf("user %q not found", userName)
	}

	level := cfg.LogLevel
	if level == "" {
		level = "info"
	}
	finalOutbound := cfg.Routing.DefaultRoute
	if finalOutbound == "" {
		finalOutbound = "proxy"
	}

	var rules []routeRule
	if len(cfg.Routing.DirectCIDRs) > 0 {
		rules = append(rules, routeRule{
			IPCIDR:   cfg.Routing.DirectCIDRs,
			Outbound: "direct",
		})
	}
	if len(cfg.Routing.ProxyDomains) > 0 {
		rules = append(rules, routeRule{
			DomainSuffix: cfg.Routing.ProxyDomains,
			Outbound:     "proxy",
		})
	}
	if len(cfg.Routing.ProxyCIDRs) > 0 {
		rules = append(rules, routeRule{
			IPCIDR:   cfg.Routing.ProxyCIDRs,
			Outbound: "proxy",
		})
	}

	bc := boxConfig{
		Log: logConfig{Level: level, Timestamp: true},
		Inbounds: []inbound{
			{
				Type:       "mixed",
				Tag:        "mixed-in",
				Listen:     "127.0.0.1",
				ListenPort: 10808,
			},
		},
		Outbounds: []outbound{
			{
				Type:       "vless",
				Tag:        "proxy",
				Server:     cfg.ServerAddr,
				ServerPort: cfg.ServerPort,
				UUID:       target.UUID,
			},
			{Type: "direct", Tag: "direct"},
		},
		Route: routeConfig{
			Rules: rules,
			Final: finalOutbound,
		},
	}
	return json.MarshalIndent(bc, "", "  ")
}
