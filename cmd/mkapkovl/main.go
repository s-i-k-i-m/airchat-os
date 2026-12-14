package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Builds an Alpine Linux .apkovl.tar.gz overlay with exact POSIX permissions,
// LF line endings on scripts/configs, OpenRC runlevel symlinks, and compiled Go binaries.
func main() {
	overlayDir := flag.String("overlay", "os/alpine/overlay", "Overlay root directory")
	airchatdBin := flag.String("airchatd", "", "Path to compiled Linux airchatd binary")
	tuiBin := flag.String("tui", "", "Path to compiled Linux airchat-tui binary")
	outPath := flag.String("out", "dist/airchat.apkovl.tar.gz", "Output apkovl tarball path")
	flag.Parse()

	if *airchatdBin == "" || *tuiBin == "" {
		fmt.Fprintln(os.Stderr, "error: -airchatd and -tui binary paths are required")
		os.Exit(1)
	}

	if err := os.MkdirAll(filepath.Dir(*outPath), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir: %v\n", err)
		os.Exit(1)
	}

	outFile, err := os.Create(*outPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "create %s: %v\n", *outPath, err)
		os.Exit(1)
	}

	gw := gzip.NewWriter(outFile)
	tw := tar.NewWriter(gw)

	now := time.Now()
	seenDirs := map[string]bool{}
	addDir := func(rel string) error {
		rel = strings.Trim(rel, "/")
		if rel == "" || seenDirs[rel] {
			return nil
		}
		parts := strings.Split(rel, "/")
		cur := ""
		for _, p := range parts {
			if cur == "" {
				cur = p
			} else {
				cur += "/" + p
			}
			if seenDirs[cur] {
				continue
			}
			seenDirs[cur] = true
			if err := tw.WriteHeader(&tar.Header{
				Name:     cur + "/",
				Mode:     0o755,
				Typeflag: tar.TypeDir,
				ModTime:  now,
			}); err != nil {
				return err
			}
		}
		return nil
	}

	var files []string
	err = filepath.WalkDir(*overlayDir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		files = append(files, p)
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "walk overlay: %v\n", err)
		os.Exit(1)
	}
	sort.Strings(files)

	for _, full := range files {
		rel, _ := filepath.Rel(*overlayDir, full)
		tarPath := filepath.ToSlash(rel)
		if err := addDir(filepath.ToSlash(filepath.Dir(rel))); err != nil {
			fmt.Fprintf(os.Stderr, "addDir: %v\n", err)
			os.Exit(1)
		}
		data, err := os.ReadFile(full)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read %s: %v\n", full, err)
			os.Exit(1)
		}
		// Ensure Unix LF line endings on all overlay config/init scripts
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))

		mode := int64(0o644)
		if strings.HasPrefix(tarPath, "etc/init.d/") ||
			strings.HasPrefix(tarPath, "usr/local/bin/") ||
			strings.HasSuffix(tarPath, ".sh") {
			mode = 0o755
		}

		if err := tw.WriteHeader(&tar.Header{
			Name:     tarPath,
			Mode:     mode,
			Size:     int64(len(data)),
			Typeflag: tar.TypeReg,
			ModTime:  now,
		}); err != nil {
			fmt.Fprintf(os.Stderr, "write header %s: %v\n", tarPath, err)
			os.Exit(1)
		}
		if _, err := tw.Write(data); err != nil {
			fmt.Fprintf(os.Stderr, "write body %s: %v\n", tarPath, err)
			os.Exit(1)
		}
	}

	// Copy initial default airchat.conf if missing
	exampleConf := filepath.Join(*overlayDir, "etc", "airchat", "airchat.conf.example")
	if b, err := os.ReadFile(exampleConf); err == nil {
		b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
		_ = addDir("etc/airchat")
		_ = tw.WriteHeader(&tar.Header{
			Name:     "etc/airchat/airchat.conf",
			Mode:     0o600,
			Size:     int64(len(b)),
			Typeflag: tar.TypeReg,
			ModTime:  now,
		})
		_, _ = tw.Write(b)
	}

	// Add compiled Go binaries
	addBin := func(src, dst string) error {
		b, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		if err := addDir(filepath.ToSlash(filepath.Dir(dst))); err != nil {
			return err
		}
		if err := tw.WriteHeader(&tar.Header{
			Name:     dst,
			Mode:     0o755,
			Size:     int64(len(b)),
			Typeflag: tar.TypeReg,
			ModTime:  now,
		}); err != nil {
			return err
		}
		_, err = tw.Write(b)
		return err
	}

	if err := addBin(*airchatdBin, "usr/local/bin/airchatd"); err != nil {
		fmt.Fprintf(os.Stderr, "add airchatd: %v\n", err)
		os.Exit(1)
	}
	if err := addBin(*tuiBin, "usr/local/bin/airchat-tui"); err != nil {
		fmt.Fprintf(os.Stderr, "add airchat-tui: %v\n", err)
		os.Exit(1)
	}

	// Create OpenRC runlevel symlinks so services auto-start on boot
	symlinks := []struct {
		link   string
		target string
	}{
		{"etc/runlevels/boot/modules", "/etc/init.d/modules"},
		{"etc/runlevels/boot/sysctl", "/etc/init.d/sysctl"},
		{"etc/runlevels/boot/hostname", "/etc/init.d/hostname"},
		{"etc/runlevels/boot/localmount", "/etc/init.d/localmount"},
		{"etc/runlevels/default/acpid", "/etc/init.d/acpid"},
		{"etc/runlevels/default/airchat-ap", "/etc/init.d/airchat-ap"},
		{"etc/runlevels/default/airchatd", "/etc/init.d/airchatd"},
	}
	for _, sl := range symlinks {
		_ = addDir(filepath.ToSlash(filepath.Dir(sl.link)))
		if err := tw.WriteHeader(&tar.Header{
			Name:     sl.link,
			Linkname: sl.target,
			Typeflag: tar.TypeSymlink,
			Mode:     0o777,
			ModTime:  now,
		}); err != nil {
			fmt.Fprintf(os.Stderr, "symlink %s: %v\n", sl.link, err)
			os.Exit(1)
		}
	}

	// Signal Alpine initramfs-init to register sysinit/boot/shutdown services (devfs, mdev, hwdrivers, modloop, etc.)
	_ = addDir("etc")
	if err := tw.WriteHeader(&tar.Header{
		Name:     "etc/.default_boot_services",
		Mode:     0o644,
		Size:     0,
		Typeflag: tar.TypeReg,
		ModTime:  now,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "write .default_boot_services: %v\n", err)
		os.Exit(1)
	}

	// Ensure runtime/data directories exist
	for _, d := range []string{"var/lib/airchat", "var/lib/misc", "run/airchat"} {
		_ = addDir(d)
	}

	if err := tw.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "close tar: %v\n", err)
		os.Exit(1)
	}
	if err := gw.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "close gzip: %v\n", err)
		os.Exit(1)
	}
	if err := outFile.Close(); err != nil {
		fmt.Fprintf(os.Stderr, "close file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Created Alpine overlay: %s\n", *outPath)
}
