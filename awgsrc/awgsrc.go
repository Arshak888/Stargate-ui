// Package awgsrc embeds the pinned official AmneziaWG Linux kernel-module source tree.
// The module is fetched as a Git submodule at the exact upstream commit recorded by the
// repository, then embedded into the panel binary by build.sh after submodule initialization.
package awgsrc

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed all:src
var srcFS embed.FS

// Version is the DKMS package version from the upstream dkms.conf. It remains 1.0.0
// even though the protocol implementation is AmneziaWG 3.1.
const Version = "1.0.0"

// ProtocolVersion is the upstream module version in src/version.h.
const ProtocolVersion = "3.1.20261113-02"

// Extract writes the embedded module source tree into destDir. The caller then runs
// make dkms-install and registers/builds/installs it through DKMS.
func Extract(destDir string) error {
	sub, err := fs.Sub(srcFS, "src")
	if err != nil {
		return err
	}
	return fs.WalkDir(sub, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(destDir, path)
		if d.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, err := fs.ReadFile(sub, path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0644)
	})
}
