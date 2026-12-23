package version

import (
	"runtime/debug"
	"testing"
)

func TestFormat(t *testing.T) {
	for in, want := range map[string]string{
		"v0.8.0": "v0.8.0 (go1.27.5)", "(devel)": "development version (go1.27.5)", "": "development version (go1.27.5)",
	} {
		if got := format(&debug.BuildInfo{GoVersion: "go1.27.5", Main: debug.Module{Version: in}}); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}
