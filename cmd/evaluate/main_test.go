package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runWith(args ...string) (code int, output, errOutput string) {
	var out, errs bytes.Buffer
	code = run(args, &out, &errs)
	return code, out.String(), errs.String()
}

func dirWith(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func hasRow(output string, cells ...string) bool {
	for _, line := range strings.Split(output, "\n") {
		if strings.HasPrefix(strings.Join(strings.Fields(line), " "), strings.Join(cells, " ")) {
			return true
		}
	}
	return false
}

func TestMeasure(t *testing.T) {
	dir := dirWith(t, map[string]string{
		"a.txt": "Cliente {{NOME:Zuleica Prado}}, CPF {{CPF:529.982.247-25}}, fala com {{nome:marina}}.",
		"b.txt": "mora em {{CIDADE:São Paulo do Oeste antigo}}, tel {{TELEFONE:11 98765-4321}}, apelido {{OUTRO:Zuzu}}, NF 111.444.777-35",
	})
	code, output, errOutput := runWith(dir)
	if code != 0 {
		t.Fatalf("code %d, errors %q", code, errOutput)
	}
	defaults, contextual, ok := strings.Cut(output, "With context")
	if !ok {
		t.Fatal(output)
	}
	// Columns: kind, marked, protected, partial, missed.
	for _, row := range [][]string{{"CPF", "1", "1", "0", "0"}, {"NOME", "2", "0", "0", "2"}, {"TELEFONE", "1", "1", "0", "0"}, {"total", "6", "2", "0", "4"}} {
		if !hasRow(defaults, row...) {
			t.Errorf("default: no row %v in\n%s", row, defaults)
		}
	}
	for _, row := range [][]string{{"NOME", "2", "1", "0", "1"}, {"CIDADE", "1", "0", "1", "0"}, {"OUTRO", "1", "0", "0", "1"}, {"total", "6", "3", "1", "2"}} {
		if !hasRow(contextual, row...) {
			t.Errorf("context: no row %v in\n%s", row, contextual)
		}
	}
	if !strings.Contains(defaults, "Wrong findings: 1 of 3 (CPF 1)") {
		t.Errorf("wrong findings missing in\n%s", defaults)
	}
}

// The point of the command: its output can be shared.
func TestOutputHasNoTextsOrFileNames(t *testing.T) {
	secrets := []string{"Rosalvo", "529.982", "marina", "segredo"}
	good := dirWith(t, map[string]string{"x-Rosalvo.txt": "Cliente {{NOME:Rosalvo}} CPF 529.982.247-25 {{NOME:marina}} segredo"})
	bad := dirWith(t, map[string]string{"Rosalvo.txt": "ok\n{{Rosalvo 529.982.247-25}} segredo"})
	unknown := dirWith(t, map[string]string{"Rosalvo.txt": "{{SEGREDO:segredo}}"})
	notText := dirWith(t, map[string]string{"Rosalvo.txt": "Jo\xe3o segredo"})
	for _, args := range [][]string{{good}, {bad}, {unknown}, {notText}, {filepath.Join(good, "Rosalvo")}, {"-Rosalvo"}, {}} {
		_, output, errOutput := runWith(args...)
		for _, s := range secrets {
			if strings.Contains(output+errOutput, s) {
				t.Errorf("%v exposes %q:\n%s%s", len(args), s, output, errOutput)
			}
		}
	}
	if code, _, errOutput := runWith(bad); code != 1 || !strings.Contains(errOutput, "file 1, line 2") {
		t.Errorf("code %d, errors %q", code, errOutput)
	}
}

func TestShowListsMistakes(t *testing.T) {
	dir := dirWith(t, map[string]string{"a.txt": "oi\nfala com {{NOME:marina}}, NF 111.444.777-35"})
	code, output, _ := runWith("-show", dir)
	for _, want := range []string{"do not share", `a.txt:2: missed NOME "marina"`, `a.txt:2: wrong CPF "111.444.777-35"`} {
		if code != 0 || !strings.Contains(output, want) {
			t.Errorf("code %d, no %q in\n%s", code, want, output)
		}
	}
}

func TestPrepare(t *testing.T) {
	const text = "Cliente Zuleica Prado, [CPF_1], CPF 529.982.247-25\nfala com marina {\"a\":{\"b\":1}}"
	in := dirWith(t, map[string]string{"a.txt": text, ".hidden": "Jo\xe3o"})
	out := filepath.Join(t.TempDir(), "marked")
	if code, _, errOutput := runWith("-prepare", out, in); code != 0 {
		t.Fatalf("code %d, errors %q", code, errOutput)
	}
	got, err := os.ReadFile(filepath.Join(out, "a.txt"))
	want := strings.NewReplacer("Zuleica Prado", "{{NOME:Zuleica Prado}}", "529.982.247-25", "{{CPF:529.982.247-25}}").Replace(text)
	if err != nil || string(got) != want {
		t.Errorf("got %q (%v), want %q", got, err, want)
	}
	if _, output, _ := runWith(out); !hasRow(output, "total", "2", "1") {
		t.Errorf("marked files are not readable:\n%s", output)
	}

	// The corrections made by hand must survive a second run.
	if code, _, errOutput := runWith("-prepare", out, in); code != 1 || !strings.Contains(errOutput, "already exists") {
		t.Errorf("code %d, errors %q", code, errOutput)
	}
	if again, _ := os.ReadFile(filepath.Join(out, "a.txt")); string(again) != want {
		t.Errorf("overwritten: %q", again)
	}
}

func TestIncorrectUsage(t *testing.T) {
	for _, args := range [][]string{{}, {"a", "b"}, {"-x"}, {"-show", "-prepare", "a", "b"}} {
		if code, output, errOutput := runWith(args...); code != 2 || output != "" || !strings.Contains(errOutput, "usage:") {
			t.Errorf("%v: code %d, output %q, errors %q", args, code, output, errOutput)
		}
	}
	if code, _, errOutput := runWith(t.TempDir()); code != 1 || !strings.Contains(errOutput, "no files") {
		t.Errorf("empty directory: code %d, errors %q", code, errOutput)
	}
}

func TestInterval(t *testing.T) {
	// Wilson interval, 95%: known values for 8 of 10 and for the extremes.
	for _, c := range []struct {
		n, total int
		want     string
	}{{8, 10, "80% (49-94%)"}, {0, 10, "0% (0-28%)"}, {10, 10, "100% (72-100%)"}, {0, 0, "-"}} {
		if got := percent(c.n, c.total); got != c.want {
			t.Errorf("%d of %d: got %q, want %q", c.n, c.total, got, c.want)
		}
	}
}
