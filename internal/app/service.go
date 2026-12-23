package app

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/LYY1998CO/selfhosted-vpn/internal/config"
	"github.com/LYY1998CO/selfhosted-vpn/internal/control"
	"github.com/LYY1998CO/selfhosted-vpn/internal/dataplane"
	"github.com/LYY1998CO/selfhosted-vpn/internal/dataplane/singbox"
)

const maxLogEntries = 200

// LogEntry represents a timestamped runtime message shown in the desktop UI.
type LogEntry struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

// Status reports the live state of the desktop client and managed sing-box core.
type Status struct {
	Connected       bool   `json:"connected"`
	ActiveUser      string `json:"active_user"`
	Mode            string `json:"mode"` // "mixed" or "tun"
	ListenPort      int    `json:"listen_port"`
	StartedAt       string `json:"started_at,omitempty"`
	UptimeSeconds   int64  `json:"uptime_seconds"`
	SingBoxFound    bool   `json:"singbox_found"`
	SingBoxPath     string `json:"singbox_path,omitempty"`
	ServerAddr      string `json:"server_addr"`
	ServerPort      int    `json:"server_port"`
	RealitySNI      string `json:"reality_sni"`
	UserCount       int    `json:"user_count"`
	ConfigPath      string `json:"config_path"`
	LastError       string `json:"last_error,omitempty"`
}

// ConnectRequest configures how the client starts the local sing-box tunnel.
type ConnectRequest struct {
	User       string `json:"user"`
	ListenPort int    `json:"listen_port"`
	EnableTUN  bool   `json:"enable_tun"`
}

// Service coordinates persistent config state, user/routing operations, and the sing-box child process.
type Service struct {
	mu          sync.Mutex
	configPath  string
	cfg         *config.DeploymentConfig
	adapter     dataplane.Adapter
	cmd         *exec.Cmd
	tempCfgPath string
	connected   bool
	activeUser  string
	mode        string
	listenPort  int
	startedAt   time.Time
	lastError   string
	logs        []LogEntry
}

// NewService loads an existing config at configPath or initializes a new starter config with Reality keys.
func NewService(configPath string) (*Service, error) {
	if configPath == "" {
		configPath = "config.local.json"
	}
	var cfg *config.DeploymentConfig
	var err error
	if _, statErr := os.Stat(configPath); errors.Is(statErr, os.ErrNotExist) {
		cfg, err = control.DefaultConfig("your-vps.example.com", 443, "www.cloudflare.com")
		if err != nil {
			return nil, fmt.Errorf("init default config: %w", err)
		}
		if dir := filepath.Dir(configPath); dir != "." && dir != "" {
			if mkErr := os.MkdirAll(dir, 0o700); mkErr != nil {
				return nil, fmt.Errorf("create config dir: %w", mkErr)
			}
		}
		if err := control.SaveConfig(configPath, cfg); err != nil {
			return nil, fmt.Errorf("save default config: %w", err)
		}
	} else {
		cfg, err = control.LoadConfig(configPath)
		if err != nil {
			return nil, err
		}
	}

	s := &Service{
		configPath: configPath,
		cfg:        cfg,
		adapter:    singbox.New(),
		activeUser: cfg.Users[0].Name,
		mode:       "mixed",
		listenPort: 10808,
	}
	s.appendLogLocked("info", fmt.Sprintf("loaded config %s (%d user(s))", configPath, len(cfg.Users)))
	if p := findSingBoxBinary(); p != "" {
		s.appendLogLocked("info", fmt.Sprintf("detected sing-box core at %s", p))
	} else {
		s.appendLogLocked("warn", "sing-box binary not found; place sing-box(.exe) next to vpn-desktop or in PATH to enable live tunneling")
	}
	return s, nil
}

// Close ensures any running sing-box child process is stopped cleanly.
func (s *Service) Close() {
	_ = s.Disconnect()
}

// Status returns a snapshot of the current connection and configuration state.
func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	sbPath := findSingBoxBinary()
	st := Status{
		Connected:    s.connected,
		ActiveUser:   s.activeUser,
		Mode:         s.mode,
		ListenPort:   s.listenPort,
		SingBoxFound: sbPath != "",
		SingBoxPath:  sbPath,
		ServerAddr:   s.cfg.ServerAddr,
		ServerPort:   s.cfg.ServerPort,
		RealitySNI:   s.cfg.Reality.ServerName,
		UserCount:    len(s.cfg.Users),
		ConfigPath:   s.configPath,
		LastError:    s.lastError,
	}
	if s.connected && !s.startedAt.IsZero() {
		st.StartedAt = s.startedAt.Format(time.RFC3339)
		st.UptimeSeconds = int64(time.Since(s.startedAt).Seconds())
	}
	return st
}

