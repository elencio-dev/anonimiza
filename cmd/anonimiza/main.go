// Command anonimiza reads standard input, or the given file, and writes the
// anonymized text to standard output. The counts go to standard error.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/elencio-dev/anonimiza"
)

const usage = `usage: anonimiza [options] [file]

Without a file, reads standard input.

  -context     also detects names, cities, addresses, CEP, RG, birth dates and
               cards, with more mistakes
  -pseudonyms  uses markers that are the same across runs, computed with the key
               in the ANONIMIZA_KEY environment variable (32 bytes or more)
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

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
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(output, usage)
		return 0
	} else if err != nil {
		return fail(2, errors.New("invalid option")) // err would repeat the argument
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
	safe, session := anonimiza.Anonymize(string(text), options...)
	if _, err := io.WriteString(output, safe); err != nil {
		return fail(1, err)
	}
	fmt.Fprintln(errOutput, "found:", session.Counts())
	return 0
}
