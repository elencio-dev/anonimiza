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
	"sort"
	"strings"
	"text/tabwriter"
	"unicode/utf8"

	"github.com/elencio-dev/anonimiza"
	"github.com/elencio-dev/anonimiza/internal/eval"
)

const usage = `usage: evaluate -prepare <new directory> <directory with texts>
       evaluate [-show] <directory with marked texts>

Each file is one text, in UTF-8. Personal data is marked as {{KIND:value}}, as in
{{NOME:Zuleica Prado}}. Kinds: CPF, CNPJ, EMAIL, TELEFONE, PIX, NOME, CIDADE,
ENDERECO, CEP, RG, NASCIMENTO, CARTAO, PIS, CNH, TITULO, PLACA, CONTA, PASSAPORTE
and OUTRO, for anything else.

  -prepare  copies the texts with what detection found already marked. Correct the
            copies by hand: mark what is missing and unmark what is wrong
  -show     also lists the mistakes. THIS SHOWS PERSONAL DATA: do not share it
`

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

func prepare(from, to string, output io.Writer) error {
	docs, err := read(from)
	if err != nil {
		return err
	}
	for i, d := range docs {
		if n := strings.Index(d.text, "{{"); n >= 0 {
			return fmt.Errorf("file %d, line %d: the text already has {{, which is used to mark data", i+1, eval.LineOf(d.text, n))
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
		for _, s := range eval.Find(d.text, anonimiza.WithContextDetection()) {
			fmt.Fprintf(&b, "%s{{%s:%s}}", d.text[pos:s.Start], s.Kind, d.text[s.Start:s.End])
			pos = s.End
		}
		b.WriteString(d.text[pos:])
		if err := os.WriteFile(filepath.Join(to, d.name), []byte(b.String()), 0o600); err != nil {
			return err
		}
	}
	fmt.Fprintf(output, "%d files ready. Read each one, mark what is missing and unmark what is wrong.\n", len(docs))
	return nil
}

func evaluate(dir string, show bool, output io.Writer) error {
	docs, err := read(dir)
	if err != nil {
		return err
	}
	data := make([][]eval.Span, len(docs))
	characters := 0
	for i := range docs {
		if docs[i].text, data[i], err = eval.Unmark(docs[i].text); err != nil {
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

func measure(output io.Writer, title string, docs []document, data [][]eval.Span, show bool, options ...anonimiza.Option) {
	var r eval.Result
	for i, d := range docs {
		r.Add(i, d.text, data[i], options...)
	}

	fmt.Fprintf(output, "\n%s\n", title)
	table := tabwriter.NewWriter(output, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "kind\tmarked\tprotected\tpartial\tmissed\trecall")
	row := func(name string, c *eval.Counts) {
		fmt.Fprintf(table, "%s\t%d\t%d\t%d\t%d\t%s\n", name, c.Marked, c.Protected, c.Partial, c.Missed, percent(c.Protected, c.Marked))
	}
	for _, k := range sorted(r.ByKind) {
		row(string(k), r.ByKind[k])
	}
	row("total", &r.Total)
	table.Flush()

	fmt.Fprintf(output, "Wrong findings: %d of %d", r.Wrong, r.Findings)
	if r.Wrong > 0 {
		var parts []string
		for _, k := range sorted(r.WrongByKind) {
			parts = append(parts, fmt.Sprintf("%s %d", k, r.WrongByKind[k]))
		}
		fmt.Fprintf(output, " (%s)", strings.Join(parts, ", "))
	}
	fmt.Fprintf(output, "\nPrecision: %s\n", percent(r.Findings-r.Wrong, r.Findings))
	if show && len(r.Mistakes) > 0 {
		fmt.Fprintln(output, "Mistakes, with personal data: do not share")
		for _, m := range r.Mistakes {
			d := docs[m.Doc]
			fmt.Fprintf(output, "  %s:%d: %s %s %q\n", d.name, eval.LineOf(d.text, m.Start), m.What, m.Kind, d.text[m.Start:m.End])
		}
	}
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
