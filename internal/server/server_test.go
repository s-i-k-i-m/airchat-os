package server

import (
	"airchatos/internal/config"
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestEndToEndHTTPPortalUploadAndAdmin(t *testing.T) {
	dir := t.TempDir()
	cfg := config.Default()
	cfg.AdminPIN = "123456"
	cfg.DataDir = dir
	cfg.ConfigPath = filepath.Join(dir, "airchat.conf")
	cfg.GatewayIP = "10.42.0.1"

	srv, err := New(cfg)
	if err != nil {
		t.Fatalf("new server: %v", err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()

	// 1. Captive Portal probe interception
	clientNoRedirect := &http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	reqProbe, _ := http.NewRequest(http.MethodGet, ts.URL+"/generate_204", nil)
	reqProbe.Host = "connectivitycheck.gstatic.com"
	respProbe, err := clientNoRedirect.Do(reqProbe)
	if err != nil {
		t.Fatalf("probe request: %v", err)
	}
	_ = respProbe.Body.Close()
	if respProbe.StatusCode != http.StatusFound || respProbe.Header.Get("Location") != "http://10.42.0.1/" {
		t.Fatalf("expected 302 captive redirect, got %d loc=%q", respProbe.StatusCode, respProbe.Header.Get("Location"))
	}

	// 2. Serve web frontend
	respHome, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatalf("get /: %v", err)
	}
	homeBytes, _ := io.ReadAll(respHome.Body)
	_ = respHome.Body.Close()
	if respHome.StatusCode != 200 || !strings.Contains(string(homeBytes), "AirChatOS") {
		t.Fatalf("unexpected home page: status=%d", respHome.StatusCode)
	}

	// 3. Send message over HTTP fallback
	sendBody := `{"client_id":"u1","sender":"فرهاد","room":"general","text":"سلام تست!"}`
	respSend, err := http.Post(ts.URL+"/api/send", "application/json", strings.NewReader(sendBody))
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	_ = respSend.Body.Close()
	if respSend.StatusCode != 200 {
		t.Fatalf("send status=%d", respSend.StatusCode)
	}

	// 4. Upload file attachment from another user and download it back
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, _ := mw.CreateFormFile("file", "note.txt")
	_, _ = fw.Write([]byte("hello local wifi"))
	_ = mw.WriteField("client_id", "u2")
	_ = mw.WriteField("sender", "سارا")
	_ = mw.WriteField("room", "general")
	_ = mw.Close()

	respUp, err := http.Post(ts.URL+"/api/upload", mw.FormDataContentType(), &buf)
	if err != nil {
		t.Fatalf("upload: %v", err)
	}
	upBody, _ := io.ReadAll(respUp.Body)
	_ = respUp.Body.Close()
	if respUp.StatusCode != http.StatusOK {
		t.Fatalf("upload failed: status=%d body=%s", respUp.StatusCode, string(upBody))
	}
	var upMsg struct {
		Media struct {
			URL string `json:"url"`
		} `json:"media"`
	}
	_ = json.Unmarshal(upBody, &upMsg)
	if upMsg.Media.URL == "" {
		t.Fatalf("expected media url from upload, got %s", string(upBody))
	}

	respDl, err := http.Get(ts.URL + upMsg.Media.URL)
	if err != nil {
		t.Fatalf("download: %v", err)
	}
	dlBytes, _ := io.ReadAll(respDl.Body)
	_ = respDl.Body.Close()
	if string(dlBytes) != "hello local wifi" {
		t.Fatalf("downloaded file mismatch: %q", string(dlBytes))
	}

	// 5. Wi-Fi QR endpoint
	respQR, err := http.Get(ts.URL + "/api/wifi-qr")
	if err != nil {
		t.Fatalf("qr: %v", err)
	}
	var qrResp struct {
		SVG string `json:"svg"`
	}
	_ = json.NewDecoder(respQR.Body).Decode(&qrResp)
	_ = respQR.Body.Close()
	if !strings.Contains(qrResp.SVG, "<svg ") {
		t.Fatalf("expected SVG QR code")
	}

	// 6. Admin PIN authorization
	reqUnauth, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/admin/status", nil)
	respUnauth, _ := http.DefaultClient.Do(reqUnauth)
	_ = respUnauth.Body.Close()
	if respUnauth.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without pin, got %d", respUnauth.StatusCode)
	}

	reqAuth, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/admin/status", nil)
	reqAuth.Header.Set("X-Admin-PIN", "123456")
	respAuth, _ := http.DefaultClient.Do(reqAuth)
	var adm map[string]any
	_ = json.NewDecoder(respAuth.Body).Decode(&adm)
	_ = respAuth.Body.Close()
	if respAuth.StatusCode != http.StatusOK || adm["total_messages"] != float64(2) {
		t.Fatalf("unexpected admin status: code=%d body=%+v", respAuth.StatusCode, adm)
	}

	// 7. CA cert and HTTPS info + HTTP signal polling relay
	srv.SetCAPEM([]byte("-----BEGIN CERTIFICATE-----\nTEST\n-----END CERTIFICATE-----\n"))
	respCA, err := http.Get(ts.URL + "/api/ca.crt")
	if err != nil || respCA.StatusCode != http.StatusOK {
		t.Fatalf("ca.crt failed: err=%v status=%v", err, respCA)
	}
	_ = respCA.Body.Close()

	// Register HTTP polling peer 'callee' then send signal from 'caller'
	_, _ = http.Get(ts.URL + "/api/events?cid=callee&nick=Callee&room=general")
	sigBody := `{"type":"call_offer","client_id":"caller","sender":"Caller","target_id":"callee","call_mode":"audio","payload":{"sdp":"test"}}`
	respSig, err := http.Post(ts.URL+"/api/signal", "application/json", strings.NewReader(sigBody))
	if err != nil || respSig.StatusCode != http.StatusOK {
		t.Fatalf("signal failed: err=%v status=%v", err, respSig)
	}
	_ = respSig.Body.Close()

	respPoll, err := http.Get(ts.URL + "/api/events?cid=callee&nick=Callee&room=general")
	if err != nil {
		t.Fatalf("poll: %v", err)
	}
	var pollData struct {
		Signals []struct {
			Type     string `json:"type"`
			SenderID string `json:"sender_id"`
			CallMode string `json:"call_mode"`
		} `json:"signals"`
	}
	_ = json.NewDecoder(respPoll.Body).Decode(&pollData)
	_ = respPoll.Body.Close()
	if len(pollData.Signals) != 1 || pollData.Signals[0].Type != "call_offer" || pollData.Signals[0].SenderID != "caller" {
		t.Fatalf("expected queued call_offer for HTTP polling peer, got %+v", pollData.Signals)
	}
}
