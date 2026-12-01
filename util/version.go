package util

import (
	"regexp"
	"strings"
)

var (
	Ver    = "undefined"
	Commit = "00000000"
	Date   = ""
)

// minorVersionRE matches a release version at the start of a build version: an optional "v",
// the major and the minor number, then the end of the string or the separator of whatever
// follows (patch, pre-release, build metadata, commits after the tag).
var minorVersionRE = regexp.MustCompile(`^v?(\d{1,4})\.(\d{1,4})(?:[.\-~+]|$)`)

func Version() string {
	return strings.Join([]string{
		Ver,
		Commit,
		Date,
	}, "-")
}

// MinorVersion returns the release of this build as "major.minor" and reports whether [Ver]
// holds a release version at all. It reads Ver and not [Version], which has the commit and
// the build date glued on. A development build, where Ver is a branch name or "undefined",
// has no release.
func MinorVersion() (string, bool) {
	return ParseMinorVersion(Ver)
}

// ParseMinorVersion returns the "major.minor" part of a build version such as "2.21.3",
// "v2.21.3", "2.22.0-rc1" or "v2.16.0~3" and reports whether the version has one. Patch and
// pre-release parts are dropped, so every build of one release gives the same answer.
func ParseMinorVersion(version string) (string, bool) {
	m := minorVersionRE.FindStringSubmatch(version)
	if m == nil {
		return "", false
	}
	return trimLeadingZeros(m[1]) + "." + trimLeadingZeros(m[2]), true
}

// trimLeadingZeros turns "021" into "21" and keeps a lone "0", so that two spellings of one
// number give one release.
func trimLeadingZeros(number string) string {
	trimmed := strings.TrimLeft(number, "0")
	if trimmed == "" {
		return "0"
	}
	return trimmed
}
