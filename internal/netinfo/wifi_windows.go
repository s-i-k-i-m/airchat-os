//go:build windows

package netinfo

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

var (
	kernel32DLL         = syscall.NewLazyDLL("kernel32.dll")
	procGlobalMemoryEx  = kernel32DLL.NewProc("GlobalMemoryStatusEx")
	procGetTickCount64  = kernel32DLL.NewProc("GetTickCount64")
	procSetConsoleOutCP = kernel32DLL.NewProc("SetConsoleOutputCP")
	procGetConsoleMode  = kernel32DLL.NewProc("GetConsoleMode")
	procSetConsoleMode  = kernel32DLL.NewProc("SetConsoleMode")
	procGetStdHandle    = kernel32DLL.NewProc("GetStdHandle")
	shell32DLL          = syscall.NewLazyDLL("shell32.dll")
	procIsUserAnAdmin   = shell32DLL.NewProc("IsUserAnAdmin")
)

type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

// HotspotResult describes the outcome of starting/inspecting the Windows Wi-Fi AP.
type HotspotResult struct {
	Active    bool         `json:"active"`
	Method    string       `json:"method"`
	SSID      string       `json:"ssid"`
	Password  string       `json:"password"`
	GatewayIP string       `json:"gateway_ip"`
	Clients   []LeaseEntry `json:"clients"`
	Error     string       `json:"error,omitempty"`
}

// EnableWindowsConsoleUTF8 turns on UTF-8 and VT ANSI escapes in classic conhost/cmd.
// Returns true if ANSI VT processing is active.
func EnableWindowsConsoleUTF8() bool {
	_, _, _ = procSetConsoleOutCP.Call(65001)
	const stdOutputHandle = ^uintptr(10) // STD_OUTPUT_HANDLE = -11
	h, _, _ := procGetStdHandle.Call(stdOutputHandle)
	if h == 0 || h == ^uintptr(0) {
		return false
	}
	var mode uint32
	r1, _, _ := procGetConsoleMode.Call(h, uintptr(unsafe.Pointer(&mode)))
	if r1 == 0 {
		return false
	}
	const enableVT = 0x0004
	r2, _, _ := procSetConsoleMode.Call(h, uintptr(mode|enableVT))
	return r2 != 0
}

// IsWindowsAdmin reports whether the current process has Administrator privileges.
func IsWindowsAdmin() bool {
	r, _, _ := procIsUserAnAdmin.Call()
	return r != 0
}

// LocalIPv4Addresses returns non-loopback IPv4 addresses sorted with hotspot/LAN IPs first.
func LocalIPv4Addresses() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	type cand struct {
		ip    string
		score int
	}
	var cands []cand
	for _, ifc := range ifaces {
		if (ifc.Flags&net.FlagUp) == 0 || (ifc.Flags&net.FlagLoopback) != 0 {
			continue
		}
		nameLow := strings.ToLower(ifc.Name)
		if strings.Contains(nameLow, "vmware") || strings.Contains(nameLow, "virtualbox") ||
			strings.Contains(nameLow, "vethernet") || strings.Contains(nameLow, "wsl") ||
			strings.Contains(nameLow, "npcap") || strings.Contains(nameLow, "singbox") {
			continue
		}
		addrs, err := ifc.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil || ip4.IsLoopback() {
				continue
			}
			s := ip4.String()
			if strings.HasPrefix(s, "169.254.") {
				continue
			}
			score := 10
			switch {
			case s == "192.168.137.1":
				score = 100 // Windows Mobile Hotspot / ICS gateway
			case strings.Contains(nameLow, "wi-fi") || strings.Contains(nameLow, "wifi") || strings.Contains(nameLow, "wlan") || strings.Contains(nameLow, "local area connection*"):
				score = 80
			case strings.HasPrefix(s, "192.168."):
				score = 60
			case strings.HasPrefix(s, "10."):
				score = 50
			}
			cands = append(cands, cand{ip: s, score: score})
		}
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score > cands[j].score
		}
		return cands[i].ip < cands[j].ip
	})
	seen := map[string]bool{}
	var out []string
	for _, c := range cands {
		if !seen[c.ip] {
			seen[c.ip] = true
			out = append(out, c.ip)
		}
	}
	return out
}

