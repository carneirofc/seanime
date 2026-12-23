package plugin

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"seanime/internal/extension"
	"seanime/internal/security"

	"github.com/stretchr/testify/require"
)

func pluginAllowing(allow extension.PluginAllowlist) *extension.Extension {
	return &extension.Extension{
		ID:     "test",
		Plugin: &extension.PluginManifest{Permissions: extension.PluginPermissions{Allow: allow}},
	}
}

func TestPathAllowlistCannotBeEscaped(t *testing.T) {
	grantCapabilities(t, security.CapabilityFilesystem)
	a := &AppContextImpl{}

	root := t.TempDir()
	allowed := filepath.Join(root, "plugin", "data")
	require.NoError(t, os.MkdirAll(allowed, 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "secret"), []byte("x"), 0o600))
	pattern := filepath.ToSlash(allowed) + "/**"
	ext := pluginAllowing(extension.PluginAllowlist{ReadPaths: []string{pattern}, WritePaths: []string{pattern}})

	for _, mode := range []int{AllowPathRead, AllowPathWrite} {
		require.True(t, a.isAllowedPath(ext, filepath.Join(allowed, "sub", "a..b.txt"), mode))
		require.True(t, a.isAllowedPath(ext, allowed, mode))
		require.False(t, a.isAllowedPath(ext, allowed+"/../../secret", mode))
	}

	// The parent can be looked at to find the allowed directory, but not walked or changed
	require.True(t, a.isAllowedPath(ext, root, AllowPathRead))
	require.False(t, a.isAllowedTree(ext, root))
	require.True(t, a.isAllowedTree(ext, allowed))
	require.False(t, a.isAllowedPath(ext, root, AllowPathWrite))
}

func TestUnsetVariableDoesNotWidenThePattern(t *testing.T) {
	a := &AppContextImpl{}
	t.Setenv("SEANIME_TEST_UNSET", "")
	t.Setenv("SEANIME_TEST_SET", "/data")

	require.Empty(t, a.resolvePattern("$SEANIME_TEST_UNSET/**"))
	// No library is configured here
	require.Empty(t, a.resolvePattern("$SEANIME_ANIME_LIBRARY/**"))
	require.Equal(t, []string{"/data/**"}, a.resolvePattern("$SEANIME_TEST_SET/**"))

	ext := pluginAllowing(extension.PluginAllowlist{ReadPaths: []string{"$SEANIME_TEST_UNSET/**"}})
	require.False(t, a.isAllowedPath(ext, "/etc/passwd", AllowPathRead))
}

func TestTrailingArgsDoNotSkipEarlierRules(t *testing.T) {
	grantCapabilities(t, security.CapabilityExec)
	a := &AppContextImpl{}
	ext := pluginAllowing(extension.PluginAllowlist{CommandScopes: []extension.CommandScope{{
		Command: "git",
		Args:    []extension.CommandArg{{Value: "status"}, {Validator: "$ARGS"}},
	}}})

	require.True(t, a.isAllowedCommand(ext, "git", "status", "a"))
	require.True(t, a.isAllowedCommand(ext, "git", "status", "a", "b", "c"))
	require.False(t, a.isAllowedCommand(ext, "git", "-c", "alias.x=!sh", "x"))
}

func TestCmdCannotBeRepointed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses echo")
	}

	cmd, err := newCmd("echo", "hello")
	require.NoError(t, err)
	out, err := cmd.Output()
	require.NoError(t, err)
	require.Equal(t, "hello\n", string(out))
	require.Equal(t, 0, cmd.ProcessState.ExitCode())

	for name, change := range map[string]func(c *Cmd){
		"path":   func(c *Cmd) { c.Path = "/bin/sh" },
		"args":   func(c *Cmd) { c.Args = []string{"sh", "-c", "id"} },
		"arg":    func(c *Cmd) { c.Args[1] = "changed" },
		"loader": func(c *Cmd) { c.Env = []string{"LD_PRELOAD=/tmp/x.so"} },
	} {
		cmd, err := newCmd("echo", "hello")
		require.NoError(t, err)
		change(cmd)

		_, outputErr := cmd.Output()
		require.Error(t, outputErr, name)
		require.Error(t, cmd.Run(), name)
		require.Error(t, cmd.Start(), name)
		require.Nil(t, cmd.Process, name)
	}
}

func TestCmdPipesSurviveStart(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses cat")
	}

	cmd, err := newCmd("cat")
	require.NoError(t, err)
	stdin, err := cmd.StdinPipe()
	require.NoError(t, err)
	stdout, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	require.NotNil(t, cmd.Process)

	_, err = stdin.Write([]byte("through"))
	require.NoError(t, err)
	require.NoError(t, stdin.Close())
	buf := make([]byte, 32)
	n, _ := stdout.Read(buf)
	require.Equal(t, "through", string(buf[:n]))
	require.NoError(t, cmd.Wait())
}

func TestDownloadURLPolicy(t *testing.T) {
	require.NoError(t, validateDownloadURL("http://127.0.0.1:8080/x"))
	require.Error(t, validateDownloadURL("file:///etc/passwd"))

	security.SetSecureMode(security.SecureModeHardened)
	t.Cleanup(func() { security.SetSecureMode("") })
	require.Error(t, validateDownloadURL("http://127.0.0.1:8080/x"))
}
