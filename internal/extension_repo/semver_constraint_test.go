package extension_repo

import (
	"seanime/internal/constants"
	"seanime/internal/extension"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSemverConstraintIsCheckedAgainstTheUpstreamBase(t *testing.T) {
	builtAs := constants.Version
	constants.Version = "4.0.0"
	t.Cleanup(func() { constants.Version = builtAs })

	for constraint, accepted := range map[string]bool{
		"":                                true,
		"^3":                              true,
		"<4":                              true,
		">= " + constants.UpstreamVersion: true,
		"= " + constants.UpstreamVersion:  true,
		"not a constraint":                true, // ignored, as upstream does
		"> " + constants.UpstreamVersion:  false,
		">= 4.0.0":                        false,
		"< 3.0.0":                         false,
	} {
		t.Run(constraint, func(t *testing.T) {
			repo, extensionDir := newExternalExtensionTestRepository(t)
			ext := testExternalExtension()
			ext.SemverConstraint = constraint
			writeTestExternalExtension(t, extensionDir, ext)
			repo.ReloadExternalExtensions()

			refused := false
			for _, invalid := range repo.GetAllExtensions(false).InvalidExtensions {
				refused = refused || invalid.Code == extension.InvalidExtensionSemverConstraintError
			}
			require.Equal(t, accepted, !refused)
		})
	}
}
