package chat

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	ErrBanned        = errors.New("client IP is banned")
	ErrRateLimited   = errors.New("sending too fast")
	ErrRoomNotFound  = errors.New("room not found")
	ErrRoomsDisabled = errors.New("custom rooms are disabled")
	ErrEmptyMessage  = errors.New("empty message")
	ErrPeerOffline   = errors.New("peer is not online")
	ErrInvalidSignal = errors.New("invalid call signal")
)

// RoomInfo describes a chat room.
type RoomInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Topic       string `json:"topic"`
	OnlineCount int    `json:"online_count"`
	MsgCount    int    `json:"msg_count"`
}

// MediaAttachment references an uploaded file in MediaStore.
type MediaAttachment struct {
	ID          string `json:"id"`
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Size        int64  `json:"size"`
	IsImage     bool   `json:"is_image"`
	URL         string `json:"url"`
}

// Message represents a chat message or system notice.
type Message struct {
	ID        string            `json:"id"`
	Seq       int64             `json:"seq"`
	Room      string            `json:"room"`
	Kind      string            `json:"kind"` // "chat" | "system"
	SenderID  string            `json:"sender_id"`
	Sender    string            `json:"sender"`
	Color     string            `json:"color"`
	Text      string            `json:"text"`
	ReplyTo   string            `json:"reply_to,omitempty"`
	ReplyText string            `json:"reply_text,omitempty"`
	ReplyFrom string            `json:"reply_from,omitempty"`
	Media     *MediaAttachment  `json:"media,omitempty"`
	Reactions map[string]int    `json:"reactions,omitempty"`
	Reactors  map[string]string `json:"-"` // reactorKey(userID,emoji) -> userID
	CreatedAt time.Time         `json:"created_at"`
}

// UserPresence describes an active chat participant.
type UserPresence struct {
	ClientID string    `json:"client_id"`
	Nickname string    `json:"nickname"`
	Color    string    `json:"color"`
	Room     string    `json:"room"`
	IP       string    `json:"-"`
	LastSeen time.Time `json:"last_seen"`
}

// AdminUserView exposes client IP for the host admin panel.
type AdminUserView struct {
	ClientID string    `json:"client_id"`
	Nickname string    `json:"nickname"`
	Room     string    `json:"room"`
	IP       string    `json:"ip"`
	LastSeen time.Time `json:"last_seen"`
}

// Event is pushed over WebSocket / SSE / polling to clients.
type Event struct {
	Type     string          `json:"type"` // "init" | "message" | "reaction" | "presence" | "typing" | "room_list" | "kicked" | "cleared" | "call_*"
	Seq      int64           `json:"seq,omitempty"`
	Room     string          `json:"room,omitempty"`
	Message  *Message        `json:"message,omitempty"`
	Messages []*Message      `json:"messages,omitempty"`
	Users    []UserPresence  `json:"users,omitempty"`
	Rooms    []RoomInfo      `json:"rooms,omitempty"`
	Sender   string          `json:"sender,omitempty"`
	SenderID string          `json:"sender_id,omitempty"`
	TargetID string          `json:"target_id,omitempty"`
	CallMode string          `json:"call_mode,omitempty"`
	Payload  json.RawMessage `json:"payload,omitempty"`
	Emoji    string          `json:"emoji,omitempty"`
	MsgID    string          `json:"msg_id,omitempty"`
	Count    int             `json:"count,omitempty"`
	Reason   string          `json:"reason,omitempty"`
}

// Subscriber receives asynchronous Event notifications.
// Ch is never closed; Done is closed exactly once when the subscriber goes
// away, so senders can abandon a dead subscriber without risking a send on a
// closed channel.
type Subscriber struct {
	ID       string
	ClientID string
	IP       string
	Ch       chan Event
	done     chan struct{}
	doneOnce sync.Once
}

// Done returns a channel that is closed once this subscriber is removed.
func (s *Subscriber) Done() <-chan struct{} {
	return s.done
}

// markDone closes the subscriber's done channel. Safe to call more than once.
func (s *Subscriber) markDone() {
	s.doneOnce.Do(func() { close(s.done) })
}

