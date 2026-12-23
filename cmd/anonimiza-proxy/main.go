// Command anonimiza-proxy protects the personal data sent to an AI service by programs
// in any language: they use its address in place of the service's.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/elencio-dev/anonimiza"
	"github.com/elencio-dev/anonimiza/internal/version"
	"github.com/elencio-dev/anonimiza/protect"
	"github.com/elencio-dev/anonimiza/protect/providers"
)

const usage = `usage: anonimiza-proxy -to <service address> [options]

Receives requests, replaces their personal data, sends them to the service and puts
the original data back in the answers. For example:

  anonimiza-proxy -to https://api.openai.com

and, in the program, use http://127.0.0.1:8787/v1 as the base URL.

  -listen address  where to receive requests (default 127.0.0.1:8787)
  -context         also detects names, cities, addresses, CEP, RG, birth dates, cards,
                   PIS, CNH, voter IDs, plates, bank accounts and passports, with more
                   mistakes
  -pseudonyms      uses markers that are the same across requests, computed with the
                   key in ANONIMIZA_KEY (32 bytes or more). For APIs that keep the
                   conversation; the service can link requests about the same person
  -strict          refuses requests with personal data in the URL or embedded files
  -max-bytes n     refuses larger bodies (default 33554432)
  -quiet           does not write a line for each request
  -version         shows the version

Documentation: https://elencio-dev.github.io/anonimiza/proxy/
`

const notLookedFor = "not looked for: names, addresses, cards and other kinds (use -context)\n"

// stopLimit is how long the answers still arriving have to end when the proxy stops.
var stopLimit = 30 * time.Second

// refusals are the errors whose message can be shown: they have no data or address.
var refusals = []error{protect.ErrNotInspectable, protect.ErrPersonalDataInURL, protect.ErrEmbeddedFile, protect.ErrTooLarge, errKeptHistory}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		stop() // the second signal ends the program at once
	}()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

// run returns the exit code: 0 on success, 1 on failure and 2 on incorrect usage.
func run(ctx context.Context, args []string, output, errOutput io.Writer) int {
	incorrect := func(message string) int {
		fmt.Fprintf(errOutput, "anonimiza-proxy: %s\n%s", message, usage)
		return 2
	}
	flags := flag.NewFlagSet("anonimiza-proxy", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	listen := flags.String("listen", "127.0.0.1:8787", "")
	to := flags.String("to", "", "")
	contextual := flags.Bool("context", false, "")
	strict := flags.Bool("strict", false, "")
	maxBytes := flags.Int64("max-bytes", 32<<20, "")
	quiet := flags.Bool("quiet", false, "")
	pseudonyms := flags.Bool("pseudonyms", false, "")
	showVersion := flags.Bool("version", false, "")
	if err := flags.Parse(args); errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(output, usage)
		return 0
	} else if err != nil {
		return incorrect("invalid option") // err would repeat the argument
	}
	if *showVersion {
		fmt.Fprintln(output, "anonimiza-proxy", version.String())
		return 0
	}
	service, err := url.Parse(*to)
	if err != nil || service.Host == "" || service.Scheme != "https" && service.Scheme != "http" || service.User != nil || flags.NArg() > 0 {
		return incorrect("give the address of the service with -to")
	}
	if *maxBytes <= 0 {
		return incorrect("-max-bytes must be positive")
	}

	var options []anonimiza.Option
	if *contextual {
		options = append(options, anonimiza.WithContextDetection())
	}
	if *pseudonyms {
		key, err := anonimiza.NewKey([]byte(os.Getenv("ANONIMIZA_KEY")))
		if err != nil {
			fmt.Fprintf(errOutput, "anonimiza-proxy: ANONIMIZA_KEY: %v\n", err)
			return 1
		}
		options = append(options, anonimiza.WithKey(key))
	}

	logger := log.New(errOutput, "", log.LstdFlags)
	listener, err := net.Listen("tcp", *listen)
	if err != nil {
		fmt.Fprintln(errOutput, "anonimiza-proxy:", err)
		return 1
	}
	if a, ok := listener.Addr().(*net.TCPAddr); ok && !a.IP.IsLoopback() {
		logger.Print("warning: other machines can reach this address, and what they send to it is not encrypted")
	}

	if !*contextual {
		fmt.Fprint(errOutput, notLookedFor)
	}
	transport := &protect.Transport{
		Adapters: providers.All(), Strict: *strict, MaxBytes: *maxBytes,
		// Clients send the whole conversation each time, which gets the same markers.
		NewSession: func() *anonimiza.Session { return anonimiza.NewSession(options...) },
	}
	if !*quiet {
		transport.Audit = func(e protect.Event) { logger.Print(describe(e)) }
	}
	if !*pseudonyms {
		transport.Base = withoutHistory{}
	}
	server := &http.Server{Handler: newProxy(service, transport), ReadHeaderTimeout: 10 * time.Second,
		ErrorLog: log.New(io.Discard, "", 0)}
	fmt.Fprintf(output, "listening on http://%s, sending to %s\n", listener.Addr(), service)

	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		limit, cancel := context.WithTimeout(context.Background(), stopLimit)
		defer cancel()
		if server.Shutdown(limit) != nil {
			logger.Print("warning: stopped before some answers ended")
			server.Close()
		}
	}()
	if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(errOutput, "anonimiza-proxy:", err)
		return 1
	}
	<-stopped
	return 0
}

