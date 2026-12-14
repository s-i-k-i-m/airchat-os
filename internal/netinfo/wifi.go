package netinfo

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// LeaseEntry represents a connected device from dnsmasq DHCP leases or Windows hotspot.
type LeaseEntry struct {
	ExpiresAt time.Time `json:"expires_at"`
	MAC       string    `json:"mac"`
	IP        string    `json:"ip"`
	Hostname  string    `json:"hostname"`
}

// SystemStatus describes host hardware, Wi-Fi AP, and resource health.
type SystemStatus struct {
	OS          string       `json:"os"`
	Arch        string       `json:"arch"`
	Hostname    string       `json:"hostname"`
	Uptime      string       `json:"uptime"`
	MemTotalMB  int64        `json:"mem_total_mb"`
	MemUsedMB   int64        `json:"mem_used_mb"`
	Interface   string       `json:"interface"`
	Driver      string       `json:"driver"`
	SSID        string       `json:"ssid"`
	HasPassword bool         `json:"has_password"`
	Channel     int          `json:"channel"`
	GatewayIP   string       `json:"gateway_ip"`
	APActive    bool         `json:"ap_active"`
	APState     string       `json:"ap_state"`
	APError     string       `json:"ap_error,omitempty"`
	RFKillHard  bool         `json:"rfkill_hard"`
	Leases      []LeaseEntry `json:"leases"`
}

// ReadSystemStatus gathers OS telemetry, AP daemon state, and connected clients.
func ReadSystemStatus(statePath, leasesPath, ssid, wifiPass string, channel int, gatewayIP string) SystemStatus {
	st := SystemStatus{
		OS:          runtime.GOOS,
		Arch:        runtime.GOARCH,
		SSID:        ssid,
		HasPassword: wifiPass != "",
		Channel:     channel,
		GatewayIP:   gatewayIP,
		APState:     "standby",
	}
	if h, err := os.Hostname(); err == nil {
		st.Hostname = h
	}

	fillPlatformStatus(&st)

	if runtime.GOOS != "windows" {
		if leasesPath != "" {
			st.Leases = ReadDHCPLeases(leasesPath)
		}
		readLinuxStateIfPresent(&st, statePath)
	}
	return st
}

// ReadDHCPLeases parses dnsmasq.leases (epoch mac ip hostname clientid).
func ReadDHCPLeases(path string) []LeaseEntry {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()

	var out []LeaseEntry
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 4 {
			continue
		}
		expSec, _ := strconv.ParseInt(fields[0], 10, 64)
		host := fields[3]
		if host == "*" {
			host = ""
		}
		out = append(out, LeaseEntry{
			ExpiresAt: time.Unix(expSec, 0),
			MAC:       fields[1],
			IP:        fields[2],
			Hostname:  host,
		})
	}
	return out
}

// WiFiQRPayload builds a standard ZXing Wi-Fi QR string.
func WiFiQRPayload(ssid, password string) string {
	esc := func(s string) string {
		s = strings.ReplaceAll(s, `\`, `\\`)
		s = strings.ReplaceAll(s, `;`, `\;`)
		s = strings.ReplaceAll(s, `,`, `\,`)
		s = strings.ReplaceAll(s, `:`, `\:`)
		return s
	}
	if password == "" {
		return fmt.Sprintf("WIFI:T:nopass;S:%s;;", esc(ssid))
	}
	return fmt.Sprintf("WIFI:T:WPA;S:%s;P:%s;;", esc(ssid), esc(password))
}
