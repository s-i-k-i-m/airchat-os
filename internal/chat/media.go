package chat

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	ErrMediaTooLarge   = errors.New("file exceeds max upload limit")
	ErrMediaNotFound   = errors.New("media not found")
	ErrUploadsDisabled = errors.New("file uploads are disabled")
)

// MediaItem represents an uploaded image or file.
type MediaItem struct {
	ID          string    `json:"id"`
	Filename    string    `json:"filename"`
	ContentType string    `json:"content_type"`
	Size        int64     `json:"size"`
	IsImage     bool      `json:"is_image"`
	CreatedAt   time.Time `json:"created_at"`
	data        []byte
	diskPath    string
}

// MediaStore stores uploaded files within a strict byte budget (LRU eviction)
// so old laptops with small RAM do not run out of memory.
type MediaStore struct {
	mu           sync.RWMutex
	items        map[string]*MediaItem
	order        []string // oldest first
	totalBytes   int64
	maxTotalSize int64
	maxFileSize  int64
	diskDir      string // optional persistent/temp disk backing
}

// NewMediaStore initializes a bounded media store.
func NewMediaStore(maxTotalMB, maxUploadMB int, diskDir string) *MediaStore {
	if maxTotalMB <= 0 {
		maxTotalMB = 32
	}
	if maxUploadMB <= 0 {
		maxUploadMB = 8
	}
	var resolvedDir string
	if diskDir != "" {
		dir := filepath.Join(diskDir, "media")
		if err := os.MkdirAll(dir, 0o755); err == nil {
			resolvedDir = dir
		}
	}
	return &MediaStore{
		items:        make(map[string]*MediaItem),
		maxTotalSize: int64(maxTotalMB) * 1024 * 1024,
		maxFileSize:  int64(maxUploadMB) * 1024 * 1024,
		diskDir:      resolvedDir,
	}
}

// Put stores a file and evicts oldest items if total size exceeds maxTotalSize.
func (m *MediaStore) Put(filename, contentType string, data []byte) (*MediaItem, error) {
	if int64(len(data)) > m.maxFileSize {
		return nil, ErrMediaTooLarge
	}

	safeName := sanitizeFilename(filename)
	if contentType == "" {
		contentType = mime.TypeByExtension(strings.ToLower(filepath.Ext(safeName)))
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	isImage := strings.HasPrefix(contentType, "image/") && !strings.Contains(contentType, "svg")

	id := randomID(10)
	item := &MediaItem{
		ID:          id,
		Filename:    safeName,
		ContentType: contentType,
		Size:        int64(len(data)),
		IsImage:     isImage,
		CreatedAt:   time.Now(),
	}

	if m.diskDir != "" {
		p := filepath.Join(m.diskDir, id+"_"+safeName)
		if err := os.WriteFile(p, data, 0o600); err == nil {
			item.diskPath = p
		} else {
			item.data = append([]byte(nil), data...)
		}
	} else {
		item.data = append([]byte(nil), data...)
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	for m.totalBytes+item.Size > m.maxTotalSize && len(m.order) > 0 {
		oldestID := m.order[0]
		m.order = m.order[1:]
		if old, ok := m.items[oldestID]; ok {
			m.totalBytes -= old.Size
			if old.diskPath != "" {
				_ = os.Remove(old.diskPath)
			}
			delete(m.items, oldestID)
		}
	}

	m.items[id] = item
	m.order = append(m.order, id)
	m.totalBytes += item.Size
	return item, nil
}

// Get retrieves metadata and raw bytes for a media item.
func (m *MediaStore) Get(id string) (*MediaItem, []byte, error) {
	m.mu.RLock()
	item, ok := m.items[id]
	m.mu.RUnlock()
	if !ok {
		return nil, nil, ErrMediaNotFound
	}
	if item.diskPath != "" {
		b, err := os.ReadFile(item.diskPath)
		if err != nil {
			return nil, nil, ErrMediaNotFound
		}
		return item, b, nil
	}
	return item, item.data, nil
}

// Stats returns current count and bytes used.
func (m *MediaStore) Stats() (count int, usedBytes int64) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.items), m.totalBytes
}

// Clear removes all stored media items.
func (m *MediaStore) Clear() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, it := range m.items {
		if it.diskPath != "" {
			_ = os.Remove(it.diskPath)
		}
	}
	m.items = make(map[string]*MediaItem)
	m.order = nil
	m.totalBytes = 0
}

func sanitizeFilename(name string) string {
	base := filepath.Base(strings.ReplaceAll(name, `\`, "/"))
	base = strings.TrimSpace(base)
	if base == "" || base == "." || base == ".." {
		return "file.bin"
	}
	var out strings.Builder
	for _, r := range base {
		switch {
		case r >= 'a' && r <= 'z',
			r >= 'A' && r <= 'Z',
			r >= '0' && r <= '9',
			r == '.', r == '-', r == '_':
			out.WriteRune(r)
		case r == ' ':
			out.WriteRune('_')
		default:
			// Preserve safe printable Unicode letters/digits (e.g. Persian filenames)
			if r > 127 && r != '/' && r != '\\' {
				out.WriteRune(r)
			}
		}
	}
	res := strings.Trim(out.String(), ".")
	if res == "" {
		return "file.bin"
	}
	if len(res) > 80 {
		ext := filepath.Ext(res)
		res = res[:80-len(ext)] + ext
	}
	return res
}

func randomID(numBytes int) string {
	b := make([]byte, numBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