func newProxy(service *url.URL, transport http.RoundTripper) http.Handler {
	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(service) // also sets the host
		},
		Transport:     transport,
		FlushInterval: -1, // streaming answers cannot wait
		ErrorLog:      log.New(io.Discard, "", 0),
		ErrorHandler: func(w http.ResponseWriter, _ *http.Request, err error) {
			status, message := http.StatusBadGateway, "the service did not answer"
			for _, known := range refusals {
				if errors.Is(err, known) {
					status, message = http.StatusUnprocessableEntity, known.Error()
				}
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(status)
			fmt.Fprintf(w, `{"error":{"type":"anonimiza","message":%q}}`+"\n", message)
		},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// A page open in the user's browser could otherwise use the proxy.
		if r.Header.Get("Origin") != "" || strings.HasPrefix(r.Header.Get("Sec-Fetch-Site"), "cross-") {
			http.Error(w, "requests from web pages are not accepted", http.StatusForbidden)
			return
		}
		proxy.ServeHTTP(w, r)
	})
}

// errKeptHistory refuses what continues a conversation kept by the service. There,
// [CPF_1] is from another request, and the answer could show the CPF of someone else.
var errKeptHistory = errors.New("this request continues a conversation kept by the service, where the data of different people " +
	"could be mixed. Start the proxy with -pseudonyms, or send the whole conversation")

// withoutHistory sends the requests, already anonymized, that do not use errKeptHistory.
type withoutHistory struct{}

func (withoutHistory) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Body != nil && r.Body != http.NoBody {
		if r.GetBody == nil {
			return nil, protect.ErrNotInspectable
		}
		body, err := r.GetBody()
		if err != nil {
			return nil, err
		}
		defer body.Close()
		content, err := io.ReadAll(body)
		if err != nil {
			return nil, err
		}
		if usesHistory(content) {
			return nil, errKeptHistory
		}
	}
	return http.DefaultTransport.RoundTrip(r)
}

func usesHistory(body []byte) bool {
	var request struct {
		Previous     json.RawMessage `json:"previous_response_id"`
		Conversation json.RawMessage `json:"conversation"`
	}
	// An identifier is a text, a number or an object with it. A list has the messages.
	filled := func(v json.RawMessage) bool {
		if len(v) == 0 {
			return false
		}
		switch v[0] {
		case '"', '{':
			return len(bytes.TrimSpace(v[1:len(v)-1])) > 0
		case 'n', 't', 'f', '[':
			return false
		}
		return true
	}
	return json.Unmarshal(body, &request) == nil && (filled(request.Previous) || filled(request.Conversation))
}

// describe summarizes a request without its path, which may have personal data.
func describe(e protect.Event) string {
	var kinds []string
	for k, n := range e.Counts {
		kinds = append(kinds, fmt.Sprintf("%s:%d", k, n))
	}
	sort.Strings(kinds)
	result := fmt.Sprint(e.Status)
	if e.Err != nil {
		result = "failed" // the error may have the address
		for _, known := range refusals {
			if errors.Is(e.Err, known) {
				result = known.Error()
			}
		}
	}
	return fmt.Sprintf("%s %s replaced=[%s] %s", e.Method, result, strings.Join(kinds, " "), e.Duration.Round(time.Millisecond))
}