type roomData struct {
	info     RoomInfo
	messages []*Message
}

// Hub coordinates rooms, messages, users, bans, and real-time subscribers.
type Hub struct {
	mu               sync.RWMutex
	rooms            map[string]*roomData
	roomOrder        []string
	subscribers      map[string]*Subscriber
	users            map[string]*UserPresence
	bannedIPs        map[string]time.Time
	lastMsgAt        map[string]time.Time
	pendingSignals   map[string][]Event
	seq              int64
	maxPerRoom       int
	allowCustomRooms bool
	historyPath      string
}

// NewHub initializes a chat hub with default rooms and optional disk persistence.
func NewHub(maxPerRoom int, allowCustomRooms bool, dataDir string) *Hub {
	if maxPerRoom < 20 {
		maxPerRoom = 200
	}
	h := &Hub{
		rooms:            make(map[string]*roomData),
		subscribers:      make(map[string]*Subscriber),
		users:            make(map[string]*UserPresence),
		bannedIPs:        make(map[string]time.Time),
		lastMsgAt:        make(map[string]time.Time),
		pendingSignals:   make(map[string][]Event),
		maxPerRoom:       maxPerRoom,
		allowCustomRooms: allowCustomRooms,
	}

	h.ensureRoomLocked("general", "عمومی • General", "اتاق گفتگوی اصلی • Main local chat")
	h.ensureRoomLocked("media", "فایل و عکس • Media", "اشتراک‌گذاری عکس و فایل • Share files & photos")
	h.ensureRoomLocked("help", "راهنما • Help", "پرسش و پاسخ • Questions & local info")

	if dataDir != "" {
		if err := os.MkdirAll(dataDir, 0o755); err == nil {
			h.historyPath = filepath.Join(dataDir, "messages.jsonl")
			h.loadHistory()
		}
	}

	return h
}

func (h *Hub) ensureRoomLocked(id, name, topic string) *roomData {
	if r, ok := h.rooms[id]; ok {
		return r
	}
	r := &roomData{
		info: RoomInfo{
			ID:    id,
			Name:  name,
			Topic: topic,
		},
	}
	h.rooms[id] = r
	h.roomOrder = append(h.roomOrder, id)
	return r
}

func (h *Hub) loadHistory() {
	f, err := os.Open(h.historyPath)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 512*1024)
	for scanner.Scan() {
		var m Message
		if err := json.Unmarshal(scanner.Bytes(), &m); err != nil {
			continue
		}
		if m.Room == "" {
			m.Room = "general"
		}
		r := h.ensureRoomLocked(m.Room, m.Room, "")
		r.messages = append(r.messages, &m)
		if len(r.messages) > h.maxPerRoom {
			r.messages = r.messages[len(r.messages)-h.maxPerRoom:]
		}
		if m.Seq > h.seq {
			h.seq = m.Seq
		}
	}
}

