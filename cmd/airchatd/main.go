package main

import (
	"airchatos/internal/config"
	"airchatos/internal/server"
	"airchatos/internal/tlsgen"
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

func main() {
	cfgPath := flag.String("config", "", "Path to airchat.conf")
	listenOverride := flag.String("listen", "", "Override HTTP listen address (e.g. :8080)")
	httpsOverride := flag.String("https", "", "Override HTTPS listen address (e.g. :443 or :8443)")
	dataOverride := flag.String("data", "", "Override persistent data directory")
	flag.Parse()

	cfg := config.Load(*cfgPath)
	if *listenOverride != "" {
		cfg.ListenAddr = *listenOverride
	}
	if *httpsOverride != "" {
		cfg.HTTPSAddr = *httpsOverride
	}
	if *dataOverride != "" {
		cfg.DataDir = *dataOverride
	}

	// Persist runtime Admin PIN so the laptop TUI and web admin panel use the same PIN.
	if pinDir := os.Getenv("AIRCHAT_PIN_FILE"); pinDir != "" {
		_ = os.MkdirAll(filepath.Dir(pinDir), 0o755)
		_ = os.WriteFile(pinDir, []byte(cfg.AdminPIN), 0o600)
	} else if _, err := os.Stat("/run"); err == nil {
		_ = os.MkdirAll("/run/airchat", 0o755)
		_ = os.WriteFile("/run/airchat/admin_pin", []byte(cfg.AdminPIN), 0o600)
	}

	// Bind HTTPS listener first so /api/info advertises the active HTTPS port for WebRTC calls.
	var httpsLn net.Listener
	var tlsBundle *tlsgen.Bundle
	if cfg.HTTPSAddr != "off" && cfg.HTTPSAddr != "" {
		var err error
		tlsBundle, err = tlsgen.LoadOrCreate(cfg.DataDir, []string{cfg.GatewayIP})
		if err != nil {
			log.Printf("warning: TLS cert init failed (HTTPS disabled): %v", err)
		} else {
			httpsLn, cfg.HTTPSPort = listenHTTPSWithFallback(cfg.HTTPSAddr)
			if httpsLn == nil {
				log.Printf("warning: could not bind HTTPS port %s", cfg.HTTPSAddr)
				cfg.HTTPSPort = 0
			}
		}
	}

	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("airchatd init failed: %v", err)
	}
	if tlsBundle != nil {
		srv.SetCAPEM(tlsBundle.CAPEM)
	}

	// Prune disconnected HTTP-polling users periodically.
	stopPrune := make(chan struct{})
	go func() {
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				srv.Hub().PruneIdleUsers(25 * time.Second)
			case <-stopPrune:
				return
			}
		}
	}()

	httpSrv := &http.Server{
		Addr:              cfg.ListenAddr,
		Handler:           srv,
		ReadHeaderTimeout: 10 * time.Second,
	}

	var httpsSrv *http.Server
	if httpsLn != nil && tlsBundle != nil {
		httpsSrv = &http.Server{
			Handler:           srv,
			TLSConfig:         tlsBundle.TLSConfig,
			ReadHeaderTimeout: 10 * time.Second,
		}
		go func() {
			if err := httpsSrv.ServeTLS(httpsLn, "", ""); err != nil && err != http.ErrServerClosed {
				log.Printf("https server error: %v", err)
			}
		}()
	}

	log.Printf("AirChatOS daemon listening on %s (HTTPS=%d SSID=%q Gateway=%s)",
		cfg.ListenAddr, cfg.HTTPSPort, cfg.SSID, cfg.GatewayIP)
	fmt.Printf("AirChatOS ready at http://%s (HTTPS port %d for WebRTC calls)\n", cfg.GatewayIP, cfg.HTTPSPort)

	go func() {
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh
	close(stopPrune)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
	if httpsSrv != nil {
		_ = httpsSrv.Shutdown(ctx)
	}
}

func listenHTTPSWithFallback(addr string) (net.Listener, int) {
	if ln, err := net.Listen("tcp", addr); err == nil {
		_, pStr, _ := net.SplitHostPort(ln.Addr().String())
		p, _ := strconv.Atoi(pStr)
		return ln, p
	}
	host := ""
	if h, _, err := net.SplitHostPort(addr); err == nil && h != "" {
		host = h
	}
	for _, p := range []int{8443, 8444, 8445} {
		cand := host + ":" + strconv.Itoa(p)
		if !strings.Contains(cand, ":") {
			cand = ":" + strconv.Itoa(p)
		}
		if ln, err := net.Listen("tcp", cand); err == nil {
			return ln, p
		}
	}
	return nil, 0
}
