// Command evaluate measures detection on your own texts. It runs offline and its
// report only has numbers, so that it can be shared.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/tabwriter"
	"unicode/utf8"

	"github.com/elencio-dev/anonimiza"
)

const usage = `usage: evaluate -prepare <new directory> <directory with texts>
       evaluate [-show] <directory with marked texts>

Each file is one text, in UTF-8. Personal data is marked as {{KIND:value}}, as in
{{NOME:Zuleica Prado}}. Kinds: CPF, CNPJ, EMAIL, TELEFONE, PIX, NOME, CIDADE,
ENDERECO, CEP, RG, NASCIMENTO, CARTAO and OUTRO, for anything else.

  -prepare  copies the texts with what detection found already marked. Correct the
            copies by hand: mark what is missing and unmark what is wrong
  -show     also lists the mistakes. THIS SHOWS PERSONAL DATA: do not share it
`

// other marks personal data of kinds that the library does not look for.
const other anonimiza.Kind = "OUTRO"

var kinds = map[anonimiza.Kind]bool{
	anonimiza.CPF: true, anonimiza.CNPJ: true, anonimiza.Email: true, anonimiza.Phone: true, anonimiza.Pix: true,
	anonimiza.Name: true, anonimiza.City: true, anonimiza.Address: true, anonimiza.CEP: true, anonimiza.RG: true,
	anonimiza.BirthDate: true, anonimiza.Card: true, other: true,
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run returns the exit code: 0 on success, 1 on failure and 2 on incorrect usage.
func run(args []string, output, errOutput io.Writer) int {
	flags := flag.NewFlagSet("evaluate", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	prepared := flags.String("prepare", "", "")
	show := flags.Bool("show", false, "")
	err := flags.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(output, usage)
		return 0
	}
	if err != nil || flags.NArg() != 1 || *show && *prepared != "" {
		fmt.Fprint(errOutput, usage) // err would repeat the argument
		return 2
	}
	if *prepared != "" {
		err = prepare(flags.Arg(0), *prepared, output)
	} else {
		err = evaluate(flags.Arg(0), *show, output)
	}
	if err != nil {
		// A file name may contain personal data.
		var withPath *fs.PathError
		if errors.As(err, &withPath) {
			err = withPath.Err
		}
		fmt.Fprintln(errOutput, "evaluate:", err)
		return 1
	}
	return 0
}

type document struct {
	name, text string
}

// read returns the files of a directory in alphabetical order. Errors identify them
// by position, not by name.
func read(dir string) ([]document, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var docs []document
	for _, e := range entries {
		if !e.Type().IsRegular() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		if !utf8.Valid(b) {
			return nil, fmt.Errorf("file %d (in alphabetical order) is not text in UTF-8", len(docs)+1)
		}
		docs = append(docs, document{e.Name(), string(b)})
	}
	if len(docs) == 0 {
		return nil, errors.New("no files in the directory")
	}
	return docs, nil
}

// span is a stretch of text with personal data.
type span struct {
	kind       anonimiza.Kind
	start, end int
}

var reMarker = regexp.MustCompile(`\[([A-Z]+)_[0-9]+\]`)

// find returns what the library detects, by comparing the text with the result.
func find(text string, options ...anonimiza.Option) []span {
	safe, session := anonimiza.Anonymize(text, options...)
	var found []span
	pos, last := 0, 0 // in text and in safe
	for _, m := range reMarker.FindAllStringSubmatchIndex(safe, -1) {
		pos += m[0] - last
		last = m[1]
		marker := safe[m[0]:m[1]]
		value := session.Restore(marker)
		if value != marker { // otherwise, it was already written in the text
			found = append(found, span{anonimiza.Kind(safe[m[2]:m[3]]), pos, pos + len(value)})
		}
		pos += len(value)
	}
	return found
}

func prepare(from, to string, output io.Writer) error {
	docs, err := read(from)
	if err != nil {
		return err
	}
	for i, d := range docs {
		if n := strings.Index(d.text, "{{"); n >= 0 {
			return fmt.Errorf("file %d, line %d: the text already has {{, which is used to mark data", i+1, lineOf(d.text, n))
		}
	}
	if err := os.Mkdir(to, 0o700); errors.Is(err, fs.ErrExist) {
		return errors.New("the new directory already exists; nothing was changed")
	} else if err != nil {
		return err
	}
	for _, d := range docs {
		var b strings.Builder
		pos := 0
		for _, s := range find(d.text, anonimiza.WithContextDetection()) {
			fmt.Fprintf(&b, "%s{{%s:%s}}", d.text[pos:s.start], s.kind, d.text[s.start:s.end])
			pos = s.end
		}
		b.WriteString(d.text[pos:])
		if err := os.WriteFile(filepath.Join(to, d.name), []byte(b.String()), 0o600); err != nil {
			return err
		}
	}
	fmt.Fprintf(output, "%d files ready. Read each one, mark what is missing and unmark what is wrong.\n", len(docs))
	return nil
}

var (
	reMark     = regexp.MustCompile(`(?s)^\{\{\s*([^\s:{}]+)\s*:(.+?)\}\}`)
	noAccents  = strings.NewReplacer("Ç", "C", "Ã", "A")
	errMarking = "expected {{KIND:value}}, with one of the kinds listed by evaluate -h"
)

// unmark returns the original text and the data marked in it.
func unmark(marked string) (string, []span, error) {
	var text strings.Builder
	var data []span
	for pos := 0; ; {
		i := strings.Index(marked[pos:], "{{")
		if i < 0 {
			text.WriteString(marked[pos:])
			return text.String(), data, nil
		}
		text.WriteString(marked[pos : pos+i])
		pos += i
		m := reMark.FindStringSubmatch(marked[pos:])
		if m == nil || strings.Contains(m[2], "{{") {
			return "", nil, fmt.Errorf("line %d: %s", lineOf(marked, pos), errMarking)
		}
		kind := anonimiza.Kind(noAccents.Replace(strings.ToUpper(m[1])))
		value := strings.TrimSpace(m[2])
		if !kinds[kind] || value == "" {
			return "", nil, fmt.Errorf("line %d: %s", lineOf(marked, pos), errMarking)
		}
		start := text.Len() + strings.Index(m[2], value)
		text.WriteString(m[2])
		data = append(data, span{kind, start, start + len(value)})
		pos += len(m[0])
	}
}

func lineOf(text string, pos int) int { return 1 + strings.Count(text[:pos], "\n") }

// counts of one kind of data.
type counts struct{ marked, protected, partial, missed int }

func evaluate(dir string, show bool, output io.Writer) error {
	docs, err := read(dir)
	if err != nil {
		return err
	}
	data := make([][]span, len(docs))
	characters := 0
	for i := range docs {
		if docs[i].text, data[i], err = unmark(docs[i].text); err != nil {
			return fmt.Errorf("file %d, %w", i+1, err)
		}
		characters += utf8.RuneCountInString(docs[i].text)
	}
	fmt.Fprintf(output, "Files: %d, characters: %d\n", len(docs), characters)
	measure(output, "Default", docs, data, show)
	measure(output, "With context", docs, data, show, anonimiza.WithContextDetection())
	fmt.Fprintln(output, "\nIn parentheses, the 95% confidence interval: the more data marked, the narrower.")
	return nil
}

func measure(output io.Writer, title string, docs []document, data [][]span, show bool, options ...anonimiza.Option) {
	byKind := map[anonimiza.Kind]*counts{}
	total := &counts{}
	wrong := map[anonimiza.Kind]int{}
	findings, mistaken := 0, 0
	var mistakes []string

	for i, d := range docs {
		note := func(what string, s span) {
			mistakes = append(mistakes, fmt.Sprintf("%s:%d: %s %s %q", d.name, lineOf(d.text, s.start), what, s.kind, d.text[s.start:s.end]))
		}
		found := find(d.text, options...)
		for _, s := range data[i] {
			if byKind[s.kind] == nil {
				byKind[s.kind] = &counts{}
			}
			hidden := 0
			for _, f := range found {
				hidden += overlap(s, f)
			}
			for _, c := range []*counts{byKind[s.kind], total} {
				c.marked++
				switch hidden {
				case s.end - s.start:
					c.protected++
				case 0:
					c.missed++
				default:
					c.partial++
				}
			}
			if hidden == 0 {
				note("missed", s)
			} else if hidden < s.end-s.start {
				note("partial", s)
			}
		}
		for _, f := range found {
			findings++
			correct := false
			for _, s := range data[i] {
				correct = correct || overlap(s, f) > 0
			}
			if !correct {
				mistaken++
				wrong[f.kind]++
				note("wrong", f)
			}
		}
	}

	fmt.Fprintf(output, "\n%s\n", title)
	table := tabwriter.NewWriter(output, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "kind\tmarked\tprotected\tpartial\tmissed\trecall")
	row := func(name string, c *counts) {
		fmt.Fprintf(table, "%s\t%d\t%d\t%d\t%d\t%s\n", name, c.marked, c.protected, c.partial, c.missed, percent(c.protected, c.marked))
	}
	for _, k := range sorted(byKind) {
		row(string(k), byKind[k])
	}
	row("total", total)
	table.Flush()

	fmt.Fprintf(output, "Wrong findings: %d of %d", mistaken, findings)
	if mistaken > 0 {
		var parts []string
		for _, k := range sorted(wrong) {
			parts = append(parts, fmt.Sprintf("%s %d", k, wrong[k]))
		}
		fmt.Fprintf(output, " (%s)", strings.Join(parts, ", "))
	}
	fmt.Fprintf(output, "\nPrecision: %s\n", percent(findings-mistaken, findings))
	if show && len(mistakes) > 0 {
		fmt.Fprintf(output, "Mistakes, with personal data: do not share\n  %s\n", strings.Join(mistakes, "\n  "))
	}
}

func overlap(a, b span) int {
	start, end := a.start, a.end
	if b.start > start {
		start = b.start
	}
	if b.end < end {
		end = b.end
	}
	if end < start {
		return 0
	}
	return end - start
}

func sorted[V any](m map[anonimiza.Kind]V) []anonimiza.Kind {
	keys := make([]anonimiza.Kind, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	return keys
}

// percent returns the proportion and its 95% Wilson interval.
func percent(n, total int) string {
	if total == 0 {
		return "-"
	}
	const z = 1.96
	p, t := float64(n)/float64(total), float64(total)
	center := (p + z*z/(2*t)) / (1 + z*z/t)
	margin := z / (1 + z*z/t) * math.Sqrt(p*(1-p)/t+z*z/(4*t*t))
	return fmt.Sprintf("%.0f%% (%.0f-%.0f%%)", 100*p, 100*math.Max(0, center-margin), 100*math.Min(1, center+margin))
}
