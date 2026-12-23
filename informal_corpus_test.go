package anonimiza_test

import (
	"testing"

	"github.com/elencio-dev/anonimiza"
)

// The texts in testdata/corpus/informal.txt were written before reading the detection
// rules, to challenge them. The totals are only recorded: there is no lower limit yet.
func TestInformalCorpus(t *testing.T) {
	r := measureCorpus(t, "informal.txt", anonimiza.WithContextDetection())
	t.Logf("precision %.1f%% (%d of %d), recall %.1f%% (%d of %d), F1 %.1f%%",
		100*r.Precision(), r.Findings-r.Wrong, r.Findings, 100*r.Recall(), r.Total.Protected, r.Total.Marked, 100*r.F1())
}
