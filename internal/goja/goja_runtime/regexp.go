package goja_runtime

import (
	"time"

	"github.com/dlclark/regexp2/v2"
)

// Goja runs every regular expression on a backtracking engine that Runtime.Interrupt cannot stop.
// Without a limit, a page that triggers a bad pattern keeps a core busy for hours. Scripts get a
// RangeError instead.
const regexpTimeout = 5 * time.Second

func init() {
	regexp2.DefaultMatchTimeout = regexpTimeout
}