// PreferredWindowsIP returns the best reachable IP for clients (Hotspot IP first, else LAN IP).
func PreferredWindowsIP() string {
	ips := LocalIPv4Addresses()
	if len(ips) > 0 {
		return ips[0]
	}
	return "127.0.0.1"
}

func readWindowsMemoryMB() (totalMB, usedMB int64) {
	var ms memoryStatusEx
	ms.Length = uint32(unsafe.Sizeof(ms))
	r, _, _ := procGlobalMemoryEx.Call(uintptr(unsafe.Pointer(&ms)))
	if r == 0 {
		return 0, 0
	}
	totalMB = int64(ms.TotalPhys / (1024 * 1024))
	availMB := int64(ms.AvailPhys / (1024 * 1024))
	if totalMB >= availMB {
		usedMB = totalMB - availMB
	}
	return totalMB, usedMB
}

func readWindowsUptime() string {
	r, _, _ := procGetTickCount64.Call()
	sec := uint64(r) / 1000
	h := sec / 3600
	m := (sec % 3600) / 60
	s := sec % 60
	if h > 0 {
		return fmt.Sprintf("%dh %02dm %02ds", h, m, s)
	}
	return fmt.Sprintf("%dm %02ds", m, s)
}

func readLinuxStateIfPresent(_ *SystemStatus, _ string) {}

// WindowsWiFiInfo describes the detected physical Wi-Fi adapter and AP support on Windows.
type WindowsWiFiInfo struct {
	Present              bool
	Name                 string
	Driver               string
	HostedNetworkSupport bool
	WiFiDirectSupport    bool
	RadioState           string
	RawDiagnostics       string
}

// DetectWindowsWiFiAdapter inspects physical Wi-Fi cards via netsh wlan.
func DetectWindowsWiFiAdapter() WindowsWiFiInfo {
	var info WindowsWiFiInfo
	drvOut, err := exec.Command("netsh", "wlan", "show", "drivers").CombinedOutput()
	if err == nil {
		txt := string(drvOut)
		info.RawDiagnostics = txt
		for _, line := range strings.Split(txt, "\n") {
			line = strings.TrimSpace(line)
			k, v, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			k = strings.TrimSpace(strings.ToLower(k))
			v = strings.TrimSpace(v)
			switch {
			case strings.HasPrefix(k, "interface name"):
				if info.Name == "" {
					info.Name = v
					info.Present = true
				}
			case k == "driver":
				if info.Driver == "" {
					info.Driver = v
					info.Present = true
				}
			case strings.Contains(k, "hosted network supported"):
				if strings.EqualFold(v, "yes") {
					info.HostedNetworkSupport = true
				}
			case strings.Contains(k, "wireless display supported"):
				if strings.Contains(strings.ToLower(v), "wi-fi driver: yes") {
					info.WiFiDirectSupport = true
				}
			}
		}
	}
	ifOut, err2 := exec.Command("netsh", "wlan", "show", "interfaces").CombinedOutput()
	if err2 == nil {
		txt := string(ifOut)
		info.RawDiagnostics += "\n" + txt
		for _, line := range strings.Split(txt, "\n") {
			line = strings.TrimSpace(line)
			k, v, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			k = strings.TrimSpace(strings.ToLower(k))
			v = strings.TrimSpace(v)
			if k == "state" && info.RadioState == "" {
				info.RadioState = v
			}
			if k == "name" && info.Name == "" {
				info.Name = v
				info.Present = true
			}
			if k == "description" && info.Driver == "" {
				info.Driver = v
				info.Present = true
			}
		}
	}
	return info
}

func fillPlatformStatus(st *SystemStatus) {
	st.Uptime = readWindowsUptime()
	st.MemTotalMB, st.MemUsedMB = readWindowsMemoryMB()

	wInfo := DetectWindowsWiFiAdapter()
	if wInfo.Present {
		st.Driver = wInfo.Driver
	}

	hs := QueryWindowsHotspot()
	if hs.Active {
		st.APActive = true
		st.APState = "active (" + hs.Method + ")"
		st.Interface = hs.Method
		if hs.SSID != "" {
			st.SSID = hs.SSID
		}
		st.HasPassword = hs.Password != ""
		if hs.GatewayIP != "" {
			st.GatewayIP = hs.GatewayIP
		}
		st.Leases = hs.Clients
	} else {
		st.APActive = false
		st.APState = "standby (Windows)"
		if wInfo.Present {
			st.Interface = wInfo.Name
		} else {
			st.Interface = "No Wi-Fi adapter"
		}
		if st.GatewayIP == "" || st.GatewayIP == "10.42.0.1" {
			st.GatewayIP = PreferredWindowsIP()
		}
	}
}

