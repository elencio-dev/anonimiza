package anonimiza_test

import (
	"os"
	"strings"
	"testing"

	"github.com/elencio-dev/anonimiza"
	"github.com/elencio-dev/anonimiza/internal/eval"
)

// The texts in testdata/corpus are synthetic. dev.txt is used to improve detection.
// test.txt was written before the improvements and must not be used to tune them:
// look at its totals, not at its mistakes.
func measureCorpus(t *testing.T, name string, options ...anonimiza.Option) *eval.Result {
	t.Helper()
	b, err := os.ReadFile("testdata/corpus/" + name)
	if err != nil {
		t.Fatal(err)
	}
	var r eval.Result
	for i, marked := range strings.Split(strings.TrimSpace(string(b)), "\n---\n") {
		text, data, err := eval.Unmark(marked)
		if err != nil {
			t.Fatalf("%s, text %d: %v", name, i+1, err)
		}
		r.Add(i+1, text, data, options...)
	}
	return &r
}

func TestCorpus(t *testing.T) {
	context := []anonimiza.Option{anonimiza.WithContextDetection()}
	for _, c := range []struct {
		name, file        string
		options           []anonimiza.Option
		precision, recall float64 // lower limits, to notice regressions
	}{
		{"default/dev", "dev.txt", nil, 0.90, 0.27},
		{"context/dev", "dev.txt", context, 0.96, 0.91},
		{"default/test", "test.txt", nil, 0.88, 0.23},
		{"context/test", "test.txt", context, 0.93, 0.95},
	} {
		r := measureCorpus(t, c.file, c.options...)
		t.Logf("%-13s precision %.1f%% (%d of %d), recall %.1f%% (%d of %d), F1 %.1f%%", c.name,
			100*r.Precision(), r.Findings-r.Wrong, r.Findings, 100*r.Recall(), r.Total.Protected, r.Total.Marked, 100*r.F1())
		if r.Precision() < c.precision || r.Recall() < c.recall {
			t.Errorf("%s: worse than the recorded limits", c.name)
		}
	}
}
