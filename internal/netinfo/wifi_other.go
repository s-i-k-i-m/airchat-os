//go:build !windows

package netinfo

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

type apStateFile struct {
	Interface  string `json:"interface"`
	Driver     string `json:"driver"`
	APActive   bool   `json:"ap_active"`
	APState    string `json:"ap_state"`
	APError    string `json:"ap_error"`
	RFKillHard bool   `json:"rfkill_hard"`
}

func fillPlatformStatus(st *SystemStatus) {
	st.Uptime = readLinuxUptime()
	st.MemTotalMB, st.MemUsedMB = readLinuxMemMB()
}

func readLinuxStateIfPresent(st *SystemStatus, statePath string) {
	if statePath == "" {
		return
	}
	b, err := os.ReadFile(statePath)
	if err != nil {
		return
	}
	var f apStateFile
	if json.Unmarshal(b, &f) == nil {
		st.Interface = f.Interface
		st.Driver = f.Driver
		st.APActive = f.APActive
		if f.APState != "" {
			st.APState = f.APState
		}
		st.APError = f.APError
		st.RFKillHard = f.RFKillHard
	}
}

// RestartAPWithConfig restarts the Linux AP service using updated airchat.conf.
func RestartAPWithConfig(_, _ string, _ int) error {
	return RestartAP()
}

// RestartAP restarts the OpenRC airchat-ap service on Alpine Linux.
func RestartAP() error {
	if _, err := os.Stat("/sbin/rc-service"); err == nil {
		out, err := exec.Command("/sbin/rc-service", "airchat-ap", "restart").CombinedOutput()
		if err != nil {
			return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	if _, err := os.Stat("/usr/local/bin/airchat-ap-setup.sh"); err == nil {
		out, err := exec.Command("/bin/sh", "/usr/local/bin/airchat-ap-setup.sh").CombinedOutput()
		if err != nil {
			return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	return fmt.Errorf("airchat-ap service script not found")
}

// PowerAction runs reboot or poweroff on Linux.
func PowerAction(action string) error {
	switch action {
	case "reboot":
		return exec.Command("/sbin/reboot").Start()
	case "poweroff":
		return exec.Command("/sbin/poweroff").Start()
	default:
		return fmt.Errorf("unknown action: %s", action)
	}
}

func readLinuxUptime() string {
	b, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return "-"
	}
	parts := strings.Fields(string(b))
	if len(parts) == 0 {
		return "-"
	}
	secF, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return "-"
	}
	d := time.Duration(secF) * time.Second
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	if h > 0 {
		return fmt.Sprintf("%dh %02dm %02ds", h, m, s)
	}
	return fmt.Sprintf("%dm %02ds", m, s)
}

func readLinuxMemMB() (totalMB, usedMB int64) {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return 0, 0
	}
	defer f.Close()

	var totalKB, availKB int64
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "MemTotal:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				totalKB, _ = strconv.ParseInt(fields[1], 10, 64)
			}
		} else if strings.HasPrefix(line, "MemAvailable:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				availKB, _ = strconv.ParseInt(fields[1], 10, 64)
			}
		}
	}
	totalMB = totalKB / 1024
	if totalKB >= availKB {
		usedMB = (totalKB - availKB) / 1024
	}
	return totalMB, usedMB
}
