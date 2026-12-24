package singbox

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/LYY1998CO/selfhosted-vpn/internal/config"
	"github.com/LYY1998CO/selfhosted-vpn/internal/control"
	"github.com/LYY1998CO/selfhosted-vpn/internal/dataplane"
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
	Flow string `json:"flow,omitempty"`
}

type handshakeConfig struct {
	Server     string `json:"server"`
	ServerPort int    `json:"server_port"`
}

type realityServerConfig struct {
	Enabled    bool            `json:"enabled"`
	Handshake  handshakeConfig `json:"handshake"`
	PrivateKey string          `json:"private_key"`
	ShortID    []string        `json:"short_id"`
}

type realityClientConfig struct {
	Enabled   bool   `json:"enabled"`
	PublicKey string `json:"public_key"`
	ShortID   string `json:"short_id"`
}

type utlsConfig struct {
	Enabled     bool   `json:"enabled"`
	Fingerprint string `json:"fingerprint"`
}

type tlsServerConfig struct {
	Enabled    bool                 `json:"enabled"`
	ServerName string               `json:"server_name"`
	Reality    *realityServerConfig `json:"reality,omitempty"`
}

type tlsClientConfig struct {
	Enabled    bool                 `json:"enabled"`
	ServerName string               `json:"server_name"`
	UTLS       *utlsConfig          `json:"utls,omitempty"`
	Reality    *realityClientConfig `json:"reality,omitempty"`
}

type inbound struct {
	Type          string           `json:"type"`
	Tag           string           `json:"tag"`
	Listen        string           `json:"listen,omitempty"`
	ListenPort    int              `json:"listen_port,omitempty"`
	Users         []vlessUser      `json:"users,omitempty"`
	TLS           *tlsServerConfig `json:"tls,omitempty"`
	InterfaceName string           `json:"interface_name,omitempty"`
	Address       []string         `json:"address,omitempty"`
	AutoRoute     bool             `json:"auto_route,omitempty"`
	StrictRoute   bool             `json:"strict_route,omitempty"`
	Stack         string           `json:"stack,omitempty"`
}

type outbound struct {
	Type       string           `json:"type"`
	Tag        string           `json:"tag"`
	Server     string           `json:"server,omitempty"`
	ServerPort int              `json:"server_port,omitempty"`
	UUID       string           `json:"uuid,omitempty"`
	Flow       string           `json:"flow,omitempty"`
	TLS        *tlsClientConfig `json:"tls,omitempty"`
}

type routeRule struct {
	DomainSuffix []string `json:"domain_suffix,omitempty"`
	IPCIDR       []string `json:"ip_cidr,omitempty"`
	Protocol     string   `json:"protocol,omitempty"`
	Action       string   `json:"action,omitempty"`
	Outbound     string   `json:"outbound,omitempty"`
}

type routeConfig struct {
	Rules                 []routeRule `json:"rules,omitempty"`
	Final                 string      `json:"final"`
	AutoDetectInterface   bool        `json:"auto_detect_interface,omitempty"`
	DefaultDomainResolver string      `json:"default_domain_resolver,omitempty"`
}

type dnsServer struct {
	Type       string `json:"type"`
	Tag        string `json:"tag"`
	Server     string `json:"server,omitempty"`
	ServerPort int    `json:"server_port,omitempty"`
	Detour     string `json:"detour,omitempty"`
}

type dnsConfig struct {
	Servers []dnsServer `json:"servers"`
	Final   string      `json:"final"`
}

type boxConfig struct {
	Log       logConfig   `json:"log"`
	DNS       *dnsConfig  `json:"dns,omitempty"`
	Inbounds  []inbound   `json:"inbounds"`
	Outbounds []outbound  `json:"outbounds"`
	Route     routeConfig `json:"route"`
}

