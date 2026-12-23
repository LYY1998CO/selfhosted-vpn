package dataplane

import "github.com/LYY1998CO/selfhosted-vpn/internal/config"

// Adapter renders runtime configuration for a specific data plane backend
// (default: sing-box; extensible later to Xray or WireGuard).
type Adapter interface {
	Name() string
	RenderServer(cfg *config.DeploymentConfig) ([]byte, error)
	RenderClient(cfg *config.DeploymentConfig, userName string) ([]byte, error)
}