func (h *Hub) appendHistory(m *Message) {
	if h.historyPath == "" {
		return
	}
	b, err := json.Marshal(m)
	if err != nil {
		return
	}
	f, err := os.OpenFile(h.historyPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.Write(append(b, '\n'))
}

// IsBanned returns true if ip is currently banned.
func (h *Hub) IsBanned(ip string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	_, ok := h.bannedIPs[ip]
	return ok
}

// Subscribe registers a new event stream listener for a client.
func (h *Hub) Subscribe(clientID, ip string) (*Subscriber, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, banned := h.bannedIPs[ip]; banned {
		return nil, ErrBanned
	}
	sub := &Subscriber{
		ID:       randomID(8),
		ClientID: clientID,
		IP:       ip,
		Ch:       make(chan Event, 64),
		done:     make(chan struct{}),
	}
	h.subscribers[sub.ID] = sub
	return sub, nil
}

// Unsubscribe removes a subscriber. Its channel stays open; senders notice
// the closed Done channel and stop writing to it.
func (h *Hub) Unsubscribe(subID string) {
	h.mu.Lock()
	sub, ok := h.subscribers[subID]
	if ok {
		delete(h.subscribers, subID)
	}
	h.mu.Unlock()
	if ok {
		sub.markDone()
	}
}

// SetPresence updates or registers an online user's profile and active room.
func (h *Hub) SetPresence(clientID, nickname, color, room, ip string) error {
	h.mu.Lock()
	if _, banned := h.bannedIPs[ip]; banned {
		h.mu.Unlock()
		return ErrBanned
	}
	nickname = sanitizeNick(nickname)
	if color == "" {
		color = pickColor(clientID)
	}
	if _, ok := h.rooms[room]; !ok {
		room = "general"
	}

	prev, existed := h.users[clientID]
	changed := !existed || prev.Nickname != nickname || prev.Room != room || prev.Color != color
	h.users[clientID] = &UserPresence{
		ClientID: clientID,
		Nickname: nickname,
		Color:    color,
		Room:     room,
		IP:       ip,
		LastSeen: time.Now(),
	}

	var users []UserPresence
	var rooms []RoomInfo
	if changed {
		users = h.usersLocked()
		rooms = h.roomsLocked()
	}
	h.mu.Unlock()

	if changed {
		h.broadcast(Event{
			Type:  "presence",
			Users: users,
			Rooms: rooms,
		})
	}
	return nil
}

// RemoveUser removes a disconnected user if they have no remaining active subscriptions.
func (h *Hub) RemoveUser(clientID string) {
	h.mu.Lock()
	for _, s := range h.subscribers {
		if s.ClientID == clientID {
			h.mu.Unlock()
			return
		}
	}
	if _, ok := h.users[clientID]; !ok {
		h.mu.Unlock()
		return
	}
	delete(h.users, clientID)
	users := h.usersLocked()
	rooms := h.roomsLocked()
	h.mu.Unlock()

	h.broadcast(Event{
		Type:  "presence",
		Users: users,
		Rooms: rooms,
	})
}

// Snapshot returns initial state (rooms, room messages, online users, current seq).
func (h *Hub) Snapshot(room string, sinceSeq int64) (RoomInfo, []*Message, []RoomInfo, []UserPresence, int64) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	r, ok := h.rooms[room]
	if !ok {
		r = h.rooms["general"]
	}

	msgs := make([]*Message, 0, len(r.messages))
	for _, m := range r.messages {
		if m.Seq > sinceSeq {
			msgs = append(msgs, cloneMessage(m))
		}
	}
	return r.info, msgs, h.roomsLocked(), h.usersLocked(), h.seq
}

// EventsSince returns events/messages created after sinceSeq (for polling fallback).
func (h *Hub) EventsSince(room string, sinceSeq int64) ([]*Message, []RoomInfo, []UserPresence, int64) {
	_, msgs, rooms, users, seq := h.Snapshot(room, sinceSeq)
	return msgs, rooms, users, seq
}

// CreateRoom adds a new chat room if permitted.
func (h *Hub) CreateRoom(name, topic string) (RoomInfo, error) {
	h.mu.Lock()
	if !h.allowCustomRooms {
		h.mu.Unlock()
		return RoomInfo{}, ErrRoomsDisabled
	}
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		h.mu.Unlock()
		return RoomInfo{}, errors.New("room name required")
	}
	if len([]rune(cleanName)) > 32 {
		cleanName = string([]rune(cleanName)[:32])
	}
	id := slugifyRoom(cleanName)
	if id == "" {
		id = "room-" + randomID(3)
	}
	if existing, ok := h.rooms[id]; ok {
		info := existing.info
		h.mu.Unlock()
		return info, nil
	}
	r := h.ensureRoomLocked(id, cleanName, strings.TrimSpace(topic))
	info := r.info
	rooms := h.roomsLocked()
	h.mu.Unlock()

	h.broadcast(Event{
		Type:  "room_list",
		Rooms: rooms,
	})
	return info, nil
}

