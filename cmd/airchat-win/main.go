//go:build windows

package main

import (
	"airchatos/internal/config"
	"airchatos/internal/netinfo"
	"airchatos/internal/server"
	"airchatos/internal/tlsgen"
	"bufio"
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

func main() {
	vtOK := netinfo.EnableWindowsConsoleUTF8()

	ssidFlag := flag.String("ssid", "", "Custom Wi-Fi Hotspot SSID (default from config or AirChat-WiFi)")
	passFlag := flag.String("pass", "", "Wi-Fi Hotspot WPA2 password (8-63 chars; default airchat123 if hotspot started)")
	portFlag := flag.Int("port", 0, "HTTP port (0 = auto-try 80 then 8080..8090)")
	hotspotFlag := flag.Bool("hotspot", false, "Automatically start Windows Wi-Fi Hotspot on launch")
	noBrowser := flag.Bool("no-browser", false, "Do not open browser automatically")
	once := flag.Bool("once", false, "Start briefly, render dashboard once, and exit cleanly (for diagnostics)")
	flag.Parse()

	baseDir := resolvePortableDir()
	dataDir := filepath.Join(baseDir, "airchat-data")
	cfgPath := filepath.Join(dataDir, "airchat.conf")
	_ = os.MkdirAll(dataDir, 0o755)

	cfg := config.Load(cfgPath)
	cfg.DataDir = dataDir
	cfg.ConfigPath = cfgPath
	if *ssidFlag != "" {
		cfg.SSID = *ssidFlag
	}
	if *passFlag != "" {
		cfg.WiFiPassword = *passFlag
	}

	var hotspotMsg string
	startedHotspotHere := false
	if *hotspotFlag {
		fmt.Println("Starting Windows Wi-Fi Hotspot...")
		res, err := netinfo.StartWindowsHotspot(cfg.SSID, cfg.WiFiPassword)
		if err != nil {
			hotspotMsg = "Hotspot error: " + err.Error()
		} else {
			startedHotspotHere = true
			cfg.SSID = res.SSID
			cfg.WiFiPassword = res.Password
			hotspotMsg = "Hotspot ACTIVE (" + res.Method + ")"
			_ = config.Save(cfg, cfgPath)
		}
	}

	ln, actualPort, err := openPort(*portFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to bind HTTP port: %v\n", err)
		os.Exit(1)
	}
	cfg.ListenAddr = fmt.Sprintf(":%d", actualPort)

	httpsLn, httpsPort := openHTTPSPort(actualPort)
	cfg.HTTPSPort = httpsPort

	fwStatus := "Check Firewall [f]"
	if err := netinfo.EnsureWindowsFirewallRule(actualPort, false); err == nil {
		if httpsPort > 0 {
			_ = netinfo.EnsureWindowsFirewallRule(httpsPort, false)
		}
		fwStatus = fmt.Sprintf("Firewall OK (%d/%d)", actualPort, httpsPort)
	}

	bestIP := netinfo.PreferredWindowsIP()
	cfg.GatewayIP = formatHostPort(bestIP, actualPort)

	tlsBundle, tlsErr := tlsgen.LoadOrCreate(dataDir, append(netinfo.LocalIPv4Addresses(), bestIP))
	if tlsErr != nil {
		httpsPort = 0
		cfg.HTTPSPort = 0
	}

	srv, err := server.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize server: %v\n", err)
		os.Exit(1)
	}
	if tlsBundle != nil {
		srv.SetCAPEM(tlsBundle.CAPEM)
	}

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
		Handler:           srv,
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		_ = httpSrv.Serve(ln)
	}()

	var httpsSrv *http.Server
	if httpsLn != nil && tlsBundle != nil {
		httpsSrv = &http.Server{
			Handler:           srv,
			TLSConfig:         tlsBundle.TLSConfig,
			ReadHeaderTimeout: 10 * time.Second,
		}
		go func() {
			_ = httpsSrv.ServeTLS(httpsLn, "", "")
		}()
	}

	localURL := formatURL("127.0.0.1", actualPort)
	if !*noBrowser && !*once {
		netinfo.OpenWindowsBrowser(localURL)
	}

	var mu sync.Mutex
	state := uiState{
		vtOK:       vtOK,
		port:       actualPort,
		httpsPort:  httpsPort,
		fwStatus:   fwStatus,
		hotspotMsg: hotspotMsg,
	}

	render := func() {
		mu.Lock()
		defer mu.Unlock()
		renderDashboard(srv, &state)
	}

	render()
	if *once {
		close(stopPrune)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(ctx)
		if httpsSrv != nil {
			_ = httpsSrv.Shutdown(ctx)
		}
		return
	}

	// One goroutine owns os.Stdin so interactive prompts never race a second
	// reader (which used to swallow lines or deadlock).
	cmdCh := make(chan string, 4)
	go func() {
		defer close(cmdCh)
		reader := bufio.NewReader(os.Stdin)
		for {
			line, err := reader.ReadString('\n')
			if line != "" {
				cmdCh <- strings.TrimSpace(line)
			}
			if err != nil {
				return
			}
		}
	}()
	nextLine := func() string {
		line, ok := <-cmdCh
		if !ok {
			return ""
		}
		return line
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(4 * time.Second)
	defer ticker.Stop()

loop:
	for {
		select {
		case <-ticker.C:
			render()
		case <-sigCh:
			break loop
		case raw, ok := <-cmdCh:
			if !ok {
				break loop
			}
			cmd := strings.ToLower(raw)
			switch cmd {
			case "q", "quit", "exit":
				break loop
			case "h":
				curCfg := srv.Config()
				fmt.Printf("Wi-Fi Hotspot SSID [%s]: ", curCfg.SSID)
				sIn := strings.TrimSpace(nextLine())
				if sIn == "" {
					sIn = curCfg.SSID
				}
				defPass := curCfg.WiFiPassword
				if len(defPass) < 8 {
					defPass = "airchat123"
				}
				fmt.Printf("WPA2 Password (8-63 chars) [%s]: ", defPass)
				pIn := strings.TrimSpace(nextLine())
				if pIn == "" {
					pIn = defPass
				}
				fmt.Println("Starting Windows Wi-Fi Hotspot...")
				res, err := netinfo.StartWindowsHotspot(sIn, pIn)
				mu.Lock()
				if err != nil {
					state.hotspotMsg = "Hotspot error: " + err.Error()
				} else {
					startedHotspotHere = true
					state.hotspotMsg = "Hotspot ACTIVE (" + res.Method + ")"
					curCfg.SSID = res.SSID
					curCfg.WiFiPassword = res.Password
					curCfg.GatewayIP = formatHostPort(res.GatewayIP, actualPort)
					_ = config.Save(curCfg, cfgPath)
				}
				mu.Unlock()
				render()
			case "x":
				fmt.Println("Stopping Windows Wi-Fi Hotspot...")
				_ = netinfo.StopWindowsHotspot()
				startedHotspotHere = false
				mu.Lock()
				state.hotspotMsg = "Hotspot stopped"
				mu.Unlock()
				render()
			case "f":
				fmt.Printf("Requesting firewall allow rule for ports %d / %d...\n", actualPort, httpsPort)
				err := netinfo.EnsureWindowsFirewallRule(actualPort, true)
				if err == nil && httpsPort > 0 {
					_ = netinfo.EnsureWindowsFirewallRule(httpsPort, true)
				}
				mu.Lock()
				if err == nil {
					state.fwStatus = fmt.Sprintf("Firewall OK (%d/%d)", actualPort, httpsPort)
				} else {
					state.fwStatus = "Firewall: " + err.Error()
				}
				mu.Unlock()
				render()
			case "b":
				netinfo.OpenWindowsBrowser(localURL)
			case "d":
				wi := netinfo.DetectWindowsWiFiAdapter()
				fmt.Println("\n--- Windows Wi-Fi Adapter Diagnostics ---")
				if wi.Present {
					fmt.Printf("Adapter: %s | Driver: %s\n", wi.Name, wi.Driver)
					fmt.Printf("HostedNetwork: %v | Wi-Fi Direct: %v | State: %s\n", wi.HostedNetworkSupport, wi.WiFiDirectSupport, wi.RadioState)
				} else {
					fmt.Println("No wireless interface reported by netsh wlan.")
				}
				fmt.Println(wi.RawDiagnostics)
				fmt.Print("Press Enter to return...")
				nextLine()
				render()
			case "r", "":
				render()
			}
		}
	}

	close(stopPrune)
	if startedHotspotHere {
		_ = netinfo.StopWindowsHotspot()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
	if httpsSrv != nil {
		_ = httpsSrv.Shutdown(ctx)
	}
}

type uiState struct {
	vtOK       bool
	port       int
	httpsPort  int
	fwStatus   string
	hotspotMsg string
}

func renderDashboard(srv *server.Server, st *uiState) {
	cfg := srv.Config()
	hs := netinfo.QueryWindowsHotspot()
	ips := netinfo.LocalIPv4Addresses()
	sys := netinfo.ReadSystemStatus("", "", cfg.SSID, cfg.WiFiPassword, cfg.Channel, cfg.GatewayIP)
	online, _, msgs, _ := srv.Hub().Stats()

	primaryIP := "127.0.0.1"
	if hs.Active && hs.GatewayIP != "" {
		primaryIP = hs.GatewayIP
	} else if len(ips) > 0 {
		primaryIP = ips[0]
	}
	chatURL := formatURL(primaryIP, st.port)

	qrTarget := chatURL
	qrLabel := "Scan QR -> Open Chat URL"
	if hs.Active && hs.SSID != "" && hs.Password != "" {
		qrTarget = netinfo.WiFiQRPayload(hs.SSID, hs.Password)
		qrLabel = "Scan QR -> Join Wi-Fi (" + hs.SSID + ")"
	}

	var qrLines []string
	if qr, err := netinfo.EncodeQR(qrTarget); err == nil {
		if st.vtOK {
			qrLines = strings.Split(strings.TrimSuffix(qr.RenderTerminal(), "\n"), "\n")
		}
	}

	clr := func(code, txt string) string {
		if !st.vtOK {
			return txt
		}
		return code + txt + "\x1b[0m"
	}

	if st.vtOK {
		fmt.Print("\x1b[2J\x1b[H")
	} else {
		fmt.Println(strings.Repeat("=", 74))
	}

	fmt.Println(clr("\x1b[1;36m", "=== AirChatOS Windows Edition • Local Wi-Fi Hotspot & Chat Server ==="))

	hsBadge := clr("\x1b[1;33m", "OFF (Press [h] to start Wi-Fi Hotspot)")
	if hs.Active {
		hsBadge = clr("\x1b[1;32m", "ACTIVE ("+hs.Method+")")
	}

	passInfo := hs.Password
	if passInfo == "" {
		passInfo = cfg.WiFiPassword
	}
	if !hs.Active {
		passInfo = "-"
	}

	ssidShow := cfg.SSID
	if hs.Active && hs.SSID != "" {
		ssidShow = hs.SSID
	}

	wInfo := netinfo.DetectWindowsWiFiAdapter()
	cardSummary := "Not detected (Check Device Manager / wlansvc)"
	if wInfo.Present {
		cardSummary = wInfo.Driver
		if cardSummary == "" {
			cardSummary = wInfo.Name
		}
		if len(cardSummary) > 36 {
			cardSummary = cardSummary[:33] + "..."
		}
	}

	left := []string{
		" Hotspot   : " + hsBadge,
		" Wi-Fi Card: " + cardSummary,
		" Wi-Fi SSID: " + clr("\x1b[1;36m", ssidShow),
		" Password  : " + clr("\x1b[1;33m", passInfo),
		" Chat URL  : " + clr("\x1b[1;32m", chatURL),
		" Calls URL : " + clr("\x1b[1;36m", formatHTTPSURL(primaryIP, st.httpsPort)),
		" Local URL : " + formatURL("127.0.0.1", st.port),
		" Admin PIN : " + clr("\x1b[1;35m", cfg.AdminPIN),
		" Firewall  : " + st.fwStatus,
		fmt.Sprintf(" Online    : %d users | Messages: %d", online, msgs),
		fmt.Sprintf(" RAM Used  : %d / %d MB | Up: %s", sys.MemUsedMB, sys.MemTotalMB, sys.Uptime),
	}

	if len(ips) > 1 {
		extra := strings.Join(ips, ", ")
		if len(extra) > 33 {
			extra = extra[:33] + "..."
		}
		left = append(left, " Other IPs : "+extra)
	}
	if st.hotspotMsg != "" {
		msg := st.hotspotMsg
		if len(msg) > 35 {
			msg = msg[:32] + "..."
		}
		left = append(left, " Status    : "+msg)
	}

	maxRows := len(left)
	if len(qrLines) > maxRows {
		maxRows = len(qrLines)
	}
	for i := 0; i < maxRows; i++ {
		l := ""
		if i < len(left) {
			l = left[i]
		}
		q := ""
		if i < len(qrLines) {
			q = qrLines[i]
		}
		if q != "" {
			fmt.Printf("%s  %s\n", padANSI(l, 52), q)
		} else {
			fmt.Println(l)
		}
	}

	if len(qrLines) > 0 {
		fmt.Println(" " + clr("\x1b[90m", qrLabel))
	}
	fmt.Println("--------------------------------------------------------------------------")
	fmt.Println(" [h] Hotspot  [x] Stop AP  [d] Wi-Fi Diag  [f] Firewall  [b] Browser  [q] Quit")
	fmt.Print("airchat-win> ")
}

func resolvePortableDir() string {
	exe, err := os.Executable()
	if err == nil {
		dir := filepath.Dir(exe)
		low := strings.ToLower(dir)
		// If running via `go run` from Temp, store data in current working directory instead.
		if !strings.Contains(low, `\temp\go-build`) && !strings.Contains(low, `\appdata\local\temp`) {
			return dir
		}
	}
	wd, err := os.Getwd()
	if err == nil {
		return wd
	}
	return "."
}

func openPort(preferred int) (net.Listener, int, error) {
	if preferred > 0 {
		ln, err := net.Listen("tcp", ":"+strconv.Itoa(preferred))
		return ln, preferred, err
	}
	candidates := []int{80, 8080, 8081, 8082, 8088, 9090}
	var lastErr error
	for _, p := range candidates {
		ln, err := net.Listen("tcp", ":"+strconv.Itoa(p))
		if err == nil {
			return ln, p, nil
		}
		lastErr = err
	}
	return nil, 0, lastErr
}

func openHTTPSPort(httpPort int) (net.Listener, int) {
	candidates := []int{8443, 8444, 8445, 9443}
	if httpPort == 80 {
		candidates = append([]int{443}, candidates...)
	}
	for _, p := range candidates {
		ln, err := net.Listen("tcp", ":"+strconv.Itoa(p))
		if err == nil {
			return ln, p
		}
	}
	return nil, 0
}

func formatHTTPSURL(ip string, port int) string {
	if port <= 0 {
		return "disabled"
	}
	if port == 443 {
		return "https://" + ip
	}
	return fmt.Sprintf("https://%s:%d", ip, port)
}

func formatHostPort(ip string, port int) string {
	if port == 80 {
		return ip
	}
	return fmt.Sprintf("%s:%d", ip, port)
}

func formatURL(ip string, port int) string {
	if port == 80 {
		return "http://" + ip
	}
	return fmt.Sprintf("http://%s:%d", ip, port)
}

func padANSI(s string, width int) string {
	vis := 0
	inEsc := false
	for _, r := range s {
		if r == '\x1b' {
			inEsc = true
			continue
		}
		if inEsc {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEsc = false
			}
			continue
		}
		vis++
	}
	if vis >= width {
		return s
	}
	return s + strings.Repeat(" ", width-vis)
}