// QueryWindowsHotspot inspects whether Windows Mobile Hotspot or HostedNetwork is active.
func QueryWindowsHotspot() HotspotResult {
	ps := `
$ErrorActionPreference = 'SilentlyContinue'
Add-Type -AssemblyName System.Runtime.WindowsRuntime | Out-Null
$tm = [Windows.Networking.NetworkOperators.NetworkOperatorTetheringManager, Windows.Networking.NetworkOperators, ContentType=WindowsRuntime]
$ni = [Windows.Networking.Connectivity.NetworkInformation, Windows.Networking.Connectivity, ContentType=WindowsRuntime]
$p = [Windows.Networking.Connectivity.NetworkInformation]::GetInternetConnectionProfile()
if (-not $p) { $p = ([Windows.Networking.Connectivity.NetworkInformation]::GetConnectionProfiles() | Select-Object -First 1) }
if ($p) {
  $mgr = [Windows.Networking.NetworkOperators.NetworkOperatorTetheringManager]::CreateFromConnectionProfile($p)
  if ($mgr) {
    $cfg = $mgr.GetCurrentAccessPointConfiguration()
    $state = [string]$mgr.TetheringOperationalState
    $clients = @()
    foreach ($c in $mgr.GetTetheringClients()) {
      $hn = ($c.HostNames | Select-Object -First 1).CanonicalName
      $clients += @{ mac = $c.MacAddress; hostname = $hn; ip = '' }
    }
    @{
      active = ($state -eq 'On')
      method = 'Mobile Hotspot'
      ssid = $cfg.Ssid
      password = $cfg.Passphrase
      clients = $clients
    } | ConvertTo-Json -Compress -Depth 3
    exit 0
  }
}
@{ active = $false; method = 'none' } | ConvertTo-Json -Compress
`
	var res HotspotResult
	out, err := runPowerShell(ps)
	if err == nil && strings.TrimSpace(out) != "" {
		_ = json.Unmarshal([]byte(strings.TrimSpace(out)), &res)
	}
	if res.Active {
		res.GatewayIP = detectHotspotGatewayIP()
		return res
	}

	// Fallback check: netsh wlan show hostednetwork
	netshOut, err := exec.Command("netsh", "wlan", "show", "hostednetwork").CombinedOutput()
	if err == nil {
		txt := string(netshOut)
		if strings.Contains(txt, "Status                 : Started") || strings.Contains(txt, ": Started") {
			res.Active = true
			res.Method = "HostedNetwork"
			res.GatewayIP = detectHotspotGatewayIP()
			for _, line := range strings.Split(txt, "\n") {
				if strings.Contains(line, "SSID name") {
					if _, v, ok := strings.Cut(line, ":"); ok {
						res.SSID = strings.Trim(strings.TrimSpace(v), `"'`)
					}
				}
			}
		}
	}
	return res
}

