package kit

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Object is a JSON object that keeps the order of its keys, so that rewritten
// banks and tables stay comparable.
type Object struct {
	keys   []string
	values map[string]any
}

// NewObject builds an object from alternating keys and values.
func NewObject(pairs ...any) *Object {
	o := &Object{values: map[string]any{}}
	for i := 0; i < len(pairs); i += 2 {
		o.Set(pairs[i].(string), pairs[i+1])
	}
	return o
}

// Keys lists the keys in order. Do not modify the result.
func (o *Object) Keys() []string { return o.keys }

// Len is the number of keys.
func (o *Object) Len() int { return len(o.keys) }

// Has reports whether the key exists.
func (o *Object) Has(key string) bool { _, ok := o.values[key]; return ok }

// Get returns a value that must exist.
func (o *Object) Get(key string) any {
	v, ok := o.values[key]
	Assert(ok, "missing key %q", key)
	return v
}

// Set replaces a value in place or appends a new key.
func (o *Object) Set(key string, v any) {
	if !o.Has(key) {
		o.keys = append(o.keys, key)
	}
	o.values[key] = v
}

// Delete removes a key if it exists.
func (o *Object) Delete(key string) {
	if !o.Has(key) {
		return
	}
	delete(o.values, key)
	for i, k := range o.keys {
		if k == key {
			o.keys = append(o.keys[:i:i], o.keys[i+1:]...)
			return
		}
	}
}

// Clone copies the object. Nested values are shared.
func (o *Object) Clone() *Object { return NewObject().Update(o) }

// Update copies all values of p into o and returns o.
func (o *Object) Update(p *Object) *Object {
	for _, k := range p.keys {
		o.Set(k, p.values[k])
	}
	return o
}

// Object returns a nested object.
func (o *Object) Object(key string) *Object { return o.Get(key).(*Object) }

// List returns a nested array.
func (o *Object) List(key string) []any {
	v, _ := o.Get(key).([]any)
	return v
}

// Float returns a number, also when it is stored as text from a table.
func (o *Object) Float(key string) float64 { return Number(o.Get(key)) }

// Int returns an integral number.
func (o *Object) Int(key string) int {
	v := o.Float(key)
	Assert(v == math.Trunc(v), "%s = %v is no integer", key, v)
	return int(v)
}

// Text returns the value as a table cell.
func (o *Object) Text(key string) string { return Text(o.Get(key)) }

// Floats returns an array of numbers.
func (o *Object) Floats(key string) []float64 { return Numbers(o.Get(key)) }

// Rows returns a copy of a nested matrix.
func (o *Object) Rows(key string) [][]float64 {
	if rows, ok := o.Get(key).([][]float64); ok {
		return Map(rows, slices.Clone[[]float64])
	}
	return Map(o.List(key), func(v any) []float64 { return slices.Clone(Numbers(v)) })
}

// With returns a copy of the object with replaced or added values.
func (o *Object) With(pairs ...any) *Object { return o.Clone().Update(NewObject(pairs...)) }

// MarshalJSON writes the keys in order.
func (o *Object) MarshalJSON() ([]byte, error) { return Encode(o, true), nil }

// Number converts a JSON number, Go number or numeric text.
func Number(v any) float64 {
	switch v := v.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case bool:
		if v {
			return 1
		}
		return 0
	case string:
		return Must(strconv.ParseFloat(strings.TrimSpace(v), 64))
	}
	panic(Failure{fmt.Errorf("expected a number, got %T", v)})
}

// Numbers converts an array of numbers. A JSON null becomes nil.
func Numbers(v any) []float64 {
	switch v := v.(type) {
	case nil:
		return nil
	case []float64:
		return v
	case []any:
		return Map(v, Number)
	}
	panic(Failure{fmt.Errorf("expected numbers, got %T", v)})
}

// Repr writes the shortest decimal that reads back as v, like Python.
func Repr(v float64) string {
	switch {
	case math.IsNaN(v):
		return "nan"
	case math.IsInf(v, 1):
		return "inf"
	case math.IsInf(v, -1):
		return "-inf"
	}
	if a := math.Abs(v); a != 0 && (a < 1e-4 || a >= 1e16) {
		return strconv.FormatFloat(v, 'e', -1, 64)
	}
	s := strconv.FormatFloat(v, 'f', -1, 64)
	if !strings.Contains(s, ".") {
		s += ".0"
	}
	return s
}

// Text formats a table cell.
func Text(v any) string {
	switch v := v.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		return Repr(v)
	case float32:
		return strconv.FormatFloat(float64(v), 'g', -1, 32)
	}
	return fmt.Sprint(v)
}

// Decode parses JSON into *Object, []any, float64, int64, string, bool or nil.
func Decode(data []byte) any {
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	v := decode(d)
	_, err := d.Token()
	Assert(err == io.EOF, "data after the JSON value")
	return v
}

