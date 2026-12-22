package virtual

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestIsSocketPath(t *testing.T) {
	tmpDir := t.TempDir()

	regularFile := filepath.Join(tmpDir, "regular")
	if err := os.WriteFile(regularFile, []byte("x"), 0o600); err != nil {
		t.Fatalf("write regular file: %v", err)
	}
	if isSocketPath(regularFile) {
		t.Error("expected regular file not to be detected as a socket")
	}
	if isSocketPath(filepath.Join(tmpDir, "missing")) {
		t.Error("expected missing path not to be detected as a socket")
	}

	sockPath := filepath.Join(tmpDir, "pipewire.sock")
	listener, err := net.Listen("unix", sockPath)
	if err != nil {
		t.Fatalf("listen unix socket: %v", err)
	}
	defer func() {
		_ = listener.Close()
	}()

	if !isSocketPath(sockPath) {
		t.Error("expected Unix socket path to be detected as a socket")
	}
}

func TestHasLoadedModule(t *testing.T) {
	sample := "snd_hda_intel 61440 2 - Live 0x0\nv4l2loopback 53248 0 - Live 0x0\n"
	if !hasLoadedModule(sample, "v4l2loopback") {
		t.Error("expected v4l2loopback to be detected in /proc/modules sample")
	}
	if hasLoadedModule(sample, "v4l2") {
		t.Error("expected partial prefix not to match module name")
	}
	if hasLoadedModule("", "v4l2loopback") {
		t.Error("expected empty /proc/modules not to match")
	}
}
