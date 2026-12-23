package updater

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// ErrSelfUpdateUnsupported is returned when the running executable is owned by something
// other than the self-updater: a package manager, an AppImage or a container image.
var ErrSelfUpdateUnsupported = errors.New("self-update is not available for this installation")

// packageManagerDirs are the directories Linux packages install executables into.
// /usr/local and /opt are not listed: they also hold what an administrator put there.
var packageManagerDirs = []string{"/usr/bin", "/usr/sbin", "/usr/lib", "/bin", "/sbin", "/nix/store"}

// containerMarkers are files the container runtimes create at the root of a container.
var containerMarkers = []string{"/.dockerenv", "/run/.containerenv"}

// checkSelfUpdateSupported reports why the executable at exePath must not replace itself,
// or nil if it can. The returned errors wrap ErrSelfUpdateUnsupported and say how to update.
func checkSelfUpdateSupported(exePath string) error {
	if exePath == "" {
		return fmt.Errorf("%w: could not resolve the path of the running executable", ErrSelfUpdateUnsupported)
	}

	exeDir := filepath.Dir(exePath)

	if runtime.GOOS == "linux" {
		// APPIMAGE and APPDIR are inherited by every process an AppImage starts, a terminal
		// included, so they only count when the executable is inside the mounted image.
		if appImage := os.Getenv("APPIMAGE"); appImage != "" && isInDir(exePath, os.Getenv("APPDIR")) {
			return fmt.Errorf("%w: it runs from an AppImage; download the new AppImage and replace %s",
				ErrSelfUpdateUnsupported, appImage)
		}

		for _, dir := range packageManagerDirs {
			if isInDir(exePath, dir) {
				return fmt.Errorf("%w: %s belongs to a system package; update it with your package manager",
					ErrSelfUpdateUnsupported, exePath)
			}
		}

		// Only the image's own install location: distrobox and toolbox shells are
		// containers too, and run binaries from the user's real home directory.
		if exeDir == "/usr/local/bin" && anyFileExists(containerMarkers) {
			return fmt.Errorf("%w: it runs in a container; pull the new image and recreate the container",
				ErrSelfUpdateUnsupported)
		}
	}

	// The update renames the executable and writes its replacement next to it.
	probe, err := os.CreateTemp(exeDir, ".seanime-update-*")
	if err != nil {
		return fmt.Errorf("%w: %s is not writable; update Seanime the way it was installed",
			ErrSelfUpdateUnsupported, exeDir)
	}
	_ = probe.Close()
	_ = os.Remove(probe.Name())

	return nil
}

func isInDir(path, dir string) bool {
	if dir == "" {
		return false
	}
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func anyFileExists(paths []string) bool {
	for _, path := range paths {
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}
