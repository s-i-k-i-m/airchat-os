package server

import (
	"airchatos/internal/chat"
	"airchatos/internal/config"
	"airchatos/internal/netinfo"
	"airchatos/internal/portal"
	"airchatos/internal/web"
	"airchatos/internal/ws"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Server wires together the HTTP API, WebSocket hub, media store, and captive portal.
type Server struct {
	mu    sync.RWMutex
	cfg   config.Config
	hub   *chat.Hub
	media *chat.MediaStore
	mux   *http.ServeMux
	subFS fs.FS
	caPEM []byte
}

// New constructs an initialized AirChatOS HTTP/WebSocket server.
func New(cfg config.Config) (*Server, error) {
	subFS, err := fs.Sub(web.StaticFS, "static")
	if err != nil {
		return nil, err
	}

	s := &Server{
		cfg:   cfg,
		hub:   chat.NewHub(cfg.MaxMessagesRoom, cfg.AllowCustomRooms, cfg.DataDir),
		media: chat.NewMediaStore(cfg.MaxMediaTotalMB, cfg.MaxUploadMB, cfg.DataDir),
		mux:   http.NewServeMux(),
		subFS: subFS,
	}
	s.registerRoutes()
	return s, nil
}

// Hub returns the underlying chat hub.
func (s *Server) Hub() *chat.Hub {
	return s.hub
}

// Media returns the underlying media store.
func (s *Server) Media() *chat.MediaStore {
	return s.media
}

// Config returns a copy of current configuration.
func (s *Server) Config() config.Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

// SetCAPEM stores the local Root CA PEM so clients can download it from /api/ca.crt.
func (s *Server) SetCAPEM(pemBytes []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.caPEM = append([]byte(nil), pemBytes...)
}

func (s *Server) registerRoutes() {
	s.mux.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(s.subFS))))
	s.mux.HandleFunc("/.well-known/captive-portal", s.handleRFC8908)
	s.mux.HandleFunc("/ws", s.handleWS)
	s.mux.HandleFunc("/api/info", s.handleInfo)
	s.mux.HandleFunc("/api/ca.crt", s.handleCACert)
	s.mux.HandleFunc("/api/snapshot", s.handleSnapshot)
	s.mux.HandleFunc("/api/events", s.handleEventsPoll)
	s.mux.HandleFunc("/api/presence", s.handlePresence)
	s.mux.HandleFunc("/api/send", s.handleSendHTTP)
	s.mux.HandleFunc("/api/signal", s.handleSignalHTTP)
	s.mux.HandleFunc("/api/react", s.handleReactHTTP)
	s.mux.HandleFunc("/api/rooms", s.handleCreateRoom)
	s.mux.HandleFunc("/api/upload", s.handleUpload)
	s.mux.HandleFunc("/api/wifi-qr", s.handleWiFiQR)
	s.mux.HandleFunc("/media/", s.handleMediaDownload)

	s.mux.HandleFunc("/api/admin/status", s.requireAdmin(s.handleAdminStatus))
	s.mux.HandleFunc("/api/admin/ban", s.requireAdmin(s.handleAdminBan))
	s.mux.HandleFunc("/api/admin/unban", s.requireAdmin(s.handleAdminUnban))
	s.mux.HandleFunc("/api/admin/clear", s.requireAdmin(s.handleAdminClear))
	s.mux.HandleFunc("/api/admin/wifi", s.requireAdmin(s.handleAdminWiFi))

	s.mux.HandleFunc("/", s.handleRootOrPortal)
}

// ServeHTTP intercepts OS captive portal probes and delegates all normal routes.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	cfg := s.Config()
	if portal.IsCaptiveProbe(r, cfg.GatewayIP) {
		portal.HandleCaptiveProbe(w, r, "http://"+cfg.GatewayIP+"/")
		return
	}
	s.mux.ServeHTTP(w, r)
}

func (s *Server) handleRFC8908(w http.ResponseWriter, r *http.Request) {
	cfg := s.Config()
	portal.HandleRFC8908(w, r, "http://"+cfg.GatewayIP+"/")
}

