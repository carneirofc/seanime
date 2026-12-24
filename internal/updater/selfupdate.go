package updater

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"seanime/internal/constants"
	"seanime/internal/util"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/rs/zerolog"
	"github.com/samber/lo"
	"github.com/samber/mo"
)

const (
	tempReleaseDir = "seanime_new_release"
	backupDirName  = "backup_restore_if_failed"
	oldFileSuffix  = ".old"
)

type (
	SelfUpdater struct {
		logger          *zerolog.Logger
		breakLoopCh     chan struct{}
		startOnce       sync.Once
		originalExePath mo.Option[string]
		updater         *Updater
		fallbackDest    string

		tmpExecutableName string
	}
)

func NewSelfUpdater() *SelfUpdater {
	logger := util.NewLogger()
	ret := &SelfUpdater{
		logger:          logger,
		breakLoopCh:     make(chan struct{}),
		originalExePath: mo.None[string](),
		updater:         New(constants.Version, logger, nil),
	}

	ret.tmpExecutableName = "seanime.exe.old"
	switch runtime.GOOS {
	case "windows":
		ret.tmpExecutableName = "seanime.exe.old"
	default:
		ret.tmpExecutableName = "seanime.old"
	}

	go func() {
		if exePath := getExePath(); exePath != "" {
			removeReplacedFiles(filepath.Dir(exePath))
		}
	}()

	return ret
}

// removeReplacedFiles deletes what a previous update renamed out of the way. Windows cannot
// delete an executable while it runs, so its old version is only removable on the next start.
// The names are spelled out because the directory may hold the user's own files too
// (~/.local/bin, a downloads folder).
func removeReplacedFiles(dir string) {
	for _, name := range []string{"seanime.old", "seanime.exe.old", "LICENSE.old"} {
		_ = os.Remove(filepath.Join(dir, name))
	}
}

// Started returns a channel that will be closed when the app loop should be broken
func (su *SelfUpdater) Started() <-chan struct{} {
	return su.breakLoopCh
}

// Supported returns an error explaining how to update instead when this installation cannot
// replace its own executable.
func (su *SelfUpdater) Supported() error {
	return checkSelfUpdateSupported(getExePath())
}

// StartSelfUpdate stops the app loop so that Run can replace the executable. When the
// installation cannot update itself the server is left running.
func (su *SelfUpdater) StartSelfUpdate(fallbackDestination string, releaseChannel string) {
	if err := su.Supported(); err != nil {
		su.logger.Error().Err(err).Msg("selfupdate: Update not started")
		return
	}

	su.startOnce.Do(func() {
		su.fallbackDest = fallbackDestination
		if releaseChannel != "" {
			su.updater.UpdateChannel = releaseChannel
		}
		close(su.breakLoopCh)
	})
}

// recover will just print a message and attempt to download the latest release
func (su *SelfUpdater) recover(assetUrl string) {

	if su.originalExePath.IsAbsent() {
		return
	}

	if su.fallbackDest != "" {
		su.logger.Info().Str("dest", su.fallbackDest).Msg("selfupdate: Attempting to download the latest release")
		_, _ = su.updater.DownloadLatestRelease(assetUrl, su.fallbackDest)
	}

	su.logger.Error().Msg("selfupdate: Failed to install update. Update downloaded to 'seanime_new_release'")
}

func getExePath() string {
	exe, err := os.Executable() // /path/to/seanime.exe
	if err != nil {
		return ""
	}
	exePath, err := filepath.EvalSymlinks(exe) // /path/to/seanime.exe
	if err != nil {
		return ""
	}

	return exePath
}

func (su *SelfUpdater) Run() error {

	exePath := getExePath()

	if err := checkSelfUpdateSupported(exePath); err != nil {
		su.logger.Error().Err(err).Msg("selfupdate: Cannot update")
		return err
	}

	su.originalExePath = mo.Some(exePath)

	exeDir := filepath.Dir(exePath) // /path/to

	var files []string

	switch runtime.GOOS {
	case "windows":
		files = []string{
			"seanime.exe",
			"LICENSE",
		}
	default:
		files = []string{
			"seanime",
			"LICENSE",
		}
	}

	// Get the new assets
	su.logger.Info().Msg("selfupdate: Fetching latest release info")

	// Get the latest release
	release, err := su.updater.GetLatestRelease(su.updater.UpdateChannel)
	if err != nil {
		su.logger.Error().Err(err).Msg("selfupdate: Failed to get latest release")
		return err
	}

	// Find the asset
	assetName := su.updater.GetReleaseName(release.Version)
	asset, ok := lo.Find(release.Assets, func(asset ReleaseAsset) bool {
		return asset.Name == assetName
	})
	if !ok {
		su.logger.Error().Str("asset", assetName).Msg("selfupdate: Asset not found")
		return fmt.Errorf("release %s has no asset named %s", release.TagName, assetName)
	}

	su.logger.Info().Msg("selfupdate: Downloading latest release")

	// An interrupted update leaves its directory behind, and extraction refuses an existing one
	_ = os.RemoveAll(filepath.Join(exeDir, tempReleaseDir))

	// Download the asset to exeDir/seanime_new_release
	newReleaseDir, err := su.updater.DownloadLatestReleaseN(asset.BrowserDownloadUrl, exeDir, tempReleaseDir)
	if err != nil {
		su.logger.Error().Err(err).Msg("selfupdate: Failed to download latest release")
		return err
	}

	// DEVNOTE: Past this point, the application will be broken
	// Use "recover" to attempt to recover the application

	su.logger.Info().Msg("selfupdate: Creating backup")

	// Delete the backup directory if it exists
	_ = os.RemoveAll(filepath.Join(exeDir, backupDirName))
	// Create the backup directory
	backupDir := filepath.Join(exeDir, backupDirName)
	_ = os.MkdirAll(backupDir, 0755)

	// Backup the current assets
	// Copy the files to the backup directory
	// seanime.exe + /backup_restore_if_failed/seanime.exe
	// LICENSE + /backup_restore_if_failed/LICENSE
	for _, file := range files {
		// We don't check for errors here because we don't want to stop the update process if LICENSE is not found for example
		_ = copyFile(filepath.Join(exeDir, file), filepath.Join(backupDir, file))
	}

	su.logger.Info().Msg("selfupdate: Replacing assets")
	time.Sleep(2 * time.Second)

	replaced, err := su.installRelease(newReleaseDir, exeDir, files[0], 30*time.Second)
	if err != nil {
		su.logger.Error().Err(err).Msg("selfupdate: Failed to install the new release")
		su.recover(asset.BrowserDownloadUrl)
		return err
	}

	_ = os.Chmod(su.originalExePath.MustGet(), 0755)

	// Delete the new release directory
	_ = os.RemoveAll(newReleaseDir)

	// Start the new executable
	su.logger.Info().Msg("selfupdate: Starting new executable")

	switch runtime.GOOS {
	case "windows":
		err = openWindows(su.originalExePath.MustGet())
	case "darwin":
		err = openMacOS(su.originalExePath.MustGet())
	case "linux":
		err = openLinux(su.originalExePath.MustGet())
	default:
		su.logger.Fatal().Msg("selfupdate: Unsupported platform")
	}

	// Remove .old files (will fail on Windows for executable)
	for _, target := range replaced {
		_ = os.Remove(target + oldFileSuffix)
	}

	// Remove the backup directory
	_ = os.RemoveAll(backupDir)

	os.Exit(0)
	return nil
}

