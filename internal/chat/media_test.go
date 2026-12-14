package chat

import (
	"bytes"
	"testing"
)

func TestMediaStoreQuotaAndEviction(t *testing.T) {
	// 1 MB total limit, 1 MB max upload
	store := NewMediaStore(1, 1, "")
	chunk := bytes.Repeat([]byte("x"), 600*1024) // 600 KB

	a, err := store.Put("photo1.png", "image/png", chunk)
	if err != nil {
		t.Fatalf("put a: %v", err)
	}
	if !a.IsImage {
		t.Fatalf("expected png to be marked IsImage")
	}

	b, err := store.Put("photo2.jpg", "image/jpeg", chunk)
	if err != nil {
		t.Fatalf("put b: %v", err)
	}

	// Adding b (600 KB) must evict a (600 KB) so total stays <= 1 MB.
	if _, _, err := store.Get(a.ID); err != ErrMediaNotFound {
		t.Fatalf("expected item a to be evicted, got err=%v", err)
	}
	itemB, dataB, err := store.Get(b.ID)
	if err != nil || len(dataB) != len(chunk) || itemB.Filename != "photo2.jpg" {
		t.Fatalf("failed to get b: err=%v len=%d", err, len(dataB))
	}

	count, used := store.Stats()
	if count != 1 || used != int64(len(chunk)) {
		t.Fatalf("unexpected stats: count=%d used=%d", count, used)
	}
}

func TestMediaStoreDiskAndTooLarge(t *testing.T) {
	dir := t.TempDir()
	store := NewMediaStore(4, 1, dir)

	tooBig := make([]byte, 1024*1024+1)
	if _, err := store.Put("big.bin", "", tooBig); err != ErrMediaTooLarge {
		t.Fatalf("expected ErrMediaTooLarge, got %v", err)
	}

	// SVG should NOT be marked inline IsImage for XSS safety.
	svg, err := store.Put("../../../evil.svg", "image/svg+xml", []byte("<svg/>"))
	if err != nil {
		t.Fatalf("put svg: %v", err)
	}
	if svg.IsImage {
		t.Fatalf("expected svg IsImage=false for safety")
	}
	if svg.Filename != "evil.svg" {
		t.Fatalf("unexpected sanitized filename: %q", svg.Filename)
	}
}
