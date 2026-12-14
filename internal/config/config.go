package config

import (
	"bufio"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config defines runtime configuration for AirChatOS services.
type Config struct {
	ListenAddr       string `json:"listen_addr"`
	HTTPSAddr        string `json:"https_addr"`
	HTTPSPort        int    `json:"https_port"`
	SSID             string `json:"ssid"`
	WiFiPassword     string `json:"wifi_password"`
	Channel          int    `json:"channel"`
	CountryCode      string `json:"country_code"`
	Interface        string `json:"interface"`
	GatewayIP        string `json:"gateway_ip"`
	AdminPIN         string `json:"admin_pin"`
	DataDir          string `json:"data_dir"`
	ConfigPath       string `json:"config_path"`
	LeasesPath       string `json:"leases_path"`
	StatePath        string `json:"state_path"`
	MaxMessagesRoom  int    `json:"max_messages_room"`
	MaxMediaTotalMB  int    `json:"max_media_total_mb"`
	MaxUploadMB      int    `json:"max_upload_mb"`
	AllowFileUploads bool   `json:"allow_file_uploads"`
	AllowCustomRooms bool   `json:"allow_custom_rooms"`
	DefaultLang      string `json:"default_lang"`
}

// Default returns safe defaults optimized for old laptops with limited RAM.
func Default() Config {
	return Config{
		ListenAddr:       ":80",
		HTTPSAddr:        ":443",
		HTTPSPort:        443,
		SSID:             "AirChat-WiFi",
		WiFiPassword:     "airchat123",
		Channel:          6,
		CountryCode:      "US",
		Interface:        "auto",
		GatewayIP:        "10.42.0.1",
		AdminPIN:         "",
		DataDir:          "/var/lib/airchat",
		ConfigPath:       "/etc/airchat/airchat.conf",
		LeasesPath:       "/var/lib/misc/dnsmasq.leases",
		StatePath:        "/run/airchat/state.json",
		MaxMessagesRoom:  400,
		MaxMediaTotalMB:  48,
		MaxUploadMB:      8,
		AllowFileUploads: true,
		AllowCustomRooms: true,
		DefaultLang:      "fa",
	}
}

// Load reads configuration from file (key=value) and environment overrides.
func Load(path string) Config {
	cfg := Default()
	if path != "" {
		cfg.ConfigPath = path
	}

	if envPath := os.Getenv("AIRCHAT_CONFIG"); envPath != "" {
		cfg.ConfigPath = envPath
	}

	if f, err := os.Open(cfg.ConfigPath); err == nil {
		defer f.Close()
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			k = strings.TrimSpace(k)
			v = strings.TrimSpace(v)
			v = strings.Trim(v, `"'`)
			applyKV(&cfg, k, v)
		}
	}

	// Environment variables override file values.
	envKeys := []string{
		"AIRCHAT_LISTEN",
		"AIRCHAT_HTTPS",
		"AIRCHAT_SSID",
		"AIRCHAT_WIFI_PASSWORD",
		"AIRCHAT_CHANNEL",
		"AIRCHAT_COUNTRY",
		"AIRCHAT_INTERFACE",
		"AIRCHAT_GATEWAY_IP",
		"AIRCHAT_ADMIN_PIN",
		"AIRCHAT_DATA_DIR",
		"AIRCHAT_LEASES_PATH",
		"AIRCHAT_STATE_PATH",
		"AIRCHAT_MAX_MESSAGES",
		"AIRCHAT_MAX_MEDIA_MB",
		"AIRCHAT_MAX_UPLOAD_MB",
		"AIRCHAT_ALLOW_UPLOADS",
		"AIRCHAT_ALLOW_ROOMS",
		"AIRCHAT_DEFAULT_LANG",
	}
	for _, ek := range envKeys {
		if val, ok := os.LookupEnv(ek); ok {
			applyKV(&cfg, ek, val)
		}
	}

	if cfg.AdminPIN == "" {
		cfg.AdminPIN = GeneratePIN(6)
	}
	if cfg.Channel < 1 || cfg.Channel > 13 {
		cfg.Channel = 6
	}
	if cfg.MaxMessagesRoom < 50 {
		cfg.MaxMessagesRoom = 50
	}
	if cfg.MaxMediaTotalMB < 4 {
		cfg.MaxMediaTotalMB = 4
	}
	if cfg.MaxUploadMB < 1 {
		cfg.MaxUploadMB = 1
	}
	if cfg.MaxUploadMB > cfg.MaxMediaTotalMB {
		cfg.MaxUploadMB = cfg.MaxMediaTotalMB
	}
	return cfg
}

