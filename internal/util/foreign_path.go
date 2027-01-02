package util

import (
	"regexp"
	"runtime"
)

var windowsPath = regexp.MustCompile(`^(?:[A-Za-z]:[\\/]|\\\\)`)

// IsForeignPath reports whether a stored path or pipe name can only belong to another operating system, which happens
// when a data directory is moved from Windows: `C:\...`, `\\server\share` and `\\.\pipe\...` mean nothing elsewhere.
// The opposite is not detected, because Windows accepts paths that begin with a slash.
func IsForeignPath(path string) bool {
	return runtime.GOOS != "windows" && windowsPath.MatchString(path)
}
