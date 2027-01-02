package handlers

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"seanime/internal/util"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"
)

// HandleVideoCoreInSightGetCharacterDetails
//
//	@summary returns the character details.
//	@param malId - int - true - "The MAL character ID"
//	@returns videocore.InSightCharacterDetails
//	@route /api/v1/videocore/insight/character/{malId} [GET]
func (h *Handler) HandleVideoCoreInSightGetCharacterDetails(c echo.Context) error {
	malId, err := strconv.Atoi(c.Param("malId"))
	if err != nil {
		return h.RespondWithError(c, err)
	}

	ret, err := h.App.VideoCore.InSight().GetCharacterInfo(malId)
	if err != nil {
		return h.RespondWithError(c, err)
	}

	return h.RespondWithData(c, ret)
}

// HandleVideoCoreSaveScreenshot
//
//	@summary saves a screenshot to a local directory.
//	@route /api/v1/videocore/screenshot [POST]
//	@returns bool
func (h *Handler) HandleVideoCoreSaveScreenshot(c echo.Context) error {
	type body struct {
		Dir        string `json:"dir"`
		Filename   string `json:"filename"`
		Base64Data string `json:"base64Data"`
	}

	var req body
	if err := c.Bind(&req); err != nil {
		return h.RespondWithError(c, err)
	}

	if req.Dir == "" || req.Filename == "" || req.Base64Data == "" {
		return h.RespondWithError(c, fmt.Errorf("missing required fields"))
	}

	if filepath.Base(req.Filename) != req.Filename {
		return h.RespondWithError(c, fmt.Errorf("filename must not contain a path"))
	}

	settings, err := h.App.Database.GetSettings()
	if err != nil {
		return h.RespondWithError(c, err)
	}
	if err := h.guardPrivilegedMediaPlayer(c, settings); err != nil {
		return err
	}
	// The write is pinned to the configured folder below; changing that folder is a
	// privileged settings mutation (privilegedSettingsChanged).
	dir := settings.GetMediaPlayer().ScreenshotDir
	if dir == "" {
		return h.RespondWithError(c, fmt.Errorf("set a screenshot folder in settings first"))
	}
	dir = util.ResolvePhysicalPath(dir)
	if !util.IsSameDir(util.ResolvePhysicalPath(req.Dir), dir) {
		return h.RespondWithError(c, fmt.Errorf("screenshots must be saved to the configured folder"))
	}
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err == nil {
			dir = filepath.Join(home, dir)
		} else {
			absDir, err := filepath.Abs(dir)
			if err == nil {
				dir = absDir
			}
		}
	}
	dir = filepath.Clean(dir)

	if err := h.guardStrictFilesystemPath(c, dir); err != nil {
		return err
	}

	data, err := base64.StdEncoding.DecodeString(req.Base64Data)
	if err != nil {
		return h.RespondWithError(c, fmt.Errorf("failed to decode base64 data: %w", err))
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return h.RespondWithError(c, fmt.Errorf("failed to create directory: %w", err))
	}

	root, err := os.OpenRoot(dir)
	if err != nil {
		return h.RespondWithError(c, fmt.Errorf("failed to open screenshot directory: %w", err))
	}
	defer func() { _ = root.Close() }()
	if err := writeScreenshot(root, req.Filename, data); err != nil {
		return h.RespondWithError(c, fmt.Errorf("failed to write file: %w", err))
	}

	return h.RespondWithData(c, true)
}

// writeScreenshot never replaces a file: a name that is taken gets a number.
func writeScreenshot(root *os.Root, filename string, data []byte) error {
	ext := filepath.Ext(filename)
	name := filename
	for n := 2; ; n++ {
		file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err == nil {
			_, err = file.Write(data)
			if err = errors.Join(err, file.Close()); err != nil {
				_ = root.Remove(name)
			}
			return err
		}
		if !errors.Is(err, os.ErrExist) {
			return err
		}
		if info, statErr := root.Lstat(name); statErr == nil && !info.Mode().IsRegular() {
			return err
		}
		name = fmt.Sprintf("%s_%d%s", strings.TrimSuffix(filename, ext), n, ext)
	}
}