// GetConfig returns a shallow copy of the active deployment config.
func (s *Service) GetConfig() config.DeploymentConfig {
	s.mu.Lock()
	defer s.mu.Unlock()
	cp := *s.cfg
	cp.Users = append([]config.User(nil), s.cfg.Users...)
	cp.Routing.ProxyDomains = append([]string(nil), s.cfg.Routing.ProxyDomains...)
	cp.Routing.ProxyCIDRs = append([]string(nil), s.cfg.Routing.ProxyCIDRs...)
	cp.Routing.DirectCIDRs = append([]string(nil), s.cfg.Routing.DirectCIDRs...)
	return cp
}

// UpdateServerSettings updates VPS endpoint, port, Reality SNI, and log level.
func (s *Service) UpdateServerSettings(serverAddr string, serverPort int, sni, logLevel string, regenKeys bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if strings.TrimSpace(serverAddr) != "" {
		s.cfg.ServerAddr = strings.TrimSpace(serverAddr)
	}
	if serverPort > 0 && serverPort <= 65535 {
		s.cfg.ServerPort = serverPort
		s.cfg.ListenPort = serverPort
	}
	if strings.TrimSpace(sni) != "" {
		sni = strings.TrimSpace(sni)
		s.cfg.Reality.ServerName = sni
		s.cfg.Reality.HandshakeServer = sni
	}
	if strings.TrimSpace(logLevel) != "" {
		s.cfg.LogLevel = strings.TrimSpace(logLevel)
	}
	if regenKeys {
		priv, pub, err := control.GenerateRealityKeypair()
		if err != nil {
			return err
		}
		sid, err := control.GenerateShortID()
		if err != nil {
			return err
		}
		s.cfg.Reality.Enabled = true
		s.cfg.Reality.PrivateKey = priv
		s.cfg.Reality.PublicKey = pub
		s.cfg.Reality.ShortID = sid
		s.appendLogLocked("info", "regenerated Reality X25519 keypair and short_id")
	}

	if err := control.SaveConfig(s.configPath, s.cfg); err != nil {
		return err
	}
	s.appendLogLocked("info", fmt.Sprintf("updated server settings: %s:%d (sni=%s)", s.cfg.ServerAddr, s.cfg.ServerPort, s.cfg.Reality.ServerName))
	return nil
}

// UpdateRouting updates split-tunnel routing rules and persists them to disk.
func (s *Service) UpdateRouting(rules config.RoutingRules) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if rules.DefaultRoute == "" {
		rules.DefaultRoute = "proxy"
	}
	prev := s.cfg.Routing
	s.cfg.Routing = rules
	if err := control.SaveConfig(s.configPath, s.cfg); err != nil {
		s.cfg.Routing = prev
		return err
	}
	s.appendLogLocked("info", fmt.Sprintf("updated routing rules (default=%s, proxy_domains=%d, direct_cidrs=%d)",
		rules.DefaultRoute, len(rules.ProxyDomains), len(rules.DirectCIDRs)))
	return nil
}

// AddUser adds a new client user and persists the config.
func (s *Service) AddUser(name string) (config.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, err := control.AddUser(s.cfg, name)
	if err != nil {
		return config.User{}, err
	}
	if err := control.SaveConfig(s.configPath, s.cfg); err != nil {
		return config.User{}, err
	}
	s.appendLogLocked("info", fmt.Sprintf("added user %q", u.Name))
	return u, nil
}

// RevokeUser removes a user by name and persists the config.
func (s *Service) RevokeUser(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := control.RevokeUser(s.cfg, name); err != nil {
		return err
	}
	if s.activeUser == name {
		s.activeUser = s.cfg.Users[0].Name
	}
	if err := control.SaveConfig(s.configPath, s.cfg); err != nil {
		return err
	}
	s.appendLogLocked("info", fmt.Sprintf("revoked user %q", name))
	return nil
}

// ExportURI returns a standard vless:// share URI for the given user.
func (s *Service) ExportURI(userName string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.adapter.ExportURI(s.cfg, userName)
}

// RenderServerConfig returns the rendered sing-box server JSON config.
func (s *Service) RenderServerConfig() ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.adapter.RenderServer(s.cfg)
}

// RenderClientConfig returns the rendered sing-box client JSON config for the given user.
func (s *Service) RenderClientConfig(userName string, opts dataplane.ClientOptions) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.adapter.RenderClient(s.cfg, userName, opts)
}

