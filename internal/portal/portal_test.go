package portal

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCaptiveProbeDetection(t *testing.T) {
	cases := []struct {
		host string
		path string
		want bool
	}{
		{"connectivitycheck.gstatic.com", "/generate_204", true},
		{"captive.apple.com", "/hotspot-detect.html", true},
		{"www.msftconnecttest.com", "/connecttest.txt", true},
		{"detectportal.firefox.com", "/canonical.html", true},
		{"example.com", "/", true},
		{"10.42.0.1", "/", false},
		{"chat.local", "/ws", false},
		{"10.42.0.1", "/api/state", false},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, "http://"+tc.host+tc.path, nil)
		got := IsCaptiveProbe(req, "10.42.0.1")
		if got != tc.want {
			t.Errorf("IsCaptiveProbe(%s%s) = %v, want %v", tc.host, tc.path, got, tc.want)
		}
	}

	// Ensure gatewayIP with port (e.g. Windows preview/hotspot :8080) does not redirect-loop.
	reqPort := httptest.NewRequest(http.MethodGet, "http://192.168.137.1:8080/", nil)
	if IsCaptiveProbe(reqPort, "192.168.137.1:8080") {
		t.Fatalf("expected no redirect loop when host matches gatewayIP:port")
	}
}

func TestCaptivePortalResponses(t *testing.T) {
	// Android probe -> 302 redirect
	req := httptest.NewRequest(http.MethodGet, "http://connectivitycheck.gstatic.com/generate_204", nil)
	rec := httptest.NewRecorder()
	HandleCaptiveProbe(rec, req, "http://10.42.0.1/")
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "http://10.42.0.1/" {
		t.Fatalf("unexpected android probe response: code=%d loc=%q", rec.Code, rec.Header().Get("Location"))
	}

	// Apple probe -> 200 without Success title
	reqApple := httptest.NewRequest(http.MethodGet, "http://captive.apple.com/hotspot-detect.html", nil)
	recApple := httptest.NewRecorder()
	HandleCaptiveProbe(recApple, reqApple, "http://10.42.0.1/")
	if recApple.Code != http.StatusOK || strings.Contains(recApple.Body.String(), "<TITLE>Success</TITLE>") {
		t.Fatalf("unexpected apple probe response: code=%d body=%q", recApple.Code, recApple.Body.String())
	}

	// RFC 8908 JSON
	recAPI := httptest.NewRecorder()
	HandleRFC8908(recAPI, req, "http://10.42.0.1/")
	var payload map[string]any
	if err := json.Unmarshal(recAPI.Body.Bytes(), &payload); err != nil {
		t.Fatalf("rfc8908 json: %v", err)
	}
	if payload["captive"] != true || payload["user-portal-url"] != "http://10.42.0.1/" {
		t.Fatalf("unexpected rfc8908 payload: %+v", payload)
	}
}
