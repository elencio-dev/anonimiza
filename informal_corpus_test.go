package anonimiza_test

import (
	"testing"

	"github.com/elencio-dev/anonimiza"
)

// The texts in testdata/corpus/informal.txt were written before reading the detection
// rules, to challenge them, and later used to improve them. So their totals only show
// regressions, and not how well detection does on conversations that nobody looked at.
func TestInformalCorpus(t *testing.T) {
	r := measureCorpus(t, "informal.txt", anonimiza.WithContextDetection())
	t.Logf("precision %.1f%% (%d of %d), recall %.1f%% (%d of %d), F1 %.1f%%",
		100*r.Precision(), r.Findings-r.Wrong, r.Findings, 100*r.Recall(), r.Total.Protected, r.Total.Marked, 100*r.F1())
	if r.Precision() < 0.89 || r.Recall() < 0.78 {
		t.Error("worse than the recorded limits")
	}
}
