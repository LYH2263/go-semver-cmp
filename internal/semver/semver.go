package semver

import (
	"strconv"
	"strings"
)

// version parses a "major.minor.patch" string into its numeric components.
// Missing or non-numeric segments are treated as 0.
type version struct {
	major, minor, patch int
}

func parseVersion(s string) version {
	var v version
	parts := strings.Split(s, ".")
	for i, p := range parts {
		if i > 2 {
			break
		}
		n, _ := strconv.Atoi(p) // non-numeric segments parse as 0
		switch i {
		case 0:
			v.major = n
		case 1:
			v.minor = n
		case 2:
			v.patch = n
		}
	}
	return v
}

// Less reports whether version a is less than version b, comparing
// major, then minor, then patch numerically rather than lexically.
func Less(a, b string) bool {
	va := parseVersion(a)
	vb := parseVersion(b)
	switch {
	case va.major != vb.major:
		return va.major < vb.major
	case va.minor != vb.minor:
		return va.minor < vb.minor
	default:
		return va.patch < vb.patch
	}
}
