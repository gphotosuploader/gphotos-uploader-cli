package version

import (
	"fmt"
	"runtime/debug"
	"strings"
)

// VersionInfo contains all info injected during build
var VersionInfo *Info

// Base version information.
// We use semantic version (see https://semver.org/ for more information).
var (
	// When releasing a new version, Makefile updates the versionString to reflect the new
	// version; a git-annotated tag is used to set this version.
	versionString = "" // git tag, output of $(git describe --tags --always --dirty)

	// This is the fallback data used when version information is not provided
	// via go ldflags and the Go toolchain didn't record a module version either.
	// It provides an approximation of the application version for adhoc builds
	// (e.g. `go build`) that cannot get the version information from git
	defaultVersionString = "0.0.0-git"
)

type Info struct {
	Application   string `json:"Application"`
	VersionString string `json:"VersionString"`
}

func NewInfo() *Info {
	return &Info{
		Application:   "gphotos-uploader-cli",
		VersionString: versionString,
	}
}

func (i *Info) String() string {
	return fmt.Sprintf("%s Version: %s", i.Application, i.VersionString)
}

func init() {
	if versionString == "" {
		versionString = versionFromBuildInfo()
	}

	VersionInfo = NewInfo()
}

// versionFromBuildInfo returns the module version recorded by the Go toolchain.
// `go install <module>@<version>` records it, so those builds can show their
// version without ldflags.
func versionFromBuildInfo() string {
	var v string
	if bi, ok := debug.ReadBuildInfo(); ok {
		v = bi.Main.Version
	}
	return normalizeModuleVersion(v)
}

// normalizeModuleVersion converts a Go module version (e.g. "v6.0.1") to the
// format used by the released binaries (e.g. "6.0.1"). It returns the default
// version if the toolchain didn't record a version, as in a build outside a git checkout.
func normalizeModuleVersion(v string) string {
	if v == "" || v == "(devel)" {
		return defaultVersionString
	}
	return strings.TrimPrefix(v, "v")
}
