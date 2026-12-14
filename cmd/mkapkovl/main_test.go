package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMakeApkovlArchive(t *testing.T) {
	tmp := t.TempDir()
	fakeDaemon := filepath.Join(tmp, "airchatd")
	fakeTUI := filepath.Join(tmp, "airchat-tui")
	outTar := filepath.Join(tmp, "airchat.apkovl.tar.gz")

	if err := os.WriteFile(fakeDaemon, []byte("ELF-DAEMON"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fakeTUI, []byte("ELF-TUI"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Build using relative path to repo overlay
	overlay := filepath.Join("..", "..", "os", "alpine", "overlay")
	origArgs := os.Args
	defer func() { os.Args = origArgs }()

	os.Args = []string{
		"mkapkovl",
		"-overlay", overlay,
		"-airchatd", fakeDaemon,
		"-tui", fakeTUI,
		"-out", outTar,
	}
	main()

	f, err := os.Open(outTar)
	if err != nil {
		t.Fatalf("open out: %v", err)
	}
	defer f.Close()
	gr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatalf("gzip reader: %v", err)
	}
	defer gr.Close()

	tr := tar.NewReader(gr)
	entries := map[string]tar.Header{}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("tar next: %v", err)
		}
		entries[hdr.Name] = *hdr
		if strings.HasSuffix(hdr.Name, ".sh") || strings.HasPrefix(hdr.Name, "etc/init.d/") {
			b, _ := io.ReadAll(tr)
			if bytes.Contains(b, []byte("\r\n")) {
				t.Fatalf("CRLF found in %s", hdr.Name)
			}
			if hdr.Mode != 0o755 {
				t.Fatalf("expected 0755 on %s, got %o", hdr.Name, hdr.Mode)
			}
		}
	}

	required := []string{
		"usr/local/bin/airchatd",
		"usr/local/bin/airchat-tui",
		"usr/local/bin/airchat-ap-setup.sh",
		"etc/.default_boot_services",
		"etc/init.d/airchat-ap",
		"etc/init.d/airchatd",
		"etc/inittab",
		"etc/apk/world",
		"etc/runlevels/default/airchat-ap",
		"etc/runlevels/default/airchatd",
	}
	for _, req := range required {
		if _, ok := entries[req]; !ok {
			t.Fatalf("missing required archive entry: %s", req)
		}
	}
}
