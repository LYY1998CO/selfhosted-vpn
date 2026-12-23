package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/LYY1998CO/selfhosted-vpn/internal/control"
	"github.com/LYY1998CO/selfhosted-vpn/internal/dataplane/singbox"
)

const version = "0.1.0-dev"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "version":
		fmt.Printf("vpnctl %s (dataplane: sing-box)\n", version)
	case "init":
		fs := flag.NewFlagSet("init", flag.ExitOnError)
		out := fs.String("out", "config.local.json", "output deployment config path")
		server := fs.String("server", "your-vps.example.com", "public host or IP of exit VPS")
		_ = fs.Parse(os.Args[2:])

		cfg, err := control.DefaultConfig(*server)
		if err != nil {
			fatalf("init config: %v", err)
		}
		if err := control.SaveConfig(*out, cfg); err != nil {
			fatalf("save config: %v", err)
		}
		fmt.Printf("wrote %s (user=%q)\n", *out, cfg.Users[0].Name)
	case "render-server":
		fs := flag.NewFlagSet("render-server", flag.ExitOnError)
		cfgPath := fs.String("config", "config.local.json", "deployment config path")
		_ = fs.Parse(os.Args[2:])

		cfg, err := control.LoadConfig(*cfgPath)
		if err != nil {
			fatalf("load config: %v", err)
		}
		data, err := singbox.New().RenderServer(cfg)
		if err != nil {
			fatalf("render server config: %v", err)
		}
		fmt.Println(string(data))
	case "render-client":
		fs := flag.NewFlagSet("render-client", flag.ExitOnError)
		cfgPath := fs.String("config", "config.local.json", "deployment config path")
		user := fs.String("user", "default", "user name to render client config for")
		_ = fs.Parse(os.Args[2:])

		cfg, err := control.LoadConfig(*cfgPath)
		if err != nil {
			fatalf("load config: %v", err)
		}
		data, err := singbox.New().RenderClient(cfg, *user)
		if err != nil {
			fatalf("render client config: %v", err)
		}
		fmt.Println(string(data))
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `Usage: vpnctl <command> [flags]

Commands:
  version        Print CLI version and default data plane
  init           Generate a starter deployment config (config.local.json)
  render-server  Render sing-box server JSON config to stdout
  render-client  Render sing-box client JSON config to stdout`)
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
