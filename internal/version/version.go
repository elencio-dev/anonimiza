// Package version tells which version of the commands is running.
package version

import "runtime/debug"

// String returns the version and the version of Go, whose standard library is part of
// the executable. For example: "v0.8.0 (go1.27.5)".
func String() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "development version"
	}
	return format(info)
}

func format(info *debug.BuildInfo) string {
	v := info.Main.Version
	if v == "" || v == "(devel)" {
		v = "development version"
	}
	return v + " (" + info.GoVersion + ")"
}