// RenderServer builds a sing-box server configuration with VLESS + Reality.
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

	flow := ""
	var tlsCfg *tlsServerConfig
	if cfg.Reality.Enabled {
		flow = "xtls-rprx-vision"
		tlsCfg = &tlsServerConfig{
			Enabled:    true,
			ServerName: cfg.Reality.ServerName,
			Reality: &realityServerConfig{
				Enabled: true,
				Handshake: handshakeConfig{
					Server:     cfg.Reality.HandshakeServer,
					ServerPort: cfg.Reality.HandshakePort,
				},
				PrivateKey: cfg.Reality.PrivateKey,
				ShortID:    []string{cfg.Reality.ShortID},
			},
		}
	}

	users := make([]vlessUser, 0, len(cfg.Users))
	for _, u := range cfg.Users {
		users = append(users, vlessUser{
			Name: u.Name,
			UUID: u.UUID,
			Flow: flow,
		})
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
				TLS:        tlsCfg,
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

// RenderClient builds a sing-box client configuration for a single user.
func (a *Adapter) RenderClient(cfg *config.DeploymentConfig, userName string, opts dataplane.ClientOptions) ([]byte, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	target, err := control.FindUser(cfg, userName)
	if err != nil {
		return nil, err
	}

	level := cfg.LogLevel
	if level == "" {
		level = "info"
	}
	listenHost := opts.ListenHost
	if listenHost == "" {
		listenHost = "127.0.0.1"
	}
	listenPort := opts.ListenPort
	if listenPort <= 0 {
		listenPort = 10808
	}
	finalOutbound := cfg.Routing.DefaultRoute
	if finalOutbound == "" {
		finalOutbound = "proxy"
	}

	inbounds := []inbound{
		{
			Type:       "mixed",
			Tag:        "mixed-in",
			Listen:     listenHost,
			ListenPort: listenPort,
		},
	}
	var dns *dnsConfig
	var rules []routeRule
	if opts.EnableTUN {
		inbounds = append(inbounds, inbound{
			Type:          "tun",
			Tag:           "tun-in",
			InterfaceName: "tun0",
			Address:       []string{"172.19.0.1/30"},
			AutoRoute:     true,
			StrictRoute:   true,
			Stack:         "system",
		})
		dns = &dnsConfig{
			Servers: []dnsServer{
				{Type: "https", Tag: "remote", Server: "1.1.1.1", Detour: "proxy"},
				{Type: "local", Tag: "local"},
			},
			Final: "remote",
		}
		rules = append(rules,
			routeRule{Action: "sniff"},
			routeRule{Protocol: "dns", Action: "hijack-dns"},
		)
	}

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

	flow := ""
	var tlsCfg *tlsClientConfig
	if cfg.Reality.Enabled {
		fp := cfg.Reality.Fingerprint
		if fp == "" {
			fp = "chrome"
		}
		flow = "xtls-rprx-vision"
		tlsCfg = &tlsClientConfig{
			Enabled:    true,
			ServerName: cfg.Reality.ServerName,
			UTLS: &utlsConfig{
				Enabled:     true,
				Fingerprint: fp,
			},
			Reality: &realityClientConfig{
				Enabled:   true,
				PublicKey: cfg.Reality.PublicKey,
				ShortID:   cfg.Reality.ShortID,
			},
		}
	}

	defaultResolver := ""
	if opts.EnableTUN {
		defaultResolver = "local"
	}

	bc := boxConfig{
		Log:      logConfig{Level: level, Timestamp: true},
		DNS:      dns,
		Inbounds: inbounds,
		Outbounds: []outbound{
			{
				Type:       "vless",
				Tag:        "proxy",
				Server:     cfg.ServerAddr,
				ServerPort: cfg.ServerPort,
				UUID:       target.UUID,
				Flow:       flow,
				TLS:        tlsCfg,
			},
			{Type: "direct", Tag: "direct"},
		},
		Route: routeConfig{
			Rules:                 rules,
			Final:                 finalOutbound,
			AutoDetectInterface:   opts.EnableTUN,
			DefaultDomainResolver: defaultResolver,
		},
	}
	return json.MarshalIndent(bc, "", "  ")
}

// ExportURI formats a standard vless:// share URI compatible with sing-box / v2rayN / Shadowrocket / NekoBox.
func (a *Adapter) ExportURI(cfg *config.DeploymentConfig, userName string) (string, error) {
	if err := cfg.Validate(); err != nil {
		return "", err
	}
	target, err := control.FindUser(cfg, userName)
	if err != nil {
		return "", err
	}

	q := url.Values{}
	q.Set("type", "tcp")
	q.Set("encryption", "none")
	if cfg.Reality.Enabled {
		fp := cfg.Reality.Fingerprint
		if fp == "" {
			fp = "chrome"
		}
		q.Set("security", "reality")
		q.Set("flow", "xtls-rprx-vision")
		q.Set("sni", cfg.Reality.ServerName)
		q.Set("fp", fp)
		q.Set("pbk", cfg.Reality.PublicKey)
		q.Set("sid", cfg.Reality.ShortID)
	}

	u := &url.URL{
		Scheme:   "vless",
		User:     url.User(target.UUID),
		Host:     fmt.Sprintf("%s:%d", cfg.ServerAddr, cfg.ServerPort),
		RawQuery: q.Encode(),
		Fragment: fmt.Sprintf("selfhosted-vpn-%s", target.Name),
	}
	return u.String(), nil
}
