package goja_runtime

import (
	"testing"
	"time"

	"github.com/dop251/goja"
	"github.com/stretchr/testify/require"
)

func TestBacktrackingRegexpIsStopped(t *testing.T) {
	t.Parallel()
	start := time.Now()
	result, err := goja.New().RunString(`
		let name = "none"
		try { /^(a+)+$/.test("a".repeat(60) + "!") } catch (e) { name = e.name }
		name
	`)
	require.NoError(t, err)
	require.Equal(t, "RangeError", result.String())
	require.Less(t, time.Since(start), 3*regexpTimeout)
}
