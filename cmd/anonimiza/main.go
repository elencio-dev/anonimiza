// Command anonimiza reads standard input, or the given file, and writes the
// anonymized text to standard output. The counts go to standard error.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"unicode/utf8"

	"github.com/elencio-dev/anonimiza"
	"github.com/elencio-dev/anonimiza/internal/version"
)

const usage = `usage: anonimiza [options] [file]

Without a file, reads standard input.

  -context     also detects names, cities, addresses, CEP, RG, birth dates, cards,
               PIS, CNH, voter IDs, plates, bank accounts and passports, with more
               mistakes
  -pseudonyms  uses markers that are the same across runs, computed with the key
               in the ANONIMIZA_KEY environment variable (32 bytes or more)
  -version     shows the version

Example: anonimiza -context < input.txt > output.txt
Documentation: https://elencio-dev.github.io/anonimiza/cli/
`

const notLookedFor = "not looked for: names, addresses, cards and other kinds (use -context)\n"

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

var errNotUTF8 = errors.New("the input is not UTF-8 text, so detection would miss most of it. Convert it first, for example with iconv")

// run returns the exit code: 0 on success, 1 on failure and 2 on incorrect usage.
func run(args []string, input io.Reader, output, errOutput io.Writer) int {
	fail := func(code int, err error) int {
		// A file name may contain personal data.
		var withPath *fs.PathError
		if errors.As(err, &withPath) {
			err = withPath.Err
		}
		fmt.Fprintln(errOutput, "anonimiza:", err)
		if code == 2 {
			fmt.Fprint(errOutput, usage)
		}
		return code
	}

	flags := flag.NewFlagSet("anonimiza", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	contextual := flags.Bool("context", false, "")
	pseudonyms := flags.Bool("pseudonyms", false, "")
	showVersion := flags.Bool("version", false, "")
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(output, usage)
		return 0
	} else if err != nil {
		return fail(2, errors.New("invalid option")) // err would repeat the argument
	}
	if *showVersion {
		fmt.Fprintln(output, "anonimiza", version.String())
		return 0
	}
	if flags.NArg() > 1 {
		return fail(2, errors.New("give at most one file"))
	}

	var options []anonimiza.Option
	if *contextual {
		options = append(options, anonimiza.WithContextDetection())
	}
	if *pseudonyms {
		key, err := anonimiza.NewKey([]byte(os.Getenv("ANONIMIZA_KEY")))
		if err != nil {
			return fail(1, fmt.Errorf("ANONIMIZA_KEY: %w", err))
		}
		options = append(options, anonimiza.WithKey(key), anonimiza.Irreversible())
	}

	if flags.NArg() == 1 {
		f, err := os.Open(flags.Arg(0))
		if err != nil {
			return fail(1, err)
		}
		defer f.Close()
		input = f
	}
	text, err := io.ReadAll(input)
	if err != nil {
		return fail(1, err)
	}
	// Text in UTF-16 may be valid UTF-8, with a zero byte after each letter.
	if !utf8.Valid(text) || bytes.IndexByte(text, 0) >= 0 {
		return fail(1, errNotUTF8)
	}
	safe, session := anonimiza.Anonymize(string(text), options...)
	if _, err := io.WriteString(output, safe); err != nil {
		return fail(1, err)
	}
	fmt.Fprintln(errOutput, "found:", session.Counts())
	if !*contextual && len(text) > 0 {
		fmt.Fprint(errOutput, notLookedFor)
	}
	return 0
}