// Connect starts the local sing-box client process using rendered config.
func (s *Service) Connect(req ConnectRequest) error {
	s.mu.Lock()
	if s.connected {
		s.mu.Unlock()
		return errors.New("already connected")
	}
	userName := strings.TrimSpace(req.User)
	if userName == "" {
		userName = s.activeUser
	}
	port := req.ListenPort
	if port <= 0 {
		port = s.listenPort
	}
	if port <= 0 {
		port = 10808
	}

	opts := dataplane.ClientOptions{
		ListenHost: "127.0.0.1",
		ListenPort: port,
		EnableTUN:  req.EnableTUN,
	}
	rendered, err := s.adapter.RenderClient(s.cfg, userName, opts)
	if err != nil {
		s.lastError = err.Error()
		s.mu.Unlock()
		return err
	}

	sbPath := findSingBoxBinary()
	if sbPath == "" {
		msg := "sing-box binary not found; place sing-box(.exe) next to vpn-desktop or install it in PATH"
		s.lastError = msg
		s.appendLogLocked("error", msg)
		s.mu.Unlock()
		return errors.New(msg)
	}

	tmp, err := os.CreateTemp("", "vpn-desktop-client-*.json")
	if err != nil {
		s.mu.Unlock()
		return err
	}
	if _, err := tmp.Write(rendered); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
		s.mu.Unlock()
		return err
	}
	_ = tmp.Close()

	cmd := exec.Command(sbPath, "run", "-c", tmp.Name())
	stdout, _ := cmd.StdoutPipe()
	stderr, _ := cmd.StderrPipe()
	if err := cmd.Start(); err != nil {
		_ = os.Remove(tmp.Name())
		s.lastError = err.Error()
		s.appendLogLocked("error", fmt.Sprintf("failed to start sing-box: %v", err))
		s.mu.Unlock()
		return err
	}

	mode := "mixed"
	if req.EnableTUN {
		mode = "tun"
	}
	s.cmd = cmd
	s.tempCfgPath = tmp.Name()
	s.connected = true
	s.activeUser = userName
	s.mode = mode
	s.listenPort = port
	s.startedAt = time.Now()
	s.lastError = ""
	s.appendLogLocked("info", fmt.Sprintf("connected via sing-box (user=%s, mode=%s, port=%d)", userName, mode, port))
	s.mu.Unlock()

	if stdout != nil {
		go s.streamLogs("sing-box", stdout)
	}
	if stderr != nil {
		go s.streamLogs("sing-box", stderr)
	}
	go s.watchProcess(cmd, tmp.Name())
	return nil
}

// Disconnect stops the running sing-box child process if present.
func (s *Service) Disconnect() error {
	s.mu.Lock()
	if !s.connected || s.cmd == nil {
		s.mu.Unlock()
		return nil
	}
	cmd := s.cmd
	tmpPath := s.tempCfgPath
	s.cmd = nil
	s.tempCfgPath = ""
	s.connected = false
	s.appendLogLocked("info", "disconnecting sing-box...")
	s.mu.Unlock()

	if cmd.Process != nil {
		_ = cmd.Process.Kill()
		_, _ = cmd.Process.Wait()
	}
	if tmpPath != "" {
		_ = os.Remove(tmpPath)
	}
	return nil
}

// Logs returns a copy of recent log entries.
func (s *Service) Logs() []LogEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]LogEntry, len(s.logs))
	copy(out, s.logs)
	return out
}

// ClearLogs empties the in-memory log buffer.
func (s *Service) ClearLogs() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.logs = nil
}

func (s *Service) watchProcess(cmd *exec.Cmd, tmpPath string) {
	err := cmd.Wait()
	_ = os.Remove(tmpPath)

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cmd == cmd {
		s.cmd = nil
		s.tempCfgPath = ""
		s.connected = false
		if err != nil {
			s.lastError = err.Error()
			s.appendLogLocked("warn", fmt.Sprintf("sing-box exited: %v", err))
		} else {
			s.appendLogLocked("info", "sing-box exited cleanly")
		}
	}
}

func (s *Service) streamLogs(level string, r io.Reader) {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			s.mu.Lock()
			s.appendLogLocked(level, line)
			s.mu.Unlock()
		}
	}
}

func (s *Service) appendLogLocked(level, msg string) {
	entry := LogEntry{
		Time:    time.Now().Format("15:04:05"),
		Level:   level,
		Message: msg,
	}
	s.logs = append(s.logs, entry)
	if len(s.logs) > maxLogEntries {
		s.logs = s.logs[len(s.logs)-maxLogEntries:]
	}
}

func findSingBoxBinary() string {
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		for _, name := range []string{"sing-box.exe", "sing-box"} {
			candidate := filepath.Join(dir, name)
			if info, statErr := os.Stat(candidate); statErr == nil && !info.IsDir() {
				return candidate
			}
		}
	}
	if p, err := exec.LookPath("sing-box"); err == nil {
		return p
	}
	return ""
}
