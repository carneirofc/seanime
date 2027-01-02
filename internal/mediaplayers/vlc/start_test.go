package vlc

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWindowsPathUsesPlatformDefaultElsewhere(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("this path is valid on Windows")
	}
	defaultPath := (&VLC{}).GetExecutablePath()
	require.Equal(t, defaultPath, (&VLC{Path: `C:\Program Files\VideoLAN\VLC\vlc.exe`}).GetExecutablePath())
	require.Equal(t, "/opt/vlc/vlc", (&VLC{Path: "/opt/vlc/vlc"}).GetExecutablePath())
}
