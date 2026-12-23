package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/LYY1998CO/selfhosted-vpn/internal/control"
	"github.com/LYY1998CO/selfhosted-vpn/internal/dataplane"
	"github.com/LYY1998CO/selfhosted-vpn/internal/dataplane/singbox"
)

var version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "version":
		fmt.Printf("vpnctl %s (dataplane: sing-box)\n", version)
	case "init":
		cmdInit(os.Args[2:])
	case "user":
		cmdUser(os.Args[2:])
	case "route":
		cmdRoute(os.Args[2:])
	case "render-server":
		cmdRenderServer(os.Args[2:])
	case "render-client":
		cmdRenderClient(os.Args[2:])
	case "export-uri":
		cmdExportURI(os.Args[2:])
	case "validate":
		cmdValidate(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
}

func cmdInit(args []string) {
	fs := flag.NewFlagSet("init", flag.ExitOnError)
	out := fs.String("out", "config.local.json", "output deployment config path")
	server := fs.String("server", "your-vps.example.com", "public host or IP of exit VPS")
	port := fs.Int("port", 443, "listen and server port")
	sni := fs.String("sni", "www.cloudflare.com", "Reality TLS server_name / handshake target")
	_ = fs.Parse(args)

	cfg, err := control.DefaultConfig(*server, *port, *sni)
	if err != nil {
		fatalf("init config: %v", err)
	}
	if err := control.SaveConfig(*out, cfg); err != nil {
		fatalf("save config: %v", err)
	}
	fmt.Printf("wrote %s (user=%q, server=%s:%d, reality_sni=%s)\n",
		*out, cfg.Users[0].Name, cfg.ServerAddr, cfg.ServerPort, cfg.Reality.ServerName)
}

func cmdUser(args []string) {
	if len(args) < 1 {
		fatalf("usage: vpnctl user <add|list|revoke> [flags]")
	}
	switch args[0] {
	case "add":
		fs := flag.NewFlagSet("user add", flag.ExitOnError)
		cfgPath := fs.String("config", "config.local.json", "deployment config path")
		name := fs.String("name", "", "new user name")
		_ = fs.Parse(args[1:])

		cfg, err := control.LoadConfig(*cfgPath)
		if err != nil {
			fatalf("load config: %v", err)
		}
		user, err := control.AddUser(cfg, *name)
		if err != nil {
			fatalf("add user: %v", err)
		}
		if err := control.SaveConfig(*cfgPath, cfg); err != nil {
			fatalf("save config: %v", err)
		}
		fmt.Printf("added user %q (uuid=%s)\n", user.Name, user.UUID)
	case "list":
		fs := flag.NewFlagSet("user list", flag.ExitOnError)
		cfgPath := fs.String("config", "config.local.json", "deployment config path")
		_ = fs.Parse(args[1:])

		cfg, err := control.LoadConfig(*cfgPath)
		if err != nil {
			fatalf("load config: %v", err)
		}
		for _, u := range cfg.Users {
			fmt.Printf("%s\t%s\n", u.Name, u.UUID)
		}
	case "revoke":
		fs := flag.NewFlagSet("user revoke", flag.ExitOnError)
		cfgPath := fs.String("config", "config.local.json", "deployment config path")
		name := fs.String("name", "", "user name to revoke")
		_ = fs.Parse(args[1:])

		cfg, err := control.LoadConfig(*cfgPath)
		if err != nil {
			fatalf("load config: %v", err)
		}
		if err := control.RevokeUser(cfg, *name); err != nil {
			fatalf("revoke user: %v", err)
		}
		if err := control.SaveConfig(*cfgPath, cfg); err != nil {
			fatalf("save config: %v", err)
		}
		fmt.Printf("revoked user %q\n", *name)
	default:
		fatalf("unknown user subcommand %q (expected add, list, or revoke)", args[0])
	}
}

func cmdRoute(args []string) {
	if len(args) < 1 || args[0] != "set" {
		fatalf("usage: vpnctl route set [flags]")
	}
	fs := flag.NewFlagSet("route set", flag.ExitOnError)
	cfgPath := fs.String("config", "config.local.json", "deployment config path")
	defaultRoute := fs.String("default", "", "default outbound: proxy or direct")
	proxyDomains := fs.String("proxy-domains", "", "comma-separated domain suffixes to proxy")
	proxyCIDRs := fs.String("proxy-cidrs", "", "comma-separated CIDRs to proxy")
	directCIDRs := fs.String("direct-cidrs", "", "comma-separated CIDRs to bypass directly")
	_ = fs.Parse(args[1:])

	cfg, err := control.LoadConfig(*cfgPath)
	if err != nil {
		fatalf("load config: %v", err)
	}
	if *defaultRoute != "" {
		cfg.Routing.DefaultRoute = *defaultRoute
	}
	if *proxyDomains != "" {
		cfg.Routing.ProxyDomains = splitCSV(*proxyDomains)
	}
	if *proxyCIDRs != "" {
		cfg.Routing.ProxyCIDRs = splitCSV(*proxyCIDRs)
	}
	if *directCIDRs != "" {
		cfg.Routing.DirectCIDRs = splitCSV(*directCIDRs)
	}
	if err := control.SaveConfig(*cfgPath, cfg); err != nil {
		fatalf("save config: %v", err)
	}
	fmt.Printf("updated routing rules in %s (default=%s)\n", *cfgPath, cfg.Routing.DefaultRoute)
}