// SendMessage posts a message to a room and broadcasts it.
func (h *Hub) SendMessage(clientID, sender, color, room, text, replyTo, ip string, media *MediaAttachment) (*Message, error) {
	text = strings.TrimSpace(text)
	if text == "" && media == nil {
		return nil, ErrEmptyMessage
	}
	if len([]rune(text)) > 2000 {
		text = string([]rune(text)[:2000])
	}

	h.mu.Lock()
	if _, banned := h.bannedIPs[ip]; banned {
		h.mu.Unlock()
		return nil, ErrBanned
	}
	if last, ok := h.lastMsgAt[clientID]; ok && time.Since(last) < 250*time.Millisecond {
		h.mu.Unlock()
		return nil, ErrRateLimited
	}
	r, ok := h.rooms[room]
	if !ok {
		h.mu.Unlock()
		return nil, ErrRoomNotFound
	}

	h.lastMsgAt[clientID] = time.Now()
	sender = sanitizeNick(sender)
	if color == "" {
		color = pickColor(clientID)
	}

	h.seq++
	msg := &Message{
		ID:        randomID(8),
		Seq:       h.seq,
		Room:      r.info.ID,
		Kind:      "chat",
		SenderID:  clientID,
		Sender:    sender,
		Color:     color,
		Text:      text,
		Media:     media,
		CreatedAt: time.Now(),
	}

	if replyTo != "" {
		for i := len(r.messages) - 1; i >= 0; i-- {
			if r.messages[i].ID == replyTo {
				msg.ReplyTo = replyTo
				msg.ReplyFrom = r.messages[i].Sender
				rt := r.messages[i].Text
				if rt == "" && r.messages[i].Media != nil {
					rt = "📎 " + r.messages[i].Media.Filename
				}
				if len([]rune(rt)) > 80 {
					rt = string([]rune(rt)[:80]) + "…"
				}
				msg.ReplyText = rt
				break
			}
		}
	}

	r.messages = append(r.messages, msg)
	if len(r.messages) > h.maxPerRoom {
		r.messages = r.messages[len(r.messages)-h.maxPerRoom:]
	}

	if u, ok := h.users[clientID]; ok {
		u.LastSeen = time.Now()
		u.Nickname = sender
		u.Room = r.info.ID
	} else {
		h.users[clientID] = &UserPresence{
			ClientID: clientID,
			Nickname: sender,
			Color:    color,
			Room:     r.info.ID,
			IP:       ip,
			LastSeen: time.Now(),
		}
	}

	snap := cloneMessage(msg)
	h.mu.Unlock()

	h.appendHistory(snap)
	h.broadcast(Event{
		Type:    "message",
		Seq:     snap.Seq,
		Room:    snap.Room,
		Message: snap,
	})
	return snap, nil
}

// ToggleReaction adds or removes a user's emoji reaction on a message.
func (h *Hub) ToggleReaction(clientID, room, msgID, emoji string) error {
	emoji = strings.TrimSpace(emoji)
	if emoji == "" || len([]rune(emoji)) > 4 {
		return errors.New("invalid reaction")
	}

	h.mu.Lock()
	r, ok := h.rooms[room]
	if !ok {
		h.mu.Unlock()
		return ErrRoomNotFound
	}
	var target *Message
	for _, m := range r.messages {
		if m.ID == msgID {
			target = m
			break
		}
	}
	if target == nil {
		h.mu.Unlock()
		return errors.New("message not found")
	}
	if target.Reactions == nil {
		target.Reactions = make(map[string]int)
	}
	if target.Reactors == nil {
		target.Reactors = make(map[string]string)
	}
	rKey := clientID + "|" + emoji
	if _, exists := target.Reactors[rKey]; exists {
		delete(target.Reactors, rKey)
		target.Reactions[emoji]--
		if target.Reactions[emoji] <= 0 {
			delete(target.Reactions, emoji)
		}
	} else {
		target.Reactors[rKey] = clientID
		target.Reactions[emoji]++
	}
	count := target.Reactions[emoji]
	h.mu.Unlock()

	h.broadcast(Event{
		Type:  "reaction",
		Room:  room,
		MsgID: msgID,
		Emoji: emoji,
		Count: count,
	})
	return nil
}