func openWindows(path string) error {
	cmd := util.NewCmd("cmd", "/c", "start", "cmd", "/k", path)
	return cmd.Start()
}

func openMacOS(path string) error {
	script := fmt.Sprintf(`
    tell application "Terminal"
        do script "%s"
        activate
    end tell`, path)
	cmd := exec.Command("osascript", "-e", script)
	return cmd.Start()
}

func openLinux(path string) error {
	// Replace the current process with the updated executable
	return syscall.Exec(path, withoutUpdateFlag(os.Args), os.Environ())
}

// withoutUpdateFlag drops every spelling the flag package accepts for -update. Keeping one
// would make the new executable update itself again, forever.
func withoutUpdateFlag(args []string) []string {
	return lo.Reject(args, func(arg string, i int) bool {
		if i == 0 || !strings.HasPrefix(arg, "-") {
			return false
		}
		name, _, _ := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(arg, "-"), "-"), "=")
		return name == "update"
	})
}

// installRelease copies the files of newReleaseDir into exeDir, renaming each file it replaces
// to "<name>.old" first. On an error everything it changed is undone, so the previous version
// can still be started. It returns the paths it replaced, whose ".old" files are left to the caller.
//
// exeName must exist on both sides. Renaming it is tried again after retryDelay, because on
// Windows another process can briefly hold a lock on it.
func (su *SelfUpdater) installRelease(newReleaseDir, exeDir, exeName string, retryDelay time.Duration) (replaced []string, err error) {
	for _, dir := range []string{newReleaseDir, exeDir} {
		if _, err := os.Stat(filepath.Join(dir, exeName)); err != nil {
			return nil, err
		}
	}

	var created []string
	defer func() {
		if err == nil {
			return
		}
		if undoErr := undoInstall(replaced, created); undoErr != nil {
			err = errors.Join(err, fmt.Errorf("could not restore the previous version, a copy is in %s: %w",
				filepath.Join(exeDir, backupDirName), undoErr))
		} else {
			su.logger.Info().Msg("selfupdate: Restored the previous version")
		}
		replaced = nil
	}()

	err = filepath.WalkDir(newReleaseDir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(newReleaseDir, path)
		if err != nil {
			return err
		}
		target := filepath.Join(exeDir, rel)

		_, statErr := os.Lstat(target)
		exists := statErr == nil
		if statErr != nil && !errors.Is(statErr, fs.ErrNotExist) {
			return statErr
		}

		if entry.IsDir() {
			if exists {
				return nil
			}
			created = append(created, target)
			return os.Mkdir(target, 0755)
		}

		if !exists {
			created = append(created, target)
			return copyFile(path, target)
		}

		err = os.Rename(target, target+oldFileSuffix)
		if err != nil && rel == exeName {
			su.logger.Warn().Err(err).Dur("retryIn", retryDelay).Msg("selfupdate: Failed to rename the executable, trying again")
			time.Sleep(retryDelay)
			err = os.Rename(target, target+oldFileSuffix)
		}
		if err != nil {
			return err
		}
		replaced = append(replaced, target)
		return copyFile(path, target)
	})

	return replaced, err
}

// undoInstall puts the replaced files back and deletes the created ones, partly written files
// included. It carries on after an error to restore as much as it can.
func undoInstall(replaced, created []string) error {
	var errs []error
	for _, target := range replaced {
		errs = append(errs, os.Rename(target+oldFileSuffix, target))
	}
	// Backwards, so that a directory is empty when its turn comes
	for _, target := range slices.Backward(created) {
		if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// copyFile copies a single file from src to dst
func copyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	// Create destination directory if it does not exist
	if err = os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}

	destinationFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	if _, err = io.Copy(destinationFile, sourceFile); err != nil {
		_ = destinationFile.Close()
		return err
	}

	// A full disk can surface only here
	return destinationFile.Close()
}
