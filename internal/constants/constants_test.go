package constants

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// The updater ranks builds by Version, and the release workflow only accepts tags of the
// same form (docs/DISTRIBUTION.md, "Versioning"). Majors below 4 are upstream's.
func TestVersionForm(t *testing.T) {
	assert.Regexp(t, `^([4-9]|[1-9]\d+)\.\d+\.\d+(-rc\.[1-9]\d*)?$`, Version)
	assert.Regexp(t, `^\d+\.\d+\.\d+$`, UpstreamVersion)
}
