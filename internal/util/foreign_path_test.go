package util

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIsForeignPath(t *testing.T) {
	for _, path := range []string{`\\.\pipe\mpv_ipc`, `C:\Program Files\mpv\mpv.exe`, `d:/mpv/mpv.exe`, `\\nas\tools\mpv.exe`} {
		require.Equal(t, runtime.GOOS != "windows", IsForeignPath(path), path)
	}
	for _, path := range []string{"", "mpv", "/usr/bin/mpv", "/tmp/mpv_socket", "./mpv", "~/bin/mpv", "/opt/C:/mpv", `a\b`} {
		require.False(t, IsForeignPath(path), path)
	}
}
