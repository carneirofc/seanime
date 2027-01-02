package handlers

import (
	"seanime/internal/util"

	"github.com/labstack/echo/v4"
)

// DiskUsageInfo contains disk usage metrics for a single path.
type DiskUsageInfo struct {
	Path    string  `json:"path"`
	TotalGB float64 `json:"totalGB"`
	UsedGB  float64 `json:"usedGB"`
	FreeGB  float64 `json:"freeGB"`
	UsedPct float64 `json:"usedPct"`
	FreePct float64 `json:"freePct"`
}

// LibraryDiskUsageResponse holds disk usage info for all library paths.
type LibraryDiskUsageResponse struct {
	Paths []DiskUsageInfo `json:"paths"`
}

// HandleGetLibraryDiskUsage
//
//	@summary returns disk usage for all configured library paths.
//	@desc Returns total, used, and free disk space (in GB and percent) for each configured library path.
//	@route /api/v1/library/disk-usage [GET]
//	@returns handlers.LibraryDiskUsageResponse
func (h *Handler) HandleGetLibraryDiskUsage(c echo.Context) error {
	if err := h.guardStrictLocalOnlyAction(c); err != nil {
		return err
	}

	result := LibraryDiskUsageResponse{Paths: []DiskUsageInfo{}}

	if h.App.Settings == nil {
		return h.RespondWithData(c, result)
	}

	lib := h.App.Settings.GetLibrary()

	seen := map[string]bool{}
	var paths []string
	if lib.LibraryPath != "" {
		seen[lib.LibraryPath] = true
		paths = append(paths, lib.LibraryPath)
	}
	for _, p := range lib.LibraryPaths {
		if p != "" && !seen[p] {
			seen[p] = true
			paths = append(paths, p)
		}
	}

	for _, path := range paths {
		info, err := getPathDiskUsage(path)
		if err != nil {
			continue
		}
		result.Paths = append(result.Paths, info)
	}

	return h.RespondWithData(c, result)
}

func getPathDiskUsage(path string) (DiskUsageInfo, error) {
	space, err := util.ReadDiskSpace(path)
	if err != nil {
		return DiskUsageInfo{}, err
	}
	totalBytes, freeBytes := space.Total, space.Free

	const gb = float64(1 << 30)
	totalGB := float64(totalBytes) / gb
	freeGB := float64(freeBytes) / gb
	usedGB := totalGB - freeGB

	usedPct, freePct := 0.0, 0.0
	if totalBytes > 0 {
		usedPct = float64(totalBytes-freeBytes) / float64(totalBytes) * 100
		freePct = float64(freeBytes) / float64(totalBytes) * 100
	}

	return DiskUsageInfo{
		Path:    path,
		TotalGB: totalGB,
		UsedGB:  usedGB,
		FreeGB:  freeGB,
		UsedPct: usedPct,
		FreePct: freePct,
	}, nil
}
