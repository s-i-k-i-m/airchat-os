package portal

import (
	"encoding/json"
	"net/http"
	"strings"
)

// IsCaptiveProbe returns true if the request matches an OS/browser captive portal probe.
func IsCaptiveProbe(r *http.Request, gatewayIP string) bool {
	p := strings.ToLower(r.URL.Path)
	host := strings.ToLower(strings.Split(r.Host, ":")[0])

	switch p {
	case "/generate_204",
		"/gen_204",
		"/hotspot-detect.html",
		"/library/test/success.html",
		"/connecttest.txt",
		"/ncsi.txt",
		"/redirect",
		"/canonical.html",
		"/success.txt",
		"/mobile/status.php",
		"/check_network_status.txt",
		"/kindle-wifi/wifistub.html":
		return true
	}

	// Any external hostname (from wildcard DNS hijack) that isn't our gateway/local domain
	// requesting root or unknown paths should also trigger portal redirect.
	gwHost := strings.ToLower(strings.Split(gatewayIP, ":")[0])
	if host != "" &&
		host != gwHost &&
		host != "localhost" &&
		host != "127.0.0.1" &&
		host != "chat.local" &&
		host != "airchat.local" &&
		!strings.HasPrefix(p, "/api/") &&
		!strings.HasPrefix(p, "/ws") &&
		!strings.HasPrefix(p, "/media/") &&
		!strings.HasPrefix(p, "/assets/") &&
		!strings.HasPrefix(p, "/.well-known/") {
		return true
	}
	return false
}

// HandleCaptiveProbe serves OS-appropriate captive portal responses so phones/laptops
// automatically display the "Sign in to Wi-Fi network" popup pointing directly to AirChat.
func HandleCaptiveProbe(w http.ResponseWriter, r *http.Request, portalURL string) {
	p := strings.ToLower(r.URL.Path)
	w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	w.Header().Set("Pragma", "no-cache")

	// Apple CNA specifically parses HTML and avoids popup only if <TITLE>Success</TITLE> is present.
	// Returning a clean redirect/portal launch HTML without "Success" immediately pops open CNA.
	if p == "/hotspot-detect.html" || p == "/library/test/success.html" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`<!DOCTYPE html>
<html lang="fa"><head><meta charset="utf-8"><meta http-equiv="refresh" content="0; url=` + portalURL + `"><title>AirChat Wi-Fi Portal</title></head>
<body style="font-family:sans-serif;text-align:center;padding:2rem;">
<h2>AirChat Wi-Fi</h2>
<p><a href="` + portalURL + `">ورود به چت محلی / Open Local Chat</a></p>
<script>location.replace(` + quoteJS(portalURL) + `);</script>
</body></html>`))
		return
	}

	// Android, Windows, Firefox, and hijacked domains: 302 redirect straight to portalURL.
	http.Redirect(w, r, portalURL, http.StatusFound)
}

// HandleRFC8908 serves the modern Captive Portal API JSON (RFC 8908) advertised via DHCP option 114.
func HandleRFC8908(w http.ResponseWriter, _ *http.Request, portalURL string) {
	w.Header().Set("Content-Type", "application/captive+json")
	w.Header().Set("Cache-Control", "private, max-age=0")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"captive":         true,
		"user-portal-url": portalURL,
	})
}

func quoteJS(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
