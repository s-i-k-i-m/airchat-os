package main

import (
	"airchatos/internal/config"
	"airchatos/internal/netinfo"
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

type apiAdminSummary struct {
	System        netinfo.SystemStatus `json:"system"`
	OnlineUsers   int                  `json:"online_users"`
	RoomCount     int                  `json:"room_count"`
	TotalMessages int                  `json:"total_messages"`
	MediaCount    int                  `json:"media_count"`
	MediaBytes    int64                `json:"media_bytes"`
}

func main() {
	cfgPath := flag.String("config", "/etc/airchat/airchat.conf", "Path to airchat.conf")
	apiBase := flag.String("api", "http://127.0.0.1:80", "Local airchatd URL")
	once := flag.Bool("once", false, "Render once and exit (useful for diagnostics)")
	flag.Parse()

	if *once {
		renderScreen(*cfgPath, *apiBase)
		return
	}

	// A single goroutine owns os.Stdin. Prompts read lines from this same
	// channel instead of opening a second reader, which used to deadlock the
	// TUI.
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

	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	renderScreen(*cfgPath, *apiBase)
	for {
		select {
		case <-ticker.C:
			renderScreen(*cfgPath, *apiBase)
		case line, ok := <-cmdCh:
			if !ok {
				return
			}
			if line == "" {
				renderScreen(*cfgPath, *apiBase)
				continue
			}
			handleCommand(strings.ToLower(line), *cfgPath, *apiBase, nextLine)
			renderScreen(*cfgPath, *apiBase)
		}
	}
}

func readRuntimePIN(cfg config.Config) string {
	if b, err := os.ReadFile("/run/airchat/admin_pin"); err == nil {
		if p := strings.TrimSpace(string(b)); p != "" {
			return p
		}
	}
	return cfg.AdminPIN
}

func fetchSummary(apiBase, pin string) *apiAdminSummary {
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(apiBase, "/")+"/api/admin/status", nil)
	if err != nil {
		return nil
	}
	req.Header.Set("X-Admin-PIN", pin)
	client := &http.Client{Timeout: 800 * time.Millisecond}
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil
	}
	var sum apiAdminSummary
	if json.NewDecoder(resp.Body).Decode(&sum) != nil {
		return nil
	}
	return &sum
}

func renderScreen(cfgPath, apiBase string) {
	cfg := config.Load(cfgPath)
	pin := readRuntimePIN(cfg)
	sum := fetchSummary(apiBase, pin)
	sys := netinfo.ReadSystemStatus(cfg.StatePath, cfg.LeasesPath, cfg.SSID, cfg.WiFiPassword, cfg.Channel, cfg.GatewayIP)
	if sum != nil {
		sys = sum.System
	}

	qrLines := []string{}
	if qr, err := netinfo.EncodeQR(netinfo.WiFiQRPayload(cfg.SSID, cfg.WiFiPassword)); err == nil {
		qrLines = strings.Split(strings.TrimSuffix(qr.RenderTerminal(), "\n"), "\n")
	}

	// Clear screen and move cursor home (kept compact <= 23 rows for old 80x25 / 800x600 laptops)
	fmt.Print("\x1b[2J\x1b[H")
	fmt.Println("\x1b[1;36m=== AirChatOS • Wi-Fi Access Point & Local Chat Appliance ===\x1b[0m")

	statusBadge := "\x1b[1;33m" + sys.APState + "\x1b[0m"
	if sys.APActive {
		statusBadge = "\x1b[1;32mACTIVE\x1b[0m"
	} else if sys.APError != "" {
		statusBadge = "\x1b[1;31m" + truncateStr(sys.APError, 32) + "\x1b[0m"
	}

	passStr := "\x1b[1;32mOPEN (No Password)\x1b[0m"
	if cfg.WiFiPassword != "" {
		passStr = "\x1b[1;33m" + truncateStr(cfg.WiFiPassword, 32) + "\x1b[0m"
	}

	onlineUsers := 0
	totalMsgs := 0
	if sum != nil {
		onlineUsers = sum.OnlineUsers
		totalMsgs = sum.TotalMessages
	}

	left := []string{
		fmt.Sprintf(" AP Status : %s", statusBadge),
		fmt.Sprintf(" Interface : %s", truncateStr(nonEmpty(sys.Interface, "none")+" ("+nonEmpty(sys.Driver, "-")+")", 34)),
		fmt.Sprintf(" Wi-Fi SSID: \x1b[1;36m%s\x1b[0m (Ch %d)", truncateStr(cfg.SSID, 24), cfg.Channel),
		fmt.Sprintf(" Password  : %s", passStr),
		fmt.Sprintf(" Chat URL  : \x1b[1;37mhttp://%s\x1b[0m", cfg.GatewayIP),
		fmt.Sprintf(" Admin PIN : \x1b[1;35m%s\x1b[0m", pin),
		fmt.Sprintf(" Devices   : \x1b[1;37m%d\x1b[0m  | Chat Online: \x1b[1;32m%d\x1b[0m", len(sys.Leases), onlineUsers),
		fmt.Sprintf(" Messages  : \x1b[1;37m%d\x1b[0m  | Uptime: %s", totalMsgs, nonEmpty(sys.Uptime, "-")),
		fmt.Sprintf(" RAM Used  : %d / %d MB", sys.MemUsedMB, sys.MemTotalMB),
	}

	if sys.RFKillHard {
		left = append(left, " \x1b[1;41;37m WIFI SWITCH OFF! Turn switch ON \x1b[0m")
	}

	// Render side-by-side status + Wi-Fi QR Code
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
			fmt.Printf("%s  %s\n", padANSI(l, 48), q)
		} else {
			fmt.Println(l)
		}
	}

	if sys.APError != "" {
		fmt.Printf(" \x1b[1;31mDetail: %s\x1b[0m\n", sys.APError)
	}
	fmt.Println("\x1b[90m--------------------------------------------------------------------------\x1b[0m")
	fmt.Println(" [s] SSID  [p] Password  [c] Channel  [r] Restart AP  [u] Devices  [b/x] Reboot/Off")
	fmt.Print("airchat> ")
}

