//go:build go1.21

package logs

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"net"
	"reflect"
	"strings"
	"testing"
	"time"
)

type nilError struct{ text string }

func (e *nilError) Error() string { return e.text }

type body []byte
type inner struct {
	Body    json.RawMessage
	private []byte
}

const cpf = "CPF 529.982.247-25"

func TestBytes(t *testing.T) {
	raw := []byte(cpf)
	var array [18]byte
	copy(array[:], raw)
	cycle := map[string]any{"b": raw}
	cycle["self"] = cycle
	list := []any{raw, nil}
	list[1] = list
	var none *nilError
	for name, v := range map[string]any{
		"slice": raw, "raw": json.RawMessage(`{"cpf":"529.982.247-25"}`), "named": body(raw), "array": array,
		"struct": inner{raw, raw}, "pointer": &inner{raw, raw}, "pointer to slice": &raw, "map": map[string]any{"a": raw},
		"key": map[[18]byte]int{array: 1}, "list": []any{[][]byte{raw}}, "buffer": struct{ B bytes.Buffer }{*bytes.NewBuffer(raw)},
		"cyclic map": cycle, "cyclic list": list, "invalid": append([]byte{0xff}, raw...), "nil error": error(none),
		"nested pointer": map[string]any{"p": &inner{raw, raw}},
	} {
		for _, json := range []bool{true, false} {
			var b bytes.Buffer
			var next slog.Handler = slog.NewTextHandler(&b, nil)
			if json {
				next = slog.NewJSONHandler(&b, nil)
			}
			slog.New(NewHandler(next)).Info("m", "v", v)
			out := b.String()
			for _, leak := range []string{"529.982", "53 50 57 46", "Q1BGIDUyOS"} {
				if strings.Contains(out, leak) {
					t.Errorf("%s: %s", name, out)
				}
			}
			if name != "invalid" && name != "nil error" && name != "nested pointer" && !strings.Contains(out, "[CPF_1]") {
				t.Errorf("%s: without the marker: %s", name, out)
			}
		}
	}
}

// Everything without bytes is written as before.
func TestDescribeIsLikeFmt(t *testing.T) {
	n := 1
	for _, v := range []any{nil, 1, 1.5, []string{"a"}, map[string]int{"b": 1, "a": 2}, struct{ A, b any }{1, "x"}, &struct{ P *int }{&n},
		net.IP{10, 0, 0, 1}, []net.IP{{10, 0, 0, 1}}, time.Unix(0, 0), big.NewInt(5), []error{errors.New("x")}, &n, []any{nil, true, 'a'}, map[any]any{1: "a", "b": nil}} {
		if got, want := describe(v), fmt.Sprintf("%+v", v); got != want {
			t.Errorf("got %s, want %s", got, want)
		}
	}
	// The writer itself agrees with fmt too, apart from bytes.
	for _, v := range []any{struct{ A, b any }{1, "x"}, map[string]any{"b": 1, "a": []int{1}}, struct{ P *int }{&n}, struct{ p *int }{&n}, struct{ e error }{nil}, []net.IP{{10, 0, 0, 1}}} {
		var out strings.Builder
		(&describer{active: map[visit]bool{}}).write(&out, reflect.ValueOf(v), true)
		if want := fmt.Sprintf("%+v", v); out.String() != want {
			t.Errorf("got %s, want %s", out.String(), want)
		}
	}
}

func TestErrorsThatPanic(t *testing.T) {
	var none *nilError
	if got := errorText(none); got != "<nil>" {
		t.Errorf("nil error: %q", got)
	}
	if got := errorText(brokenError{}); strings.Contains(got, "529") {
		t.Errorf("the panic was written: %q", got)
	}
}

type brokenError struct{}

func (brokenError) Error() string { panic(cpf) }
