package constants

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The updater ranks builds by this version, and the release workflow only accepts tags of
// the same shape (docs/DISTRIBUTION.md, "Versioning").
func TestVersionIsForkVersion(t *testing.T) {
	assert.Regexp(t, regexp.MustCompile(`^\d+\.\d+\.\d+-fork\.[1-9]\d*$`), Version)
}
