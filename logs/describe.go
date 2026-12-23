//go:build go1.21

package logs

import (
	"bytes"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// errorText is like err.Error, but a method that panics does not stop the program, as
// in package slog.
func errorText(err error) (text string) {
	// Not left to recover: on Windows, recovering from a nil pointer may stop the program
	// (golang.org/issue/81238).
	if v := reflect.ValueOf(err); v.Kind() == reflect.Pointer && v.IsNil() {
		return "<nil>"
	}
	defer func() {
		if p := recover(); p != nil {
			text = "!PANIC in Error"
		}
	}()
	return err.Error()
}

// describe is like fmt.Sprintf("%+v", v), except for values with bytes, which fmt shows
// as numbers that detection cannot read, and for maps and slices that contain
// themselves, which fmt never finishes.
func describe(v any) string {
	d := describer{active: map[visit]bool{}}
	var out strings.Builder
	d.write(&out, reflect.ValueOf(v), true)
	if !d.special {
		return fmt.Sprintf("%+v", v)
	}
	return out.String()
}

type visit struct {
	pointer uintptr
	length  int
	kind    reflect.Type
}

type describer struct {
	special bool           // found bytes or a cycle
	active  map[visit]bool // maps and slices being written
}

func (d *describer) write(out *strings.Builder, v reflect.Value, top bool) {
	if !v.IsValid() {
		out.WriteString("<nil>")
		return
	}
	if v.CanInterface() { // the type decides what it shows, such as net.IP
		switch x := v.Interface().(type) {
		case fmt.Formatter, fmt.Stringer, error:
			fmt.Fprintf(out, "%+v", x)
			return
		}
	}
	switch v.Kind() {
	case reflect.Interface:
		d.write(out, v.Elem(), false)
	case reflect.Pointer:
		if e := v.Elem(); top && e.IsValid() {
			switch e.Kind() {
			case reflect.Array, reflect.Slice, reflect.Struct, reflect.Map:
				out.WriteByte('&')
				d.write(out, e, false)
				return
			}
		}
		if v.IsNil() {
			out.WriteString("<nil>")
			return
		}
		fmt.Fprintf(out, "0x%x", v.Pointer()) // like fmt, does not follow it
	case reflect.Struct:
		out.WriteByte('{')
		for i := 0; i < v.NumField(); i++ {
			if i > 0 {
				out.WriteByte(' ')
			}
			out.WriteString(v.Type().Field(i).Name + ":")
			d.write(out, v.Field(i), false)
		}
		out.WriteByte('}')
	case reflect.Array, reflect.Slice:
		if e := v.Type().Elem(); e.Kind() == reflect.Uint8 && e.NumMethod() == 0 { // not a list of constants with names
			d.bytes(out, v)
			return
		}
		if v.Kind() == reflect.Slice && !d.enter(out, v) {
			return
		}
		out.WriteByte('[')
		for i := 0; i < v.Len(); i++ {
			if i > 0 {
				out.WriteByte(' ')
			}
			d.write(out, v.Index(i), false)
		}
		out.WriteByte(']')
		d.leave(v)
	case reflect.Map:
		if !d.enter(out, v) {
			return
		}
		type entry struct {
			key   string
			value reflect.Value
		}
		var entries []entry
		for i := v.MapRange(); i.Next(); { // MapIndex does not find NaN
			var key strings.Builder
			d.write(&key, i.Key(), false)
			entries = append(entries, entry{key.String(), i.Value()})
		}
		sort.Slice(entries, func(a, b int) bool { return entries[a].key < entries[b].key })
		out.WriteString("map[")
		for i, e := range entries {
			if i > 0 {
				out.WriteByte(' ')
			}
			out.WriteString(e.key + ":")
			d.write(out, e.value, false)
		}
		out.WriteByte(']')
		d.leave(v)
	default:
		fmt.Fprintf(out, "%+v", v)
	}
}

func (d *describer) bytes(out *strings.Builder, v reflect.Value) {
	d.special = true
	b := make([]byte, v.Len())
	for i := range b {
		b[i] = byte(v.Index(i).Uint())
	}
	if utf8.Valid(b) && bytes.IndexFunc(b, notText) < 0 {
		out.Write(b)
	} else {
		fmt.Fprintf(out, "(%d bytes)", len(b))
	}
}

func (d *describer) enter(out *strings.Builder, v reflect.Value) bool {
	at := visit{v.Pointer(), v.Len(), v.Type()}
	if v.Len() > 0 && d.active[at] {
		d.special = true
		out.WriteString("(cycle)")
		return false
	}
	d.active[at] = true
	return true
}

func (d *describer) leave(v reflect.Value) {
	if v.Kind() != reflect.Array {
		delete(d.active, visit{v.Pointer(), v.Len(), v.Type()})
	}
}

func notText(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t' }
