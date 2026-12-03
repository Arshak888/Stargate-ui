package awgsrc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractPatchesKernelKbuild(t *testing.T) {
	dest := t.TempDir()

	if err := Extract(dest); err != nil {
		t.Fatalf("Extract() error = %v", err)
	}

	kbuildPath := filepath.Join(dest, "src", "Kbuild")
	kbuild, err := os.ReadFile(kbuildPath)
	if err != nil {
		t.Fatalf("read extracted Kbuild: %v", err)
	}
	if !strings.Contains(string(kbuild), "WIREGUARD_VERSION comes from version.h") {
		t.Fatal("extracted Kbuild does not contain the expected version.h note")
	}
	if strings.Contains(string(kbuild), "-D'WIREGUARD_VERSION=") {
		t.Fatal("extracted Kbuild still overrides WIREGUARD_VERSION")
	}

	versionPath := filepath.Join(dest, "src", "version.h")
	version, err := os.ReadFile(versionPath)
	if err != nil {
		t.Fatalf("read extracted version.h: %v", err)
	}
	if !strings.Contains(string(version), ProtocolVersion) {
		t.Fatalf("version.h does not contain protocol version %q", ProtocolVersion)
	}
}