func cmdRenderServer(args []string) {
	fs := flag.NewFlagSet("render-server", flag.ExitOnError)
	cfgPath := fs.String("config", "config.local.json", "deployment config path")
	out := fs.String("out", "", "optional output file path (defaults to stdout)")
	_ = fs.Parse(args)

	cfg, err := control.LoadConfig(*cfgPath)
	if err != nil {
		fatalf("load config: %v", err)
	}
	data, err := singbox.New().RenderServer(cfg)
	if err != nil {
		fatalf("render server config: %v", err)
	}
	writeOutput(*out, data)
}

func cmdRenderClient(args []string) {
	fs := flag.NewFlagSet("render-client", flag.ExitOnError)
	cfgPath := fs.String("config", "config.local.json", "deployment config path")
	user := fs.String("user", "default", "user name to render client config for")
	port := fs.Int("listen-port", 10808, "local mixed SOCKS5/HTTP proxy port")
	enableTUN := fs.Bool("tun", false, "enable TUN inbound with remote DNS")
	out := fs.String("out", "", "optional output file path (defaults to stdout)")
	_ = fs.Parse(args)

	cfg, err := control.LoadConfig(*cfgPath)
	if err != nil {
		fatalf("load config: %v", err)
	}
	data, err := singbox.New().RenderClient(cfg, *user, dataplane.ClientOptions{
		ListenPort: *port,
		EnableTUN:  *enableTUN,
	})
	if err != nil {
		fatalf("render client config: %v", err)
	}
	writeOutput(*out, data)
}

func cmdExportURI(args []string) {
	fs := flag.NewFlagSet("export-uri", flag.ExitOnError)
	cfgPath := fs.String("config", "config.local.json", "deployment config path")
	user := fs.String("user", "default", "user name to export share URI for")
	_ = fs.Parse(args)

	cfg, err := control.LoadConfig(*cfgPath)
	if err != nil {
		fatalf("load config: %v", err)
	}
	uri, err := singbox.New().ExportURI(cfg, *user)
	if err != nil {
		fatalf("export uri: %v", err)
	}
	fmt.Println(uri)
}

func cmdValidate(args []string) {
	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	cfgPath := fs.String("config", "config.local.json", "deployment config path")
	_ = fs.Parse(args)

	cfg, err := control.LoadConfig(*cfgPath)
	if err != nil {
		fatalf("invalid config: %v", err)
	}
	fmt.Printf("config ok: %d user(s), server=%s:%d, reality=%v\n",
		len(cfg.Users), cfg.ServerAddr, cfg.ServerPort, cfg.Reality.Enabled)

	// If sing-box is installed locally, run its native config check against rendered output.
	if sbPath, err := exec.LookPath("sing-box"); err == nil {
		data, err := singbox.New().RenderServer(cfg)
		if err != nil {
			fatalf("render server for check: %v", err)
		}
		tmp, err := os.CreateTemp("", "vpnctl-check-*.json")
		if err != nil {
			fatalf("create temp file: %v", err)
		}
		defer os.Remove(tmp.Name())
		if _, err := tmp.Write(data); err != nil {
			fatalf("write temp file: %v", err)
		}
		_ = tmp.Close()

		cmd := exec.Command(sbPath, "check", "-c", tmp.Name())
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			fatalf("sing-box check failed: %v", err)
		}
		fmt.Println("sing-box check ok")
	}
}

func writeOutput(path string, data []byte) {
	data = append(data, '\n')
	if path == "" {
		fmt.Print(string(data))
		return
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		fatalf("write %s: %v", path, err)
	}
	fmt.Printf("wrote %s\n", path)
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func usage() {
	fmt.Fprintln(os.Stderr, `Usage: vpnctl <command> [flags]

Commands:
  version        Print CLI version and default data plane
  init           Generate a starter config with VLESS + Reality keys
  user           Manage users (add, list, revoke)
  route set      Update split-tunnel routing rules
  render-server  Render sing-box server JSON config
  render-client  Render sing-box client JSON config (supports -tun)
  export-uri     Export a vless:// share URI for standard client apps
  validate       Validate deployment config (and run sing-box check if installed)`)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
