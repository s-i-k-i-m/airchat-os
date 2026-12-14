package netinfo

import (
	"strings"
	"testing"
)

func TestEncodeQRVersionsAndPatterns(t *testing.T) {
	payloads := []string{
		"http://10.42.0.1",                              // V1
		"WIFI:T:nopass;S:AirChat-WiFi;;",                // V2
		"WIFI:T:WPA;S:AirChat-Local;P:SuperSecret123;;", // V3
		strings.Repeat("A", 75),                         // V4
		strings.Repeat("B", 104),                        // V5
		strings.Repeat("C", 130),                        // V6 (2 blocks)
	}

	for idx, p := range payloads {
		qr, err := EncodeQR(p)
		if err != nil {
			t.Fatalf("case %d EncodeQR(%d bytes): %v", idx, len(p), err)
		}
		expectedVer := idx + 1
		if qr.Version != expectedVer {
			t.Fatalf("case %d: got version %d, want %d", idx, qr.Version, expectedVer)
		}
		// Verify top-left finder pattern center 3x3 is solid dark and ring is dark
		for r := 2; r <= 4; r++ {
			for c := 2; c <= 4; c++ {
				if !qr.Modules[r][c] {
					t.Fatalf("v%d finder center missing at (%d,%d)", qr.Version, r, c)
				}
			}
		}
		// Dark module always true at (size-8, 8)
		if !qr.Modules[qr.Size-8][8] {
			t.Fatalf("v%d missing fixed dark module", qr.Version)
		}

		// Verify Format Info Copy 1 (top-left) matches Copy 2 (bottom-left + top-right) bit-for-bit.
		n := qr.Size
		tlCols := []int{0, 1, 2, 3, 4, 5, 7, 8}
		for i, c := range tlCols {
			if qr.Modules[8][c] != qr.Modules[8][n-1-i] {
				t.Fatalf("v%d format copy mismatch at bit %d", qr.Version, i)
			}
		}
		tlRows := []int{7, 5, 4, 3, 2, 1, 0}
		for i, r := range tlRows {
			if qr.Modules[r][8] != qr.Modules[n-7+i][8] {
				t.Fatalf("v%d format copy mismatch at bit %d", qr.Version, 8+i)
			}
		}

		term := qr.RenderTerminal()
		if !strings.Contains(term, "\x1b[47;30m") {
			t.Fatalf("expected ANSI terminal QR styling")
		}
		svg := qr.RenderSVG(4)
		if !strings.HasPrefix(svg, "<svg ") || !strings.Contains(svg, "</svg>") {
			t.Fatalf("invalid SVG output")
		}
	}

	if _, err := EncodeQR(strings.Repeat("X", 140)); err == nil {
		t.Fatalf("expected error for >134 byte payload")
	}
}

func TestWiFiQRPayloadEscaping(t *testing.T) {
	if got := WiFiQRPayload("AirChat;1", ""); got != `WIFI:T:nopass;S:AirChat\;1;;` {
		t.Fatalf("unexpected open wifi QR: %q", got)
	}
	if got := WiFiQRPayload("My:Net", `pa\ss`); got != `WIFI:T:WPA;S:My\:Net;P:pa\\ss;;` {
		t.Fatalf("unexpected wpa wifi QR: %q", got)
	}
}
