package version

import (
	"github.com/stretchr/testify/require"
	"strings"
	"testing"
)

// TestBuildInjectedInfo tests the Info strings passed to the binary at build time
// in order to have this test green launch your testing 'make test' or use:
//
//	go test -run TestBuildInjectedInfo -v ./... -ldflags '
//	  -X github.com/gphotosuploader/gphotos-uploader-cli/v6/version.versionString=0.0.0-test.preview'
func TestBuildInjectedInfo(t *testing.T) {
	goldenInfo := Info{
		Application:   "gphotos-uploader-cli",
		VersionString: "0.0.0-test.preview",
	}
	info := NewInfo()
	require.Equal(t, goldenInfo.Application, info.Application)
	require.Equal(t, goldenInfo.VersionString, info.VersionString)
	require.Equal(t, "gphotos-uploader-cli Version: 0.0.0-test.preview", info.String())
}

func TestNormalizeModuleVersion(t *testing.T) {
	testCases := []struct {
		name string
		in   string
		want string
	}{
		{"Should remove the 'v' prefix of a released version", "v6.0.1", "6.0.1"},
		{"Should keep a pseudo-version", "v6.0.1-0.20261224101500-2ace617de3ba", "6.0.1-0.20261224101500-2ace617de3ba"},
		{"Should return the default version for a build without version", "(devel)", defaultVersionString},
		{"Should return the default version when there is no version", "", defaultVersionString},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, normalizeModuleVersion(tc.in))
		})
	}
}

func TestVersionFromBuildInfo(t *testing.T) {
	got := versionFromBuildInfo()

	require.NotEmpty(t, got)
	require.NotEqual(t, "(devel)", got)
	require.False(t, strings.HasPrefix(got, "v"), "version should not have the 'v' prefix: %s", got)
}
