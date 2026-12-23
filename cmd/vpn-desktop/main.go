package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/LYY1998CO/selfhosted-vpn/internal/app"
	"github.com/LYY1998CO/selfhosted-vpn/internal/server"
)

var version = "0.2.0"

func main() {
	addr := flag.String("addr", "127.0.0.1:17890", "local listen address for the desktop UI/API")
	cfgPath := flag.String("config", "config.local.json", "path to deployment state config")
	noOpen := flag.Bool("no-open", false, "do not automatically open the browser window")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("vpn-desktop %s (dataplane: sing-box)\n", version)
		return
	}

	svc, err := app.NewService(*cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: initialize service: %v\n", err)
		os.Exit(1)
	}
	defer svc.Close()

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		// Fall back to an ephemeral localhost port if the default port is busy.
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: listen: %v\n", err)
			os.Exit(1)
		}
	}

	url := "http://" + ln.Addr().String()
	httpSrv := &http.Server{
		Handler:           server.New(svc),
		ReadHeaderTimeout: 10 * time.Second,
	}

	fmt.Printf("SelfHosted VPN Desktop v%s running at %s\n", version, url)
	fmt.Printf("Config file: %s\n", *cfgPath)
	fmt.Println("Press Ctrl+C to stop.")

	if !*noOpen {
		go openBrowser(url)
	}

	errCh := make(chan error, 1)
	go func() {
		if err := httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)

	select {
	case <-sigCh:
		fmt.Println("\nShutting down...")
	case err := <-errCh:
		fmt.Fprintf(os.Stderr, "server error: %v\n", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
}

func openBrowser(url string) {
	time.Sleep(300 * time.Millisecond)
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}
