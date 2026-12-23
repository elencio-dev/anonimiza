package anonimiza_test

import (
	"testing"

	"github.com/elencio-dev/anonimiza"
)

// informal.txt was written to make detection fail, and later used to improve it, so its
// totals only show regressions. informal-held-out.txt was written afterwards and must not
// be used to tune detection: read only its totals, never which texts fail.
func TestInformalCorpus(t *testing.T) {
	for _, tt := range []struct {
		file              string
		precision, recall float64
	}{
		{"informal.txt", 0.89, 0.78},
		{"informal-held-out.txt", 0.94, 0.82},
	} {
		r := measureCorpus(t, tt.file, anonimiza.WithContextDetection())
		t.Logf("%-21s precision %.1f%% (%d of %d), recall %.1f%% (%d of %d), F1 %.1f%%", tt.file,
			100*r.Precision(), r.Findings-r.Wrong, r.Findings, 100*r.Recall(), r.Total.Protected, r.Total.Marked, 100*r.F1())
		if r.Precision() < tt.precision || r.Recall() < tt.recall {
			t.Errorf("%s: worse than the recorded limits", tt.file)
		}
	}
}
