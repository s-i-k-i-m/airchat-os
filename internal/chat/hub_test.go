package chat

import (
	"testing"
	"time"
)

func TestHubSendReactionAndPersistence(t *testing.T) {
	dir := t.TempDir()
	h := NewHub(100, true, dir)

	sub, err := h.Subscribe("c1", "10.42.0.15")
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	defer h.Unsubscribe(sub.ID)

	if err := h.SetPresence("c1", "علی", "", "general", "10.42.0.15"); err != nil {
		t.Fatalf("set presence: %v", err)
	}

	msg, err := h.SendMessage("c1", "علی", "", "general", "سلام به همه!", "", "10.42.0.15", nil)
	if err != nil {
		t.Fatalf("send msg: %v", err)
	}
	if msg.Sender != "علی" || msg.Seq == 0 {
		t.Fatalf("unexpected msg: %+v", msg)
	}

	// Toggle reaction on then off
	if err := h.ToggleReaction("c1", "general", msg.ID, "❤️"); err != nil {
		t.Fatalf("react add: %v", err)
	}
	_, msgs, _, _, _ := h.Snapshot("general", 0)
	if len(msgs) != 1 || msgs[0].Reactions["❤️"] != 1 {
		t.Fatalf("expected 1 heart reaction, got %+v", msgs)
	}

	if err := h.ToggleReaction("c1", "general", msg.ID, "❤️"); err != nil {
		t.Fatalf("react remove: %v", err)
	}
	_, msgs, _, _, _ = h.Snapshot("general", 0)
	if msgs[0].Reactions["❤️"] != 0 {
		t.Fatalf("expected reaction removed, got %+v", msgs[0].Reactions)
	}

	// Verify disk persistence across hub restart
	h2 := NewHub(100, true, dir)
	_, msgs2, _, _, _ := h2.Snapshot("general", 0)
	if len(msgs2) != 1 || msgs2[0].Text != "سلام به همه!" {
		t.Fatalf("expected persisted message after reload, got %+v", msgs2)
	}
}

func TestHubRateLimitBanAndCustomRooms(t *testing.T) {
	h := NewHub(50, true, "")

	room, err := h.CreateRoom("بازی و سرگرمی Games", "Local LAN games")
	if err != nil {
		t.Fatalf("create room: %v", err)
	}
	if room.ID == "" {
		t.Fatalf("expected valid room ID")
	}

	if _, err := h.SendMessage("c1", "Sara", "", room.ID, "hi 1", "", "10.42.0.20", nil); err != nil {
		t.Fatalf("send 1: %v", err)
	}
	// Immediate second message from same client triggers rate limit (<250ms)
	if _, err := h.SendMessage("c1", "Sara", "", room.ID, "hi 2", "", "10.42.0.20", nil); err != ErrRateLimited {
		t.Fatalf("expected ErrRateLimited, got %v", err)
	}

	time.Sleep(260 * time.Millisecond)
	if _, err := h.SendMessage("c1", "Sara", "", room.ID, "hi 2", "", "10.42.0.20", nil); err != nil {
		t.Fatalf("send 2 after cooldown: %v", err)
	}

	sub, err := h.Subscribe("c1", "10.42.0.20")
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	kicked := h.BanIP("10.42.0.20", "spam")
	if kicked != 1 {
		t.Fatalf("expected 1 kicked sub, got %d", kicked)
	}
	if !h.IsBanned("10.42.0.20") {
		t.Fatalf("expected IP to be banned")
	}
	if _, err := h.Subscribe("c1", "10.42.0.20"); err != ErrBanned {
		t.Fatalf("expected ErrBanned on re-subscribe, got %v", err)
	}
	_ = sub
}

func TestHubPrivateCallSignaling(t *testing.T) {
	h := NewHub(50, true, "")
	subBob, _ := h.Subscribe("bob", "10.42.0.2")
	defer h.Unsubscribe(subBob.ID)
	subEve, _ := h.Subscribe("eve", "10.42.0.3")
	defer h.Unsubscribe(subEve.ID)

	if err := h.SendSignal("alice", "Alice", "bob", "call_offer", "video", "10.42.0.1", []byte(`{"sdp":"v=0"}`)); err != nil {
		t.Fatalf("SendSignal: %v", err)
	}

	select {
	case ev := <-subBob.Ch:
		if ev.Type != "call_offer" || ev.SenderID != "alice" || ev.CallMode != "video" {
			t.Fatalf("unexpected signal for bob: %+v", ev)
		}
	case <-time.After(time.Second):
		t.Fatalf("bob did not receive call_offer")
	}

	select {
	case ev := <-subEve.Ch:
		t.Fatalf("eve should not receive private call signal, got %+v", ev)
	default:
	}

	if err := h.SendSignal("alice", "Alice", "missing", "call_offer", "audio", "10.42.0.1", nil); err != ErrPeerOffline {
		t.Fatalf("expected ErrPeerOffline, got %v", err)
	}
}
