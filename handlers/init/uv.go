// SPDX-FileCopyrightText: © 2026 DSLab - Fondazione Bruno Kessler
//
// SPDX-License-Identifier: Apache-2.0

package initialize

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/charmbracelet/x/term"
)

// The uv release dhcli downloads when uv is not on PATH and the venv cannot be created without
// it, with the SHA-256 of its archive per platform. To update it, take the checksums from the
// release: curl -sL https://github.com/astral-sh/uv/releases/download/<version>/uv-<target>.tar.gz.sha256
const managedUVVersion = "0.14.0"

// managedUVTargets maps GOOS/GOARCH to the uv build and the checksum of its archive. The musl
// builds are static, so they run on any Linux.
var managedUVTargets = map[string]struct{ target, sha256 string }{
	"linux/amd64":  {"x86_64-unknown-linux-musl", "faea6f7a44be208b108a0356a889cad02491e558920276c8622cf8c9d2caca08"},
	"linux/arm64":  {"aarch64-unknown-linux-musl", "b2e6fd5c9810c7a510850c23d53b673c46c38cbdf88c20c20a4e2f2fcc6c699c"},
	"darwin/amd64": {"x86_64-apple-darwin", "07fdb9ee2c47f75a690aa112499a47795d16f4d4c6003e1fb039d129a7f75f45"},
	"darwin/arm64": {"aarch64-apple-darwin", "9f29a3f22aff771cb5695eb5e3f77e359177e6d09ea0278b0aa3928ec6b63fb1"},
}

const (
	uvInstallHint     = "Install uv: https://docs.astral.sh/uv/getting-started/installation/"
	maxUVArchiveBytes = 200 << 20
)

// dataDir is the directory dhcli owns for what it downloads: the managed uv and the Pythons
// it installs. It is $XDG_DATA_HOME/dhcli, by default ~/.local/share/dhcli, or
// ~/Library/Application Support/dhcli on macOS.
func dataDir() (string, error) {
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return filepath.Join(d, "dhcli"), nil
	}
	if runtime.GOOS == "darwin" {
		d, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(d, "dhcli"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "dhcli"), nil
}

// managedUVPath returns where the managed uv is kept, or "" if the platform has no uv build or
// there is no data directory.
func managedUVPath() string {
	if _, ok := managedUVTargets[runtime.GOOS+"/"+runtime.GOARCH]; !ok {
		return ""
	}
	dir, err := dataDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "uv", managedUVVersion, "uv")
}

// findUV returns the uv on PATH, else the managed uv if it was downloaded, else "".
func findUV() string {
	if path, err := exec.LookPath("uv"); err == nil {
		return path
	}
	if path := managedUVPath(); path != "" {
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path
		}
	}
	return ""
}

// uvCommand returns a uv command. The managed uv installs Pythons in dhcli's data directory;
// a uv on PATH keeps the user's own settings.
func uvCommand(uvExe string, args ...string) *exec.Cmd {
	cmd := exec.Command(uvExe, args...)
	if uvExe == managedUVPath() {
		if dir, err := dataDir(); err == nil {
			cmd.Env = append(os.Environ(), "UV_PYTHON_INSTALL_DIR="+filepath.Join(dir, "python"))
		}
	}
	return cmd
}

// offerUV is called when the venv cannot be created without uv, for cause. In a terminal it asks
// to download uv for dhcli's own use and returns its path; otherwise, or when declined, it
// returns cause with how to get uv.
func offerUV(cause error) (string, error) {
	path := managedUVPath()
	if path == "" {
		return "", fmt.Errorf("%w\n%s", cause, uvInstallHint)
	}
	if !term.IsTerminal(os.Stdin.Fd()) {
		return "", fmt.Errorf("%w\n%s, or run dhcli init in a terminal to let it download uv for its own use", cause, uvInstallHint)
	}
	log.Printf("%v", cause)
	if !promptYesNo(fmt.Sprintf("uv can create the venv instead, with a supported Python. Download uv %s to %s, for dhcli's use only? Y/n", managedUVVersion, filepath.Dir(path))) {
		return "", fmt.Errorf("%w\n%s", cause, uvInstallHint)
	}
	if err := downloadUV(path); err != nil {
		return "", fmt.Errorf("download uv: %w", err)
	}
	return path, nil
}

// downloadUV downloads the managed uv release for this platform, checks its archive against the
// known checksum and puts the uv executable at path.
func downloadUV(path string) error {
	t := managedUVTargets[runtime.GOOS+"/"+runtime.GOARCH]
	url := fmt.Sprintf("https://github.com/astral-sh/uv/releases/download/%s/uv-%s.tar.gz", managedUVVersion, t.target)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	log.Printf("Downloading %s", url)
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %s", url, resp.Status)
	}

	archive, err := os.CreateTemp(dir, ".uv-*.tar.gz")
	if err != nil {
		return err
	}
	defer os.Remove(archive.Name())
	defer archive.Close()
	hash := sha256.New()
	n, err := io.Copy(io.MultiWriter(archive, hash), io.LimitReader(resp.Body, maxUVArchiveBytes+1))
	if err != nil {
		return err
	}
	if n > maxUVArchiveBytes {
		return fmt.Errorf("%s exceeds %d bytes", url, maxUVArchiveBytes)
	}
	if got := hex.EncodeToString(hash.Sum(nil)); got != t.sha256 {
		return fmt.Errorf("checksum mismatch for %s: got %s, want %s", url, got, t.sha256)
	}
	if _, err := archive.Seek(0, io.SeekStart); err != nil {
		return err
	}

	if err := extractUV(archive, path); err != nil {
		return err
	}
	log.Printf("uv %s installed at %s", managedUVVersion, path)
	return nil
}

// extractUV writes the uv executable of a release archive to path.
func extractUV(archive io.Reader, path string) error {
	gz, err := gzip.NewReader(archive)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return errors.New("no uv executable in the archive")
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg || filepath.Base(h.Name) != "uv" {
			continue
		}
		tmp, err := os.CreateTemp(filepath.Dir(path), ".uv-*")
		if err != nil {
			return err
		}
		defer os.Remove(tmp.Name())
		if _, err := io.Copy(tmp, io.LimitReader(tr, maxUVArchiveBytes)); err != nil {
			tmp.Close()
			return err
		}
		if err := tmp.Close(); err != nil {
			return err
		}
		if err := os.Chmod(tmp.Name(), 0o755); err != nil {
			return err
		}
		return os.Rename(tmp.Name(), path)
	}
}