// BroadcastTyping notifies room members that sender is typing.
func (h *Hub) BroadcastTyping(clientID, sender, room string) {
	h.broadcast(Event{
		Type:     "typing",
		Room:     room,
		SenderID: clientID,
		Sender:   sanitizeNick(sender),
	})
}

// IsValidCallSignal reports whether sigType is a supported WebRTC call signaling event.
func IsValidCallSignal(sigType string) bool {
	switch sigType {
	case "call_offer", "call_answer", "call_ice", "call_reject", "call_hangup", "call_busy", "call_ringing":
		return true
	default:
		return false
	}
}

// SendSignal delivers a private 1-to-1 WebRTC signaling message to targetID.
func (h *Hub) SendSignal(fromID, fromName, toID, sigType, callMode, ip string, payload json.RawMessage) error {
	if !IsValidCallSignal(sigType) || fromID == "" || toID == "" {
		return ErrInvalidSignal
	}
	h.mu.Lock()
	if _, banned := h.bannedIPs[ip]; banned {
		h.mu.Unlock()
		return ErrBanned
	}
	var targets []*Subscriber
	for _, s := range h.subscribers {
		if s.ClientID == toID {
			targets = append(targets, s)
		}
	}
	_, peerOnline := h.users[toID]
	ev := Event{
		Type:     sigType,
		SenderID: fromID,
		Sender:   sanitizeNick(fromName),
		TargetID: toID,
		CallMode: callMode,
		Payload:  payload,
	}
	if len(targets) == 0 {
		if !peerOnline {
			h.mu.Unlock()
			return ErrPeerOffline
		}
		q := h.pendingSignals[toID]
		if len(q) >= 32 {
			q = q[1:]
		}
		h.pendingSignals[toID] = append(q, ev)
		h.mu.Unlock()
		return nil
	}
	h.mu.Unlock()

	for _, s := range targets {
		select {
		case <-s.Done():
		case s.Ch <- ev:
		default:
		}
	}
	return nil
}

// DrainSignals returns and clears queued signaling events for an HTTP-polling client.
func (h *Hub) DrainSignals(clientID string) []Event {
	if clientID == "" {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	q := h.pendingSignals[clientID]
	if len(q) == 0 {
		return nil
	}
	delete(h.pendingSignals, clientID)
	return q
}

// ClearRoom wipes messages in a room (admin action).
func (h *Hub) ClearRoom(room string) error {
	h.mu.Lock()
	r, ok := h.rooms[room]
	if !ok {
		h.mu.Unlock()
		return ErrRoomNotFound
	}
	r.messages = nil
	h.seq++
	seq := h.seq
	h.mu.Unlock()

	h.broadcast(Event{
		Type: "cleared",
		Seq:  seq,
		Room: room,
	})
	return nil
}

// BanIP kicks and bans a client IP address (admin action).
func (h *Hub) BanIP(ip, reason string) int {
	h.mu.Lock()
	h.bannedIPs[ip] = time.Now()
	var kicked []*Subscriber
	for id, sub := range h.subscribers {
		if sub.IP == ip {
			kicked = append(kicked, sub)
			delete(h.subscribers, id)
		}
	}
	for cid, u := range h.users {
		if u.IP == ip {
			delete(h.users, cid)
		}
	}
	users := h.usersLocked()
	rooms := h.roomsLocked()
	h.mu.Unlock()

	for _, sub := range kicked {
		select {
		case sub.Ch <- Event{Type: "kicked", Reason: reason}:
		default:
		}
		sub.markDone()
	}
	h.broadcast(Event{Type: "presence", Users: users, Rooms: rooms})
	return len(kicked)
}

// UnbanIP removes an IP ban.
func (h *Hub) UnbanIP(ip string) {
	h.mu.Lock()
	delete(h.bannedIPs, ip)
	h.mu.Unlock()
}

// AdminUsers returns all online users including their IP addresses.
func (h *Hub) AdminUsers() []AdminUserView {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]AdminUserView, 0, len(h.users))
	for _, u := range h.users {
		out = append(out, AdminUserView{
			ClientID: u.ClientID,
			Nickname: u.Nickname,
			Room:     u.Room,
			IP:       u.IP,
			LastSeen: u.LastSeen,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Nickname < out[j].Nickname
	})
	return out
}