// StartWindowsHotspot configures and enables Windows Mobile Hotspot (Win10/11) or HostedNetwork (Win7/8).
func StartWindowsHotspot(ssid, password string) (HotspotResult, error) {
	if strings.TrimSpace(ssid) == "" {
		ssid = "AirChat-WiFi"
	}
	if len(ssid) > 32 {
		ssid = ssid[:32]
	}
	// Windows Mobile Hotspot / HostedNetwork requires WPA2 password >= 8 chars.
	if len(password) < 8 {
		password = "airchat123"
	}
	if len(password) > 63 {
		password = password[:63]
	}

	ps := fmt.Sprintf(`
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$asTaskOp = ([System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation`+"`"+`1' })[0]
$asTaskAct = ([System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncAction' })[0]
function Await-Op($op, [Type]$t) {
  $m = $asTaskOp.MakeGenericMethod($t)
  $task = $m.Invoke($null, @($op))
  $task.Wait()
  return $task.Result
}
function Await-Act($act) {
  $task = $asTaskAct.Invoke($null, @($act))
  $task.Wait()
}
$null = [Windows.Networking.NetworkOperators.NetworkOperatorTetheringManager, Windows.Networking.NetworkOperators, ContentType=WindowsRuntime]
$null = [Windows.Networking.Connectivity.NetworkInformation, Windows.Networking.Connectivity, ContentType=WindowsRuntime]
$null = [Windows.Networking.NetworkOperators.NetworkOperatorTetheringOperationResult, Windows.Networking.NetworkOperators, ContentType=WindowsRuntime]
$null = [Windows.Networking.NetworkOperators.NetworkOperatorTetheringAccessPointConfiguration, Windows.Networking.NetworkOperators, ContentType=WindowsRuntime]

$profiles = New-Object System.Collections.Generic.List[object]
$inet = [Windows.Networking.Connectivity.NetworkInformation]::GetInternetConnectionProfile()
if ($inet) { $profiles.Add($inet) }
foreach ($p in [Windows.Networking.Connectivity.NetworkInformation]::GetConnectionProfiles()) {
  if (-not $inet -or $p.ProfileName -ne $inet.ProfileName) { $profiles.Add($p) }
}

$lastErr = 'No network profile available for Mobile Hotspot'
foreach ($p in $profiles) {
  try {
    $cap = [Windows.Networking.NetworkOperators.NetworkOperatorTetheringManager]::GetTetheringCapabilityFromConnectionProfile($p)
    if ($cap -ne 'Enabled') { continue }
    $mgr = [Windows.Networking.NetworkOperators.NetworkOperatorTetheringManager]::CreateFromConnectionProfile($p)
    if ($mgr.TetheringOperationalState -eq 'On') {
      $stopRes = Await-Op ($mgr.StopTetheringAsync()) ([Windows.Networking.NetworkOperators.NetworkOperatorTetheringOperationResult])
    }
    $cfg = $mgr.GetCurrentAccessPointConfiguration()
    $cfg.Ssid = %s
    $cfg.Passphrase = %s
    Await-Act ($mgr.ConfigureAccessPointAsync($cfg))
    try { Await-Act ($mgr.DisableNoConnectionsTimeoutAsync()) } catch {}
    $startRes = Await-Op ($mgr.StartTetheringAsync()) ([Windows.Networking.NetworkOperators.NetworkOperatorTetheringOperationResult])
    if ($startRes.Status -eq 'Success') {
      @{ active = $true; method = 'Mobile Hotspot'; ssid = $cfg.Ssid; password = $cfg.Passphrase } | ConvertTo-Json -Compress
      exit 0
    }
    $lastErr = "Mobile Hotspot status: $($startRes.Status) ($($startRes.AdditionalErrorMessage))"
  } catch {
    $lastErr = $_.Exception.Message
  }
}
@{ active = $false; method = 'Mobile Hotspot'; error = $lastErr } | ConvertTo-Json -Compress
`, psQuote(ssid), psQuote(password))

	var res HotspotResult
	out, err := runPowerShell(ps)
	if err == nil && strings.TrimSpace(out) != "" {
		_ = json.Unmarshal([]byte(strings.TrimSpace(out)), &res)
	} else if err != nil {
		res.Error = err.Error()
	}

	if res.Active {
		res.GatewayIP = detectHotspotGatewayIP()
		return res, nil
	}

	// Fallback: netsh wlan hostednetwork (for older Windows 7/8/10 drivers)
	drvOut, _ := exec.Command("netsh", "wlan", "show", "drivers").CombinedOutput()
	if strings.Contains(strings.ToLower(string(drvOut)), "hosted network supported  : yes") ||
		strings.Contains(strings.ToLower(string(drvOut)), "hosted network supported: yes") {
		_, errSet := exec.Command("netsh", "wlan", "set", "hostednetwork", "mode=allow", "ssid="+ssid, "key="+password).CombinedOutput()
		if errSet == nil {
			outStart, errStart := exec.Command("netsh", "wlan", "start", "hostednetwork").CombinedOutput()
			if errStart == nil {
				return HotspotResult{
					Active:    true,
					Method:    "HostedNetwork",
					SSID:      ssid,
					Password:  password,
					GatewayIP: detectHotspotGatewayIP(),
				}, nil
			}
			res.Error = strings.TrimSpace(string(outStart))
		}
	}

	if res.Error == "" {
		res.Error = "Could not start Windows Hotspot automatically"
	}
	return res, fmt.Errorf("%s", res.Error)
}

