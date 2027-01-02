//go:build linux && !nosystray

package server

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"seanime/internal/core"
	"seanime/internal/util"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/stretchr/testify/require"
)

const (
	trayLogEnv  = "SEANIME_TEST_TRAY_LOG"
	trayLoopEnv = "SEANIME_TEST_TRAY_LOOP"
)

// TestTrayProcess is not a test of its own: the others run it as a separate process, because
// the library keeps its state in globals and quitting the tray ends the process.
func TestTrayProcess(t *testing.T) {
	logPath := os.Getenv(trayLogEnv)
	if logPath == "" {
		t.Skip("run by the tray tests")
	}
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	require.NoError(t, err)
	log.Logger = *util.NewLogger()

	app := &core.App{Config: &core.Config{}}
	app.Config.Server.Host = "127.0.0.1"
	app.Config.Server.Port = 43997
	app.OnFlushLogs = func() { util.WriteGlobalLogBufferToFile(logFile) }

	runTray(app, func() {
		log.Info().Msg("test: app loop started")
		if os.Getenv(trayLoopEnv) == "return" {
			return
		}
		select {}
	})
}

// trayCommand prepares a process that shows the tray on the given bus. Its opener writes the
// URL to openedPath and then hangs, like one that runs the browser in the foreground.
func trayCommand(t *testing.T, bus string) (cmd *exec.Cmd, logPath, openedPath string) {
	t.Helper()
	dir := t.TempDir()
	logPath = filepath.Join(dir, "seanime.log")
	openedPath = filepath.Join(dir, "opened")
	opener := "#!/bin/sh\necho \"$1\" >>'" + openedPath + "'\nexec /bin/sleep 5\n"
	require.NoError(t, os.WriteFile(filepath.Join(dir, "xdg-open"), []byte(opener), 0700))

	cmd = exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestTrayProcess$")
	cmd.Env = append(os.Environ(), trayLogEnv+"="+logPath, "DBUS_SESSION_BUS_ADDRESS="+bus, "PATH="+dir)
	return cmd, logPath, openedPath
}

func TestTrayEndsCleanlyWithoutSessionBus(t *testing.T) {
	cmd, logPath, _ := trayCommand(t, "unix:path=/nonexistent/bus")
	cmd.Env = append(cmd.Env, trayLoopEnv+"=return")

	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))

	logged, err := os.ReadFile(logPath)
	require.NoError(t, err)
	require.Contains(t, string(logged), "app loop started")
	require.Contains(t, string(logged), "Quit system tray")
}

func TestTrayOnSessionBus(t *testing.T) {
	for _, tool := range []string{"dbus-daemon", "dbus-send"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skip(tool + " is not installed")
		}
	}

	// A bus of its own, so that no icon appears on the desktop of whoever runs the test.
	daemon := exec.CommandContext(t.Context(), "dbus-daemon", "--session", "--nofork", "--print-address")
	stdout, err := daemon.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, daemon.Start())
	t.Cleanup(func() { _ = daemon.Process.Kill(); _ = daemon.Wait() })
	bus, err := bufio.NewReader(stdout).ReadString('\n')
	require.NoError(t, err)
	bus = strings.TrimSpace(bus)

	cmd, logPath, openedPath := trayCommand(t, bus)
	require.NoError(t, cmd.Start())
	t.Cleanup(func() { _ = cmd.Process.Kill() })

	send := func(path, method string, args ...string) (string, error) {
		args = append([]string{"--bus=" + bus, "--print-reply", "--reply-timeout=2000",
			"--dest=org.kde.StatusNotifierItem-" + strconv.Itoa(cmd.Process.Pid) + "-1", path, method}, args...)
		out, err := exec.CommandContext(t.Context(), "dbus-send", args...).CombinedOutput()
		return string(out), err
	}
	property := func(name string) (string, error) {
		return send("/StatusNotifierItem", "org.freedesktop.DBus.Properties.Get",
			"string:org.kde.StatusNotifierItem", "string:"+name)
	}

	require.Eventually(t, func() bool {
		_, err := property("Id")
		return err == nil
	}, 10*time.Second, 50*time.Millisecond, "the tray did not register")

	id, err := property("Id")
	require.NoError(t, err, id)
	require.Contains(t, id, `string "Seanime"`)
	isMenu, err := property("ItemIsMenu")
	require.NoError(t, err, isMenu)
	require.Contains(t, isMenu, "boolean false")

	// The opener is still running when Activate has to answer.
	out, err := send("/StatusNotifierItem", "org.kde.StatusNotifierItem.Activate", "int32:0", "int32:0")
	require.NoError(t, err, out)
	require.Eventually(t, func() bool {
		opened, _ := os.ReadFile(openedPath)
		return string(opened) == "http://127.0.0.1:43997\n"
	}, 5*time.Second, 20*time.Millisecond, "a click did not open the web interface")

	menu, err := send("/StatusNotifierItem/menu", "com.canonical.dbusmenu.GetLayout",
		"int32:0", "int32:-1", "array:string:")
	require.NoError(t, err, menu)
	require.Contains(t, menu, `"Open Seanime"`)

	// Every item starts with its number, and its label follows.
	beforeQuit, _, found := strings.Cut(menu, `"Quit Seanime"`)
	require.True(t, found, menu)
	quitID := strings.Fields(beforeQuit[strings.LastIndex(beforeQuit, "struct {"):])[3]
	out, err = send("/StatusNotifierItem/menu", "com.canonical.dbusmenu.Event",
		"int32:"+quitID, "string:clicked", "variant:string:", "uint32:0")
	require.NoError(t, err, out)
	require.NoError(t, cmd.Wait())

	logged, err := os.ReadFile(logPath)
	require.NoError(t, err)
	require.Contains(t, string(logged), "Quitting system tray")
	require.Contains(t, string(logged), "Quit system tray")
}
