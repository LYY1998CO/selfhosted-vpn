package server

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"strconv"
	"strings"

	"github.com/LYY1998CO/selfhosted-vpn/internal/app"
	"github.com/LYY1998CO/selfhosted-vpn/internal/config"
	"github.com/LYY1998CO/selfhosted-vpn/internal/dataplane"
)

//go:embed web/*
var webAssets embed.FS

// Server exposes the local REST API and embedded desktop UI for selfhosted-vpn.
type Server struct {
	svc *app.Service
	mux *http.ServeMux
}

// New constructs a Server wired to svc.
func New(svc *app.Service) *Server {
	s := &Server{
		svc: svc,
		mux: http.NewServeMux(),
	}
	s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/status", s.handleStatus)
	s.mux.HandleFunc("POST /api/connect", s.handleConnect)
	s.mux.HandleFunc("POST /api/disconnect", s.handleDisconnect)

	s.mux.HandleFunc("GET /api/config", s.handleGetConfig)
	s.mux.HandleFunc("POST /api/config", s.handleUpdateConfig)

	s.mux.HandleFunc("GET /api/routing", s.handleGetRouting)
	s.mux.HandleFunc("PUT /api/routing", s.handleUpdateRouting)

	s.mux.HandleFunc("GET /api/users", s.handleListUsers)
	s.mux.HandleFunc("POST /api/users", s.handleAddUser)
	s.mux.HandleFunc("DELETE /api/users/{name}", s.handleRevokeUser)
	s.mux.HandleFunc("GET /api/users/{name}/uri", s.handleExportURI)
	s.mux.HandleFunc("GET /api/users/{name}/client-config", s.handleClientConfig)

	s.mux.HandleFunc("GET /api/server-config", s.handleServerConfig)

	s.mux.HandleFunc("GET /api/logs", s.handleGetLogs)
	s.mux.HandleFunc("DELETE /api/logs", s.handleClearLogs)

	sub, err := fs.Sub(webAssets, "web")
	if err == nil {
		s.mux.Handle("/", http.FileServer(http.FS(sub)))
	}
}

func (s *Server) handleStatus(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.svc.Status())
}

func (s *Server) handleConnect(w http.ResponseWriter, r *http.Request) {
	var req app.ConnectRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if err := s.svc.Connect(req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.svc.Status())
}

func (s *Server) handleDisconnect(w http.ResponseWriter, _ *http.Request) {
	if err := s.svc.Disconnect(); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.svc.Status())
}

func (s *Server) handleGetConfig(w http.ResponseWriter, _ *http.Request) {
	cfg := s.svc.GetConfig()
	// Expose safe metadata + public key; never leak private key in routine status calls.
	resp := struct {
		ServerAddr string `json:"server_addr"`
		ServerPort int    `json:"server_port"`
		RealitySNI string `json:"reality_sni"`
		PublicKey  string `json:"public_key"`
		ShortID    string `json:"short_id"`
		LogLevel   string `json:"log_level"`
	}{
		ServerAddr: cfg.ServerAddr,
		ServerPort: cfg.ServerPort,
		RealitySNI: cfg.Reality.ServerName,
		PublicKey:  cfg.Reality.PublicKey,
		ShortID:    cfg.Reality.ShortID,
		LogLevel:   cfg.LogLevel,
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleUpdateConfig(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ServerAddr string `json:"server_addr"`
		ServerPort int    `json:"server_port"`
		RealitySNI string `json:"reality_sni"`
		LogLevel   string `json:"log_level"`
		RegenKeys  bool   `json:"regen_keys"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if err := s.svc.UpdateServerSettings(req.ServerAddr, req.ServerPort, req.RealitySNI, req.LogLevel, req.RegenKeys); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.handleGetConfig(w, r)
}

func (s *Server) handleGetRouting(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.svc.GetConfig().Routing)
}

func (s *Server) handleUpdateRouting(w http.ResponseWriter, r *http.Request) {
	var rules config.RoutingRules
	if err := json.NewDecoder(r.Body).Decode(&rules); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if err := s.svc.UpdateRouting(rules); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.svc.GetConfig().Routing)
}

func (s *Server) handleListUsers(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.svc.GetConfig().Users)
}

func (s *Server) handleAddUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	u, err := s.svc.AddUser(req.Name)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, u)
}

func (s *Server) handleRevokeUser(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("name"))
	if err := s.svc.RevokeUser(name); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"revoked": name})
}

func (s *Server) handleExportURI(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("name"))
	uri, err := s.svc.ExportURI(name)
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"user": name, "uri": uri})
}

func (s *Server) handleClientConfig(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.PathValue("name"))
	enableTUN := r.URL.Query().Get("tun") == "true"
	port := 10808
	if p := r.URL.Query().Get("port"); p != "" {
		if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 && parsed <= 65535 {
			port = parsed
		}
	}
	data, err := s.svc.RenderClientConfig(name, dataplane.ClientOptions{
		ListenHost: "127.0.0.1",
		ListenPort: port,
		EnableTUN:  enableTUN,
	})
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="sing-box-client-`+name+`.json"`)
	_, _ = w.Write(data)
}

func (s *Server) handleServerConfig(w http.ResponseWriter, _ *http.Request) {
	data, err := s.svc.RenderServerConfig()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="sing-box-server.json"`)
	_, _ = w.Write(data)
}

func (s *Server) handleGetLogs(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.svc.Logs())
}

func (s *Server) handleClearLogs(w http.ResponseWriter, _ *http.Request) {
	s.svc.ClearLogs()
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