func decode(d *json.Decoder) any {
	switch t := Must(d.Token()).(type) {
	case json.Delim:
		if t == '[' {
			list := []any{}
			for d.More() {
				list = append(list, decode(d))
			}
			Must(d.Token())
			return list
		}
		o := NewObject()
		for d.More() {
			key := Must(d.Token()).(string)
			o.Set(key, decode(d))
		}
		Must(d.Token())
		return o
	case json.Number:
		if !strings.ContainsAny(string(t), ".eE") {
			return Must(t.Int64())
		}
		return Must(t.Float64())
	default:
		return t
	}
}

// Encode writes JSON, either compact or with blanks after separators. It
// rejects NaN and infinities.
func Encode(v any, compact bool) []byte {
	var b bytes.Buffer
	comma, colon := ", ", ": "
	if compact {
		comma, colon = ",", ":"
	}
	float := func(v float64) {
		Assert(!math.IsNaN(v) && !math.IsInf(v, 0), "non-finite number in JSON")
		b.WriteString(Repr(v))
	}
	var write func(v any)
	list := func(n int, item func(i int)) {
		b.WriteByte('[')
		for i := range n {
			if i > 0 {
				b.WriteString(comma)
			}
			item(i)
		}
		b.WriteByte(']')
	}
	write = func(v any) {
		switch v := v.(type) {
		case *Object:
			b.WriteByte('{')
			for i, k := range v.keys {
				if i > 0 {
					b.WriteString(comma)
				}
				write(k)
				b.WriteString(colon)
				write(v.values[k])
			}
			b.WriteByte('}')
		case []any:
			list(len(v), func(i int) { write(v[i]) })
		case []*Object:
			list(len(v), func(i int) { write(v[i]) })
		case []float64:
			list(len(v), func(i int) { float(v[i]) })
		case [][]float64:
			list(len(v), func(i int) { write(v[i]) })
		case []int:
			list(len(v), func(i int) { write(v[i]) })
		case float64:
			float(v)
		default:
			b.Write(Must(json.Marshal(v)))
		}
	}
	write(v)
	return b.Bytes()
}

// Equal compares JSON values. Numbers compare by value and objects without
// regard to the order of their keys.
func Equal(a, b any) bool {
	number := func(v any) bool {
		switch v.(type) {
		case float64, int64, int:
			return true
		}
		return false
	}
	list := func(v any) ([]any, bool) {
		switch v := v.(type) {
		case []any:
			return v, true
		case []float64:
			return Map(v, func(x float64) any { return x }), true
		case [][]float64:
			return Map(v, func(x []float64) any { return x }), true
		}
		return nil, false
	}
	if number(a) && number(b) {
		return Number(a) == Number(b)
	}
	if p, ok := a.(*Object); ok {
		q, ok := b.(*Object)
		if !ok || p.Len() != q.Len() {
			return false
		}
		return !slices.ContainsFunc(p.keys, func(k string) bool { return !q.Has(k) || !Equal(p.values[k], q.values[k]) })
	}
	if p, ok := list(a); ok {
		q, ok := list(b)
		return ok && slices.EqualFunc(p, q, Equal)
	}
	return a == b
}

// ReadJSON decodes a plain or gzip-compressed (.gz) file.
func ReadJSON(path string) any {
	data := Must(os.ReadFile(path))
	if strings.HasSuffix(path, ".gz") {
		data = Must(io.ReadAll(Must(gzip.NewReader(bytes.NewReader(data)))))
	}
	return Decode(data)
}

// ReadObject decodes a file that holds a JSON object.
func ReadObject(path string) *Object {
	o, ok := ReadJSON(path).(*Object)
	Assert(ok, "%s holds no JSON object", path)
	return o
}

// Gzip compresses reproducibly, without a time stamp.
func Gzip(data []byte) []byte {
	var b bytes.Buffer
	w := Must(gzip.NewWriterLevel(&b, gzip.BestCompression))
	Must(w.Write(data))
	Check(w.Close())
	return b.Bytes()
}

// WriteJSON encodes v compactly, compressed for .gz files.
func WriteJSON(path string, v any) {
	data := Encode(v, true)
	if strings.HasSuffix(path, ".gz") {
		data = Gzip(data)
	}
	WriteFile(path, data)
}

// WriteFile replaces a file.
func WriteFile(path string, data []byte) { Check(os.WriteFile(path, data, 0o644)) }

// MakeDir creates a directory and its parents.
func MakeDir(path ...string) string {
	p := filepath.Join(path...)
	Check(os.MkdirAll(p, 0o755))
	return p
}

// Exists reports whether the path can be read.
func Exists(path string) bool { _, err := os.Stat(path); return err == nil }