// Stats returns quick hub metrics for the laptop TUI and admin panel.
func (h *Hub) Stats() (onlineUsers, roomCount, totalMessages, bannedCount int) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for _, r := range h.rooms {
		totalMessages += len(r.messages)
	}
	return len(h.users), len(h.rooms), totalMessages, len(h.bannedIPs)
}

// RecentMessages returns the last N messages across all rooms for the laptop TTY log.
func (h *Hub) RecentMessages(limit int) []*Message {
	h.mu.RLock()
	defer h.mu.RUnlock()
	var all []*Message
	for _, r := range h.rooms {
		all = append(all, r.messages...)
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].Seq < all[j].Seq
	})
	if len(all) > limit {
		all = all[len(all)-limit:]
	}
	out := make([]*Message, len(all))
	for i, m := range all {
		out[i] = cloneMessage(m)
	}
	return out
}

// PruneIdleUsers drops stale HTTP-polling users whose LastSeen expired.
func (h *Hub) PruneIdleUsers(maxIdle time.Duration) {
	h.mu.Lock()
	activeSubs := make(map[string]bool)
	for _, s := range h.subscribers {
		activeSubs[s.ClientID] = true
	}
	removed := false
	now := time.Now()
	for cid, u := range h.users {
		if activeSubs[cid] {
			u.LastSeen = now
			continue
		}
		if now.Sub(u.LastSeen) > maxIdle {
			delete(h.users, cid)
			delete(h.pendingSignals, cid)
			removed = true
		}
	}
	if !removed {
		h.mu.Unlock()
		return
	}
	users := h.usersLocked()
	rooms := h.roomsLocked()
	h.mu.Unlock()

	h.broadcast(Event{Type: "presence", Users: users, Rooms: rooms})
}

func (h *Hub) broadcast(ev Event) {
	h.mu.RLock()
	subs := make([]*Subscriber, 0, len(h.subscribers))
	for _, s := range h.subscribers {
		subs = append(subs, s)
	}
	h.mu.RUnlock()

	for _, s := range subs {
		select {
		case <-s.Done():
		case s.Ch <- ev:
		default:
			// Slow consumer dropped event; polling/snapshot recovers cleanly.
		}
	}
}

func (h *Hub) usersLocked() []UserPresence {
	out := make([]UserPresence, 0, len(h.users))
	for _, u := range h.users {
		out = append(out, *u)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Nickname < out[j].Nickname
	})
	return out
}

func (h *Hub) roomsLocked() []RoomInfo {
	counts := make(map[string]int)
	for _, u := range h.users {
		counts[u.Room]++
	}
	out := make([]RoomInfo, 0, len(h.roomOrder))
	for _, id := range h.roomOrder {
		r := h.rooms[id]
		info := r.info
		info.OnlineCount = counts[id]
		info.MsgCount = len(r.messages)
		out = append(out, info)
	}
	return out
}

func cloneMessage(m *Message) *Message {
	cp := *m
	if m.Reactions != nil {
		cp.Reactions = make(map[string]int, len(m.Reactions))
		for k, v := range m.Reactions {
			cp.Reactions[k] = v
		}
	}
	return &cp
}

func sanitizeNick(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "مهمان / Guest"
	}
	if len([]rune(s)) > 24 {
		s = string([]rune(s)[:24])
	}
	return s
}

func slugifyRoom(name string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func pickColor(seed string) string {
	palette := []string{
		"#38bdf8", "#a78bfa", "#34d399", "#fb7185",
		"#fbbf24", "#60a5fa", "#f472b6", "#2dd4bf",
	}
	var sum int
	for i := 0; i < len(seed); i++ {
		sum += int(seed[i])
	}
	return palette[sum%len(palette)]
}
