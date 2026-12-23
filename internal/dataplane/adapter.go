package dataplane

import "github.com/LYY1998CO/selfhosted-vpn/internal/config"

// ClientOptions controls optional client inbound behavior when rendering configs.
type ClientOptions struct {
	ListenHost string
	ListenPort int
	EnableTUN  bool
}

// Adapter renders runtime configuration and share URIs for a specific data plane backend
// (default: sing-box; extensible later to Xray or WireGuard).
type Adapter interface {
	Name() string
	RenderServer(cfg *config.DeploymentConfig) ([]byte, error)
	RenderClient(cfg *config.DeploymentConfig, userName string, opts ClientOptions) ([]byte, error)
	ExportURI(cfg *config.DeploymentConfig, userName string) (string, error)
}