// StopWindowsHotspot turns off Windows Mobile Hotspot or HostedNetwork.
func StopWindowsHotspot() error {
	ps := `
$ErrorActionPreference = 'SilentlyContinue'
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$asTaskOp = ([System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object { $_.Name -eq 'AsTask' -and $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation` + "`" + `1' })[0]
$null = [Windows.Networking.NetworkOperators.NetworkOperatorTetheringManager, Windows.Networking.NetworkOperators, ContentType=WindowsRuntime]
$null = [Windows.Networking.Connectivity.NetworkInformation, Windows.Networking.Connectivity, ContentType=WindowsRuntime]
$null = [Windows.Networking.NetworkOperators.NetworkOperatorTetheringOperationResult, Windows.Networking.NetworkOperators, ContentType=WindowsRuntime]
$p = [Windows.Networking.Connectivity.NetworkInformation]::GetInternetConnectionProfile()
if (-not $p) { $p = ([Windows.Networking.Connectivity.NetworkInformation]::GetConnectionProfiles() | Select-Object -First 1) }
if ($p) {
  $mgr = [Windows.Networking.NetworkOperators.NetworkOperatorTetheringManager]::CreateFromConnectionProfile($p)
  if ($mgr -and $mgr.TetheringOperationalState -eq 'On') {
    $m = $asTaskOp.MakeGenericMethod([Windows.Networking.NetworkOperators.NetworkOperatorTetheringOperationResult])
    $task = $m.Invoke($null, @($mgr.StopTetheringAsync()))
    $task.Wait()
  }
}
`
	_, _ = runPowerShell(ps)
	_ = exec.Command("netsh", "wlan", "stop", "hostednetwork").Run()
	return nil
}

// EnsureWindowsFirewallRule allows inbound TCP traffic on port for local Wi-Fi chat.
func EnsureWindowsFirewallRule(port int, elevateIfNeeded bool) error {
	ruleName := fmt.Sprintf("AirChatOS-TCP-%d", port)
	check := exec.Command("netsh", "advfirewall", "firewall", "show", "rule", "name="+ruleName).Run()
	if check == nil {
		return nil
	}
	args := []string{
		"advfirewall", "firewall", "add", "rule",
		"name=" + ruleName,
		"dir=in", "action=allow", "protocol=TCP",
		fmt.Sprintf("localport=%d", port),
		"profile=any",
	}
	if IsWindowsAdmin() {
		out, err := exec.Command("netsh", args...).CombinedOutput()
		if err != nil {
			return fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	if !elevateIfNeeded {
		return fmt.Errorf("administrator rights required to add Windows Firewall rule for port %d", port)
	}
	argList := strings.Join(args, " ")
	ps := fmt.Sprintf(`Start-Process netsh -ArgumentList %s -Verb RunAs -Wait`, psQuote(argList))
	if _, err := runPowerShell(ps); err != nil {
		return err
	}
	return nil
}

// OpenWindowsBrowser launches the URL in the user's default browser.
func OpenWindowsBrowser(url string) {
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

// RestartAPWithConfig starts or updates Windows Wi-Fi Hotspot when triggered from admin API.
func RestartAPWithConfig(ssid, password string, _ int) error {
	_, err := StartWindowsHotspot(ssid, password)
	return err
}

// RestartAP is kept for cross-platform parity.
func RestartAP() error {
	return fmt.Errorf("use StartWindowsHotspot on Windows")
}

// PowerAction is not used to power off a Windows host remotely.
func PowerAction(_ string) error {
	return fmt.Errorf("power control only available on AirChatOS Linux")
}

func detectHotspotGatewayIP() string {
	for _, ip := range LocalIPv4Addresses() {
		if ip == "192.168.137.1" {
			return ip
		}
	}
	return PreferredWindowsIP()
}

func runPowerShell(script string) (string, error) {
	psExe := "powershell.exe"
	if sysRoot := os.Getenv("SystemRoot"); sysRoot != "" {
		cand := filepath.Join(sysRoot, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
		if _, err := os.Stat(cand); err == nil {
			psExe = cand
		}
	}
	cmd := exec.Command(psExe, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-Command", script)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func psQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}
