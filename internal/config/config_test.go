package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFileOverridesAndClamping(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "airchat.conf")
	content := "# sample\n" +
		"SSID=\"TestNet\"\n" +
		"WIFI_PASSWORD=secret\n" +
		"CHANNEL=99\n" +
		"MAX_MESSAGES_ROOM=10\n" +
		"MAX_MEDIA_TOTAL_MB=5\n" +
		"MAX_UPLOAD_MB=50\n" +
		"ALLOW_FILE_UPLOADS=no\n" +
		"COUNTRY_CODE=ir\n" +
		"DEFAULT_LANG=en\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg := Load(path)

	if cfg.SSID != "TestNet" {
		t.Errorf("SSID = %q, want TestNet", cfg.SSID)
	}
	if cfg.WiFiPassword != "secret" {
		t.Errorf("WiFiPassword = %q, want secret", cfg.WiFiPassword)
	}
	if cfg.CountryCode != "IR" {
		t.Errorf("CountryCode = %q, want IR", cfg.CountryCode)
	}
	if cfg.DefaultLang != "en" {
		t.Errorf("DefaultLang = %q, want en", cfg.DefaultLang)
	}
	if cfg.AllowFileUploads {
		t.Error("AllowFileUploads = true, want false")
	}
	if cfg.Channel != 6 {
		t.Errorf("Channel = %d, want clamped default 6", cfg.Channel)
	}
	if cfg.MaxMessagesRoom != 50 {
		t.Errorf("MaxMessagesRoom = %d, want minimum 50", cfg.MaxMessagesRoom)
	}
	if cfg.MaxUploadMB != cfg.MaxMediaTotalMB {
		t.Errorf("MaxUploadMB = %d, want clamped to MaxMediaTotalMB %d", cfg.MaxUploadMB, cfg.MaxMediaTotalMB)
	}
	if len(cfg.AdminPIN) != 6 {
		t.Errorf("AdminPIN length = %d, want generated 6 digits", len(cfg.AdminPIN))
	}
	for _, r := range cfg.AdminPIN {
		if r < '0' || r > '9' {
			t.Errorf("AdminPIN contains non-digit %q", r)
		}
	}
}

func TestSaveThenLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "airchat.conf")

	cfg := Default()
	cfg.SSID = "AirChat-Test"
	cfg.WiFiPassword = "pass word"
	cfg.Channel = 11
	cfg.AdminPIN = "123456"
	cfg.MaxUploadMB = 4
	cfg.AllowCustomRooms = false

	if err := Save(cfg, path); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("saved file missing: %v", err)
	}

	loaded := Load(path)
	if loaded.SSID != cfg.SSID {
		t.Errorf("SSID = %q, want %q", loaded.SSID, cfg.SSID)
	}
	if loaded.WiFiPassword != cfg.WiFiPassword {
		t.Errorf("WiFiPassword = %q, want %q", loaded.WiFiPassword, cfg.WiFiPassword)
	}
	if loaded.Channel != cfg.Channel {
		t.Errorf("Channel = %d, want %d", loaded.Channel, cfg.Channel)
	}
	if loaded.AdminPIN != cfg.AdminPIN {
		t.Errorf("AdminPIN = %q, want %q", loaded.AdminPIN, cfg.AdminPIN)
	}
	if loaded.AllowCustomRooms {
		t.Error("AllowCustomRooms = true, want false")
	}
}