func (s *Server) handleRootOrPortal(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" && r.URL.Path != "/portal" {
		cfg := s.Config()
		target := "http://" + cfg.GatewayIP + "/"
		if r.TLS != nil && cfg.HTTPSPort > 0 {
			host := strings.Split(cfg.GatewayIP, ":")[0]
			if cfg.HTTPSPort == 443 {
				target = "https://" + host + "/"
			} else {
				target = fmt.Sprintf("https://%s:%d/", host, cfg.HTTPSPort)
			}
		}
		http.Redirect(w, r, target, http.StatusFound)
		return
	}
	data, err := fs.ReadFile(s.subFS, "index.html")
	if err != nil {
		http.Error(w, "index missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func (s *Server) handleInfo(w http.ResponseWriter, _ *http.Request) {
	cfg := s.Config()
	writeJSON(w, http.StatusOK, map[string]any{
		"ssid":               cfg.SSID,
		"has_password":       cfg.WiFiPassword != "",
		"gateway_ip":         cfg.GatewayIP,
		"https_port":         cfg.HTTPSPort,
		"allow_file_uploads": cfg.AllowFileUploads,
		"allow_custom_rooms": cfg.AllowCustomRooms,
		"max_upload_mb":      cfg.MaxUploadMB,
		"default_lang":       cfg.DefaultLang,
	})
}

func (s *Server) handleCACert(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	pemBytes := s.caPEM
	s.mu.RUnlock()
	if len(pemBytes) == 0 {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/x-x509-ca-cert")
	w.Header().Set("Content-Disposition", `attachment; filename="AirChatOS-CA.crt"`)
	_, _ = w.Write(pemBytes)
}

func (s *Server) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	roomID := r.URL.Query().Get("room")
	if roomID == "" {
		roomID = "general"
	}
	room, msgs, rooms, users, seq := s.hub.Snapshot(roomID, 0)
	writeJSON(w, http.StatusOK, map[string]any{
		"room":     room,
		"messages": msgs,
		"rooms":    rooms,
		"users":    users,
		"seq":      seq,
	})
}

func (s *Server) handleEventsPoll(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	if s.hub.IsBanned(ip) {
		http.Error(w, "banned", http.StatusForbidden)
		return
	}
	q := r.URL.Query()
	room := q.Get("room")
	if room == "" {
		room = "general"
	}
	cid := q.Get("cid")
	if cid != "" {
		_ = s.hub.SetPresence(cid, q.Get("nick"), q.Get("color"), room, ip)
	}
	var since int64
	if raw := q.Get("since"); raw != "" {
		for _, ch := range raw {
			if ch >= '0' && ch <= '9' {
				since = since*10 + int64(ch-'0')
			}
		}
	}
	msgs, rooms, users, seq := s.hub.EventsSince(room, since)
	signals := s.hub.DrainSignals(cid)
	writeJSON(w, http.StatusOK, map[string]any{
		"messages": msgs,
		"rooms":    rooms,
		"users":    users,
		"signals":  signals,
		"seq":      seq,
	})
}

func (s *Server) handleSignalHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Type     string          `json:"type"`
		ClientID string          `json:"client_id"`
		Sender   string          `json:"sender"`
		TargetID string          `json:"target_id"`
		CallMode string          `json:"call_mode"`
		Payload  json.RawMessage `json:"payload"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64*1024)).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if err := s.hub.SendSignal(req.ClientID, req.Sender, req.TargetID, req.Type, req.CallMode, clientIP(r), req.Payload); err != nil {
		status := http.StatusBadRequest
		switch err {
		case chat.ErrBanned:
			status = http.StatusForbidden
		case chat.ErrPeerOffline:
			status = http.StatusConflict
		}
		http.Error(w, err.Error(), status)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handlePresence(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ClientID string `json:"client_id"`
		Nickname string `json:"nickname"`
		Color    string `json:"color"`
		Room     string `json:"room"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if err := s.hub.SetPresence(req.ClientID, req.Nickname, req.Color, req.Room, clientIP(r)); err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleSendHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ClientID string `json:"client_id"`
		Sender   string `json:"sender"`
		Color    string `json:"color"`
		Room     string `json:"room"`
		Text     string `json:"text"`
		ReplyTo  string `json:"reply_to"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 32*1024)).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	msg, err := s.hub.SendMessage(req.ClientID, req.Sender, req.Color, req.Room, req.Text, req.ReplyTo, clientIP(r), nil)
	if err != nil {
		writeSendError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, msg)
}

func writeSendError(w http.ResponseWriter, err error) {
	status := http.StatusBadRequest
	switch err {
	case chat.ErrBanned:
		status = http.StatusForbidden
	case chat.ErrRateLimited:
		status = http.StatusTooManyRequests
	}
	http.Error(w, err.Error(), status)
}

func (s *Server) handleReactHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		ClientID string `json:"client_id"`
		Room     string `json:"room"`
		MsgID    string `json:"msg_id"`
		Emoji    string `json:"emoji"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if err := s.hub.ToggleReaction(req.ClientID, req.Room, req.MsgID, req.Emoji); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleCreateRoom(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Name  string `json:"name"`
		Topic string `json:"topic"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	room, err := s.hub.CreateRoom(req.Name, req.Topic)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, room)
}

func (s *Server) handleUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	cfg := s.Config()
	if !cfg.AllowFileUploads {
		http.Error(w, chat.ErrUploadsDisabled.Error(), http.StatusForbidden)
		return
	}
	ip := clientIP(r)
	if s.hub.IsBanned(ip) {
		http.Error(w, chat.ErrBanned.Error(), http.StatusForbidden)
		return
	}

	maxBody := int64(cfg.MaxUploadMB)*1024*1024 + 512*1024
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	if err := r.ParseMultipartForm(maxBody); err != nil {
		http.Error(w, "upload too large or invalid form", http.StatusBadRequest)
		return
	}

	file, hdr, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "missing file field", http.StatusBadRequest)
		return
	}
	defer file.Close()

	data, err := io.ReadAll(io.LimitReader(file, int64(cfg.MaxUploadMB)*1024*1024+1))
	if err != nil {
		http.Error(w, "failed to read file", http.StatusBadRequest)
		return
	}

	item, err := s.media.Put(hdr.Filename, hdr.Header.Get("Content-Type"), data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	att := &chat.MediaAttachment{
		ID:          item.ID,
		Filename:    item.Filename,
		ContentType: item.ContentType,
		Size:        item.Size,
		IsImage:     item.IsImage,
		URL:         "/media/" + item.ID,
	}

	room := r.FormValue("room")
	if room == "" {
		room = "general"
	}
	msg, err := s.hub.SendMessage(
		r.FormValue("client_id"),
		r.FormValue("sender"),
		r.FormValue("color"),
		room,
		r.FormValue("text"),
		r.FormValue("reply_to"),
		ip,
		att,
	)
	if err != nil {
		writeSendError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, msg)
}

func (s *Server) handleMediaDownload(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/media/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	item, data, err := s.media.Get(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", item.ContentType)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if item.IsImage {
		w.Header().Set("Content-Disposition", `inline; filename="`+item.Filename+`"`)
	} else {
		w.Header().Set("Content-Disposition", `attachment; filename="`+item.Filename+`"`)
	}
	_, _ = w.Write(data)
}

func (s *Server) handleWiFiQR(w http.ResponseWriter, _ *http.Request) {
	cfg := s.Config()
	payload := netinfo.WiFiQRPayload(cfg.SSID, cfg.WiFiPassword)
	qr, err := netinfo.EncodeQR(payload)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ssid":         cfg.SSID,
		"has_password": cfg.WiFiPassword != "",
		"url":          "http://" + cfg.GatewayIP,
		"svg":          qr.RenderSVG(6),
	})
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	ip := clientIP(r)
	cid := r.URL.Query().Get("cid")
	if cid == "" {
		cid = "ws-" + ip
	}
	sub, err := s.hub.Subscribe(cid, ip)
	if err != nil {
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	conn, err := ws.Upgrade(w, r, 64*1024)
	if err != nil {
		s.hub.Unsubscribe(sub.ID)
		return
	}

	defer func() {
		s.hub.Unsubscribe(sub.ID)
		s.hub.RemoveUser(cid)
		_ = conn.Close()
	}()

	done := make(chan struct{})
	go func() {
		defer close(done)
		// Closing the socket on writer exit unblocks the reader loop below,
		// so a failed write cannot leave a half-open connection and a
		// lingering goroutine behind.
		defer conn.Close()
		ticker := time.NewTicker(25 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case ev := <-sub.Ch:
				b, err := json.Marshal(ev)
				if err != nil {
					continue
				}
				if err := conn.WriteText(b); err != nil {
					return
				}
			case <-sub.Done():
				return
			case <-ticker.C:
				if err := conn.WriteControl(ws.OpPing, []byte("ka")); err != nil {
					return
				}
			}
		}
	}()

	// Give the client a generous idle window, renewed on every frame
	// (including pongs) so a quiet but healthy tab is not dropped.
	const idleTimeout = 90 * time.Second
	conn.OnPong = func() {
		_ = conn.SetReadDeadline(time.Now().Add(idleTimeout))
	}

	for {
		_ = conn.SetReadDeadline(time.Now().Add(idleTimeout))
		op, payload, err := conn.ReadMessage()
		if err != nil {
			break
		}
		if op != ws.OpText {
			continue
		}
		var in struct {
			Type     string          `json:"type"`
			ClientID string          `json:"client_id"`
			Nickname string          `json:"nickname"`
			Sender   string          `json:"sender"`
			Color    string          `json:"color"`
			Room     string          `json:"room"`
			Text     string          `json:"text"`
			ReplyTo  string          `json:"reply_to"`
			MsgID    string          `json:"msg_id"`
			Emoji    string          `json:"emoji"`
			TargetID string          `json:"target_id"`
			CallMode string          `json:"call_mode"`
			Payload  json.RawMessage `json:"payload"`
		}
		if json.Unmarshal(payload, &in) != nil {
			continue
		}
		useCID := in.ClientID
		if useCID == "" {
			useCID = cid
		}
		switch in.Type {
		case "presence":
			_ = s.hub.SetPresence(useCID, in.Nickname, in.Color, in.Room, ip)
		case "chat":
			_, _ = s.hub.SendMessage(useCID, in.Sender, in.Color, in.Room, in.Text, in.ReplyTo, ip, nil)
		case "reaction":
			_ = s.hub.ToggleReaction(useCID, in.Room, in.MsgID, in.Emoji)
		case "typing":
			s.hub.BroadcastTyping(useCID, in.Sender, in.Room)
		default:
			if chat.IsValidCallSignal(in.Type) {
				err := s.hub.SendSignal(useCID, in.Sender, in.TargetID, in.Type, in.CallMode, ip, in.Payload)
				if err == chat.ErrPeerOffline && in.Type == "call_offer" {
					b, _ := json.Marshal(chat.Event{
						Type:     "call_hangup",
						SenderID: in.TargetID,
						TargetID: useCID,
						Reason:   "offline",
					})
					_ = conn.WriteText(b)
				}
			}
		}
	}
	// The reader can exit first (idle timeout or a half-open phone). Close the
	// socket and drop the subscription so the writer goroutine and the online
	// user entry do not linger.
	_ = conn.Close()
	s.hub.Unsubscribe(sub.ID)
	<-done
}

func (s *Server) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pin := strings.TrimSpace(r.Header.Get("X-Admin-PIN"))
		expected := s.Config().AdminPIN
		if pin == "" || subtle.ConstantTimeCompare([]byte(pin), []byte(expected)) != 1 {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

func (s *Server) handleAdminStatus(w http.ResponseWriter, _ *http.Request) {
	cfg := s.Config()
	sys := netinfo.ReadSystemStatus(cfg.StatePath, cfg.LeasesPath, cfg.SSID, cfg.WiFiPassword, cfg.Channel, cfg.GatewayIP)
	online, rooms, msgs, banned := s.hub.Stats()
	mediaCnt, mediaBytes := s.media.Stats()
	writeJSON(w, http.StatusOK, map[string]any{
		"system":         sys,
		"online_users":   online,
		"room_count":     rooms,
		"total_messages": msgs,
		"banned_count":   banned,
		"media_count":    mediaCnt,
		"media_bytes":    mediaBytes,
		"users":          s.hub.AdminUsers(),
	})
}

func (s *Server) handleAdminBan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		IP     string `json:"ip"`
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil || req.IP == "" {
		http.Error(w, "invalid ip", http.StatusBadRequest)
		return
	}
	kicked := s.hub.BanIP(req.IP, req.Reason)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "kicked": kicked})
}

func (s *Server) handleAdminUnban(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		IP string `json:"ip"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil || req.IP == "" {
		http.Error(w, "invalid ip", http.StatusBadRequest)
		return
	}
	s.hub.UnbanIP(req.IP)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleAdminClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Room string `json:"room"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	if err := s.hub.ClearRoom(req.Room); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleAdminWiFi(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		SSID         string `json:"ssid"`
		WiFiPassword string `json:"wifi_password"`
		Channel      int    `json:"channel"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	if strings.TrimSpace(req.SSID) != "" {
		s.cfg.SSID = strings.TrimSpace(req.SSID)
		if len(s.cfg.SSID) > 32 {
			s.cfg.SSID = s.cfg.SSID[:32]
		}
	}
	s.cfg.WiFiPassword = req.WiFiPassword
	if req.Channel >= 1 && req.Channel <= 13 {
		s.cfg.Channel = req.Channel
	}
	updated := s.cfg
	s.mu.Unlock()

	if err := config.Save(updated, ""); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	apErr := netinfo.RestartAPWithConfig(updated.SSID, updated.WiFiPassword, updated.Channel)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":       true,
		"ssid":     updated.SSID,
		"channel":  updated.Channel,
		"ap_error": errString(apErr),
	})
}

func errString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