func handleCommand(cmd, cfgPath, apiBase string, nextLine func() string) {
	cfg := config.Load(cfgPath)
	pin := readRuntimePIN(cfg)

	switch cmd {
	case "s":
		fmt.Print("New Wi-Fi SSID: ")
		val := strings.TrimSpace(nextLine())
		if val != "" {
			applyWiFiChange(apiBase, pin, cfgPath, val, cfg.WiFiPassword, cfg.Channel)
		}
	case "p":
		fmt.Print("New WPA2 Password (8-63 chars, or empty for OPEN Wi-Fi): ")
		val := strings.TrimSpace(nextLine())
		if val == "" || len(val) >= 8 {
			applyWiFiChange(apiBase, pin, cfgPath, cfg.SSID, val, cfg.Channel)
		} else {
			fmt.Println("Password must be empty or at least 8 characters.")
			time.Sleep(2 * time.Second)
		}
	case "c":
		fmt.Print("Wi-Fi Channel (1-11, e.g. 1, 6, 11): ")
		val := nextLine()
		if ch, err := strconv.Atoi(strings.TrimSpace(val)); err == nil && ch >= 1 && ch <= 13 {
			applyWiFiChange(apiBase, pin, cfgPath, cfg.SSID, cfg.WiFiPassword, ch)
		}
	case "r":
		fmt.Println("Restarting Wi-Fi Access Point...")
		_ = netinfo.RestartAP()
		time.Sleep(1 * time.Second)
	case "u":
		fmt.Println("\nConnected Wi-Fi DHCP Leases:")
		for _, l := range netinfo.ReadDHCPLeases(cfg.LeasesPath) {
			fmt.Printf("  %-15s  %-17s  %s\n", l.IP, l.MAC, l.Hostname)
		}
		fmt.Print("Press Enter to continue...")
		nextLine()
	case "b":
		fmt.Println("Rebooting laptop...")
		_ = netinfo.PowerAction("reboot")
	case "x":
		fmt.Println("Powering off laptop...")
		_ = netinfo.PowerAction("poweroff")
	}
}

func applyWiFiChange(apiBase, pin, cfgPath, ssid, pass string, channel int) {
	body, _ := json.Marshal(map[string]any{
		"ssid":          ssid,
		"wifi_password": pass,
		"channel":       channel,
	})
	req, _ := http.NewRequest(http.MethodPost, strings.TrimRight(apiBase, "/")+"/api/admin/wifi", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Admin-PIN", pin)
	client := &http.Client{Timeout: 5 * time.Second}
	if resp, err := client.Do(req); err == nil {
		_ = resp.Body.Close()
		return
	}
	// Fallback if airchatd isn't reachable yet
	cfg := config.Load(cfgPath)
	cfg.SSID = ssid
	cfg.WiFiPassword = pass
	cfg.Channel = channel
	_ = config.Save(cfg, cfgPath)
	_ = netinfo.RestartAP()
}

func nonEmpty(s, fallback string) string {
	if strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

func truncateStr(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 3 {
		return string(r[:max])
	}
	return string(r[:max-3]) + "..."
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
