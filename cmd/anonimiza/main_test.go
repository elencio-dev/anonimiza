package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"
	"unicode/utf16"
)

func runWith(input io.Reader, args ...string) (code int, output, errOutput string) {
	var out, err bytes.Buffer
	code = run(args, input, &out, &err)
	return code, out.String(), err.String()
}

func tempFile(t *testing.T, content string) string {
	t.Helper()
	name := filepath.Join(t.TempDir(), "input.txt")
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return name
}

func TestStandardInput(t *testing.T) {
	code, output, errOutput := runWith(strings.NewReader("CPF 529.982.247-25\n"))
	if code != 0 || output != "CPF [CPF_1]\n" {
		t.Errorf("code %d, output %q", code, output)
	}
	if errOutput != "found: map[CPF:1]\n"+notLookedFor {
		t.Errorf("error output %q", errOutput)
	}
	if _, _, errOutput := runWith(strings.NewReader("CPF 529.982.247-25"), "-context"); errOutput != "found: map[CPF:1]\n" {
		t.Errorf("with context, error output %q", errOutput)
	}
}

func TestTextThatIsNotUTF8(t *testing.T) {
	inUTF16 := func(s string) string {
		var b strings.Builder
		for _, u := range utf16.Encode([]rune(s)) {
			b.WriteByte(byte(u))
			b.WriteByte(byte(u >> 8))
		}
		return b.String()
	}
	for _, input := range []string{"Jo\xe3o", inUTF16("CPF 529.982.247-25"), inUTF16("\ufeffJoão")} {
		code, output, errOutput := runWith(strings.NewReader(input), "-context")
		if code != 1 || output != "" || !strings.Contains(errOutput, "Convert it") || strings.Contains(errOutput, "529") {
			t.Errorf("%q: code %d, output %q, errors %q", input, code, output, errOutput)
		}
	}
	const valid = "\ufeffação 日本 🙂"
	if code, output, _ := runWith(strings.NewReader(valid)); code != 0 || output != valid {
		t.Errorf("valid text: code %d, output %q", code, output)
	}
}

func TestVersion(t *testing.T) {
	code, output, _ := runWith(strings.NewReader("must not be read"), "-version")
	if code != 0 || !strings.HasPrefix(output, "anonimiza ") || !strings.Contains(output, "(go") {
		t.Errorf("code %d, output %q", code, output)
	}
}

func TestFile(t *testing.T) {
	code, output, _ := runWith(strings.NewReader("must not be read"), tempFile(t, "ação: ana@x.com 日本 🙂"))
	if code != 0 || output != "ação: [EMAIL_1] 日本 🙂" {
		t.Errorf("code %d, output %q", code, output)
	}
}

func TestEmptyText(t *testing.T) {
	if code, output, _ := runWith(strings.NewReader("")); code != 0 || output != "" {
		t.Errorf("code %d, output %q", code, output)
	}
	if _, _, errOutput := runWith(strings.NewReader("")); errOutput != "found: map[]\n" {
		t.Errorf("error output %q", errOutput)
	}
}

func TestMissingFileDoesNotExposeData(t *testing.T) {
	code, output, errOutput := runWith(strings.NewReader(""), filepath.Join(t.TempDir(), "529.982.247-25.txt"))
	if code != 1 || output != "" || errOutput == "" {
		t.Errorf("code %d, output %q, errors %q", code, output, errOutput)
	}
	if strings.Contains(errOutput, "529.982.247-25") {
		t.Errorf("message exposes the data: %q", errOutput)
	}
}

func TestReadError(t *testing.T) {
	failing := io.MultiReader(strings.NewReader("CPF 529.982.247-25"), iotest.ErrReader(errors.New("disk failed")))
	code, output, errOutput := runWith(failing)
	if code != 1 || output != "" || !strings.Contains(errOutput, "disk failed") {
		t.Errorf("code %d, output %q, errors %q", code, output, errOutput)
	}
	if strings.Contains(errOutput, "529") {
		t.Errorf("message exposes the data: %q", errOutput)
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("pipe closed") }

func TestWriteError(t *testing.T) {
	var errOutput bytes.Buffer
	code := run(nil, strings.NewReader("x"), brokenWriter{}, &errOutput)
	if code != 1 || !strings.Contains(errOutput.String(), "pipe closed") {
		t.Errorf("code %d, errors %q", code, errOutput.String())
	}
}

func TestIncorrectUsage(t *testing.T) {
	for _, args := range [][]string{{"a.txt", "b.txt"}, {"-529.982.247-25"}} {
		code, output, errOutput := runWith(strings.NewReader(""), args...)
		if code != 2 || output != "" || !strings.Contains(errOutput, "usage:") {
			t.Errorf("%q: code %d, output %q, errors %q", args, code, output, errOutput)
		}
		if strings.Contains(errOutput, "529.982") {
			t.Errorf("message exposes the data: %q", errOutput)
		}
	}
}

func TestHelp(t *testing.T) {
	code, output, _ := runWith(strings.NewReader(""), "-h")
	if code != 0 || !strings.Contains(output, "usage:") {
		t.Errorf("code %d, output %q", code, output)
	}
}

func TestPseudonymsAreTheSameAcrossRuns(t *testing.T) {
	t.Setenv("ANONIMIZA_KEY", strings.Repeat("k", 32))
	code, a, _ := runWith(strings.NewReader("529.982.247-25"), "-pseudonyms")
	_, b, _ := runWith(strings.NewReader("ana@x.com 52998224725"), "-pseudonyms")
	if code != 0 || !strings.HasPrefix(a, "[CPF_") || !strings.HasSuffix(b, " "+a) {
		t.Errorf("code %d, outputs %q and %q", code, a, b)
	}
}

func TestPseudonymsWithoutValidKey(t *testing.T) {
	for _, key := range []string{"", "too-short"} {
		t.Setenv("ANONIMIZA_KEY", key)
		code, output, errOutput := runWith(strings.NewReader("x"), "-pseudonyms")
		if code != 1 || output != "" || !strings.Contains(errOutput, "ANONIMIZA_KEY") {
			t.Errorf("code %d, output %q, errors %q", code, output, errOutput)
		}
		if key != "" && strings.Contains(errOutput, key) {
			t.Errorf("message exposes the key: %q", errOutput)
		}
	}
}

func TestContext(t *testing.T) {
	code, output, _ := runWith(strings.NewReader("cliente João"), "-context")
	if code != 0 || output != "cliente [NOME_1]" {
		t.Errorf("code %d, output %q", code, output)
	}
}

func TestErrorsDoNotRepeatArguments(t *testing.T) {
	for _, args := range [][]string{{"cliente João da Silva.txt"}, {"-João da Silva"}} {
		if _, _, errOutput := runWith(strings.NewReader(""), args...); strings.Contains(errOutput, "João") {
			t.Errorf("message exposes the data: %q", errOutput)
		}
	}
}
