//go:build windows

package netinfo

import "testing"

func TestWindowsNetworkHelpers(t *testing.T) {
	// Ensure ReadSystemStatus works cleanly on Windows and populates memory & uptime.
	st := ReadSystemStatus("", "", "AirChat-Win", "secret123", 6, "")
	if st.OS != "windows" {
		t.Fatalf("expected OS=windows, got %q", st.OS)
	}
	if st.MemTotalMB <= 0 {
		t.Fatalf("expected positive MemTotalMB on Windows, got %d", st.MemTotalMB)
	}
	if st.Uptime == "" {
		t.Fatalf("expected non-empty Windows uptime")
	}
	if ip := PreferredWindowsIP(); ip == "" {
		t.Fatalf("expected non-empty PreferredWindowsIP")
	}
}