func applyKV(cfg *Config, key, val string) {
	switch strings.ToUpper(key) {
	case "LISTEN_ADDR", "AIRCHAT_LISTEN":
		if val != "" {
			cfg.ListenAddr = val
		}
	case "HTTPS_ADDR", "AIRCHAT_HTTPS":
		if val != "" {
			cfg.HTTPSAddr = val
		}
	case "SSID", "AIRCHAT_SSID":
		if val != "" {
			cfg.SSID = truncateUTF8(val, 32)
		}
	case "WIFI_PASSWORD", "AIRCHAT_WIFI_PASSWORD":
		cfg.WiFiPassword = val
	case "CHANNEL", "AIRCHAT_CHANNEL":
		if n, err := strconv.Atoi(val); err == nil {
			cfg.Channel = n
		}
	case "COUNTRY_CODE", "AIRCHAT_COUNTRY":
		if len(val) == 2 {
			cfg.CountryCode = strings.ToUpper(val)
		}
	case "INTERFACE", "AIRCHAT_INTERFACE":
		if val != "" {
			cfg.Interface = val
		}
	case "GATEWAY_IP", "AIRCHAT_GATEWAY_IP":
		if val != "" {
			cfg.GatewayIP = val
		}
	case "ADMIN_PIN", "AIRCHAT_ADMIN_PIN":
		cfg.AdminPIN = val
	case "DATA_DIR", "AIRCHAT_DATA_DIR":
		if val != "" {
			cfg.DataDir = val
		}
	case "LEASES_PATH", "AIRCHAT_LEASES_PATH":
		if val != "" {
			cfg.LeasesPath = val
		}
	case "STATE_PATH", "AIRCHAT_STATE_PATH":
		if val != "" {
			cfg.StatePath = val
		}
	case "MAX_MESSAGES_ROOM", "AIRCHAT_MAX_MESSAGES":
		if n, err := strconv.Atoi(val); err == nil {
			cfg.MaxMessagesRoom = n
		}
	case "MAX_MEDIA_TOTAL_MB", "AIRCHAT_MAX_MEDIA_MB":
		if n, err := strconv.Atoi(val); err == nil {
			cfg.MaxMediaTotalMB = n
		}
	case "MAX_UPLOAD_MB", "AIRCHAT_MAX_UPLOAD_MB":
		if n, err := strconv.Atoi(val); err == nil {
			cfg.MaxUploadMB = n
		}
	case "ALLOW_FILE_UPLOADS", "AIRCHAT_ALLOW_UPLOADS":
		cfg.AllowFileUploads = parseBool(val, cfg.AllowFileUploads)
	case "ALLOW_CUSTOM_ROOMS", "AIRCHAT_ALLOW_ROOMS":
		cfg.AllowCustomRooms = parseBool(val, cfg.AllowCustomRooms)
	case "DEFAULT_LANG", "AIRCHAT_DEFAULT_LANG":
		if val == "fa" || val == "en" {
			cfg.DefaultLang = val
		}
	}
}

func parseBool(v string, fallback bool) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func truncateUTF8(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return s
	}
	b := []byte(s)[:maxBytes]
	for len(b) > 0 && (b[len(b)-1]&0xC0) == 0x80 {
		b = b[:len(b)-1]
	}
	if len(b) > 0 && (b[len(b)-1]&0x80) != 0 {
		// Trim potentially incomplete leading UTF-8 byte sequence safely.
		for i := len(b) - 1; i >= 0; i-- {
			if (b[i] & 0xC0) != 0x80 {
				// Check expected length of rune starting at b[i]
				rLen := 1
				if b[i]&0xE0 == 0xC0 {
					rLen = 2
				} else if b[i]&0xF0 == 0xE0 {
					rLen = 3
				} else if b[i]&0xF8 == 0xF0 {
					rLen = 4
				}
				if i+rLen > len(b) {
					b = b[:i]
				}
				break
			}
		}
	}
	return string(b)
}

// Save writes the configuration to ConfigPath (or explicit path) in shell-safe key=value format.
func Save(cfg Config, path string) error {
	target := cfg.ConfigPath
	if path != "" {
		target = path
	}
	if target == "" {
		return fmt.Errorf("empty config path")
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}

	content := fmt.Sprintf(`# AirChatOS Configuration (shell-compatible key=value)
LISTEN_ADDR=%q
SSID=%q
WIFI_PASSWORD=%q
CHANNEL=%d
COUNTRY_CODE=%q
INTERFACE=%q
GATEWAY_IP=%q
ADMIN_PIN=%q
DATA_DIR=%q
MAX_MESSAGES_ROOM=%d
MAX_MEDIA_TOTAL_MB=%d
MAX_UPLOAD_MB=%d
ALLOW_FILE_UPLOADS=%t
ALLOW_CUSTOM_ROOMS=%t
DEFAULT_LANG=%q
`,
		cfg.ListenAddr,
		cfg.SSID,
		cfg.WiFiPassword,
		cfg.Channel,
		cfg.CountryCode,
		cfg.Interface,
		cfg.GatewayIP,
		cfg.AdminPIN,
		cfg.DataDir,
		cfg.MaxMessagesRoom,
		cfg.MaxMediaTotalMB,
		cfg.MaxUploadMB,
		cfg.AllowFileUploads,
		cfg.AllowCustomRooms,
		cfg.DefaultLang,
	)

	tmp := target + ".tmp"
	if err := os.WriteFile(tmp, []byte(content), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, target)
}

// GeneratePIN generates a cryptographically random numeric PIN.
func GeneratePIN(digits int) string {
	if digits <= 0 {
		digits = 6
	}
	buf := make([]byte, digits)
	_, _ = rand.Read(buf)
	out := make([]byte, digits)
	for i, b := range buf {
		out[i] = '0' + (b % 10)
	}
	return string(out)
}
