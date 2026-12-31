package plugin

import (
	"seanime/internal/constants"
	"seanime/internal/extension"
	"testing"

	"github.com/dop251/goja"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"
)

func TestPluginsSeeTheUpstreamVersion(t *testing.T) {
	vm, logger := goja.New(), zerolog.Nop()
	(&AppContextImpl{}).BindApp(vm, &logger, &extension.Extension{ID: "test"})

	version, err := vm.RunString("$app.getVersion")
	require.NoError(t, err)
	require.Equal(t, constants.UpstreamVersion, version.Export())
}
