package filters

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
	"unicode/utf8"

	"github.com/bowerbird-si/goblade"
)

type fixtureCase struct {
	ID, Call, Template string
	Rust               *string
	Args               []any
	Macros             []string
	Data               map[string]any
}

type fixtureResult struct {
	Kind    string          `json:"kind"`
	Text    *string         `json:"text,omitempty"`
	Bytes   string          `json:"bytes,omitempty"`
	Value   json.RawMessage `json:"value,omitempty"`
	Message string          `json:"message,omitempty"`
}

type fixtureDifference struct {
	PHP    json.RawMessage `json:"php"`
	Go     fixtureResult   `json:"go"`
	Reason string          `json:"reason"`
}

func readCases(t *testing.T, path string, out any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	if err := d.Decode(out); err != nil {
		t.Fatal(err)
	}
}

func TestConformance(t *testing.T) {
	var differences map[string]map[string]fixtureDifference
	readCases(t, "testdata/differences.json", &differences)
	total := 0
	for _, group := range []string{"filters", "resolve", "str", "echo", "compile"} {
		var inputs struct {
			Defaults struct{ Data map[string]any }
			Cases    []fixtureCase
		}
		var expected struct{ Cases []json.RawMessage }
		readCases(t, filepath.Join("testdata/cases", group+".json"), &inputs)
		readCases(t, filepath.Join("testdata/conformance", group+".json"), &expected)

		rows := make(map[string]json.RawMessage, len(expected.Cases))
		for _, raw := range expected.Cases {
			var key struct{ ID string }
			if err := json.Unmarshal(raw, &key); err != nil || key.ID == "" || rows[key.ID] != nil {
				t.Fatalf("%s: invalid or duplicate fixture %s", group, raw)
			}
			rows[key.ID] = raw
		}
		for _, c := range inputs.Cases {
			total++
			t.Run(group+"/"+c.ID, func(t *testing.T) {
				raw, ok := rows[c.ID]
				if !ok {
					t.Fatal("PHP fixture is missing or listed twice")
				}
				delete(rows, c.ID)
				want := phpResult(t, raw)
				got := runFixture(t, group, c, inputs.Defaults.Data)
				match := sameFixtureResult(got, want) ||
					(got.Kind == "argument" && want.Kind == "php-argument")
				d, documented := differences[group][c.ID]
				if documented {
					delete(differences[group], c.ID)
					if strings.TrimSpace(d.Reason) == "" || !sameJSON(raw, d.PHP) {
						t.Errorf("divergence needs a reason and the exact PHP record: %s", raw)
					}
					if match {
						t.Error("stale divergence: Go now matches PHP")
					}
					if !sameFixtureResult(got, d.Go) {
						t.Errorf("Go = %s; expected documented outcome %s", jsonText(got), jsonText(d.Go))
					}
				} else if !match {
					t.Errorf("PHP %s; Go = %s", raw, jsonText(got))
				}
			})
		}
		if len(rows) != 0 || len(differences[group]) != 0 {
			t.Errorf("%s has %d unused PHP fixtures and %d unused divergence entries", group, len(rows), len(differences[group]))
		}
		delete(differences, group)
	}
	if total != 546 || len(differences) != 0 {
		t.Fatalf("replayed %d fixtures; unknown divergence groups: %v", total, differences)
	}
}

func jsonText(v any) string {
	x, _ := json.Marshal(v)
	return string(x)
}

func sameJSON(a, b json.RawMessage) bool {
	decode := func(raw json.RawMessage) any {
		var v any
		r := json.NewDecoder(bytes.NewReader(raw))
		r.UseNumber()
		_ = r.Decode(&v)
		return v
	}
	return len(a) > 0 && len(b) > 0 && reflect.DeepEqual(decode(a), decode(b))
}

func sameFixtureResult(a, b fixtureResult) bool {
	if a.Kind != b.Kind || a.Message != b.Message || a.Bytes != b.Bytes {
		return false
	}
	switch a.Kind {
	case "text":
		return a.Text != nil && b.Text != nil && *a.Text == *b.Text
	case "value":
		return sameJSON(a.Value, b.Value)
	default:
		return true
	}
}

func phpResult(t *testing.T, raw json.RawMessage) fixtureResult {
	t.Helper()
	type thrown struct{ Class, Message string }
	var row struct {
		Text    *string
		Bytes   string
		Value   json.RawMessage
		Error   *thrown
		Compile *struct{ Error *thrown }
	}
	if err := json.Unmarshal(raw, &row); err != nil {
		t.Fatal(err)
	}
	if row.Error == nil && row.Compile != nil {
		row.Error = row.Compile.Error
	}
	switch {
	case row.Error != nil:
		class := row.Error.Class[strings.LastIndexByte(row.Error.Class, '\\')+1:]
		switch class {
		case "ArgumentCountError", "ErrorException", "TypeError", "ValueError":
			return fixtureResult{Kind: "php-argument"}
		case "MissingBladeFilterException":
			return fixtureResult{Kind: "missing", Message: row.Error.Message}
		default:
			return fixtureResult{Kind: "php-error", Message: row.Error.Class}
		}
	case row.Text != nil:
		return fixtureResult{Kind: "text", Text: row.Text}
	case row.Bytes != "":
		return fixtureResult{Kind: "bytes", Bytes: row.Bytes}
	case row.Value != nil:
		return fixtureResult{Kind: "value", Value: row.Value}
	default:
		return fixtureResult{Kind: "no-output"}
	}
}

func goResult(v any, err error) fixtureResult {
	if err != nil {
		kind := "error"
		msg := err.Error()
		switch {
		case errors.Is(err, ErrArgument):
			kind = "argument"
		case errors.Is(err, ErrMissingFilter):
			kind = "missing"
			msg = strings.TrimPrefix(msg, ErrMissingFilter.Error()+": ")
		case errors.Is(err, goblade.ErrSyntax):
			kind = "syntax"
		case errors.Is(err, goblade.ErrType):
			kind = "type"
		case errors.Is(err, goblade.ErrLimit):
			kind = "limit"
		case errors.Is(err, goblade.ErrRender):
			kind = "render"
		}
		var engine *goblade.Error
		if errors.As(err, &engine) {
			msg = engine.Message
			if kind == "missing" {
				msg = strings.TrimPrefix(msg, ErrMissingFilter.Error()+": ")
			}
		}
		return fixtureResult{Kind: kind, Message: msg}
	}
	switch s := v.(type) {
	case string:
		if !utf8.ValidString(s) {
			return fixtureResult{Kind: "bytes", Bytes: base64.StdEncoding.EncodeToString([]byte(s))}
		}
		return fixtureResult{Kind: "text", Text: &s}
	default:
		return fixtureResult{Kind: "value", Value: []byte(jsonText(v))}
	}
}

func runFixture(t *testing.T, group string, c fixtureCase, defaults map[string]any) fixtureResult {
	t.Helper()
	if group == "compile" {
		return goResult(Precompile(goblade.Source{Text: c.Template}))
	}
	registry := fixtureRegistry(t, c.Macros)
	if group != "echo" {
		if len(c.Args) == 0 {
			return fixtureResult{Kind: "arity", Message: "Apply requires the value position"}
		}
		args := fixtureValue(c.Args).([]any)
		return goResult(registry.Apply(c.Call, args[0], args[1:]...))
	}
	template := c.Template
	if c.Rust != nil {
		template = *c.Rust
	}
	if translated, ok := goTemplates[c.ID]; ok {
		template = translated
	}
	data := make(map[string]any, len(defaults)+len(c.Data))
	for _, fields := range []map[string]any{defaults, c.Data} {
		for k, v := range fields {
			data[k] = fixtureValue(v)
		}
	}
	views := fstest.MapFS{
		"components/alert.blade.html": {Data: []byte("<div {{ attributes }}>{{ title }}{{ slot }}</div>")},
		"partial.blade.html":          {Data: []byte("[{{ k }}]")},
	}
	extensions := Extensions(WithFilters(registry))
	engine := goblade.New(append(extensions, goblade.WithLoader(goblade.FSLoader(views)))...)
	return goResult(engine.RenderString(template, data))
}

func fixtureValue(value any) any {
	switch v := value.(type) {
	case json.Number:
		if n, err := v.Int64(); err == nil {
			return n
		}
		n, _ := v.Float64()
		return n
	case []any:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = fixtureValue(x)
		}
		return out
	case map[string]any:
		if len(v) == 1 && v["$object"] != nil {
			return fixtureValue(v["$object"])
		}
		out := make(map[string]any, len(v))
		for k, x := range v {
			out[k] = fixtureValue(x)
		}
		return out
	default:
		return v
	}
}

func fixtureRegistry(t *testing.T, names []string) *Filters {
	t.Helper()
	f := New()
	for _, name := range names {
		var key string
		var fn Func
		switch name {
		case "blade-exclaim":
			key = "exclaim"
			fn = func(v any, args ...any) (any, error) {
				s, err := Text(v)
				if err != nil {
					return nil, err
				}
				end, err := textArg(args, 0, "!")
				return s + end, err
			}
		case "blade-wrap":
			key = "wrap"
			fn = func(v any, args ...any) (any, error) {
				s, err := Text(v)
				if err != nil {
					return nil, err
				}
				left, err := textArg(args, 0, "[")
				if err != nil {
					return nil, err
				}
				right, err := textArg(args, 1, "]")
				return left + s + right, err
			}
		case "blade-slug-override":
			key = "slug"
			fn = func(v any, _ ...any) (any, error) {
				s, err := Text(v)
				return "macro:" + s, err
			}
		case "blade-trim-shadow":
			err := f.Register("trim", func(v any, _ ...any) (any, error) { return v, nil })
			if !errors.Is(err, ErrReservedFilter) {
				t.Fatalf("trim registration: %v", err)
			}
			continue
		case "str-shout":
			key = "shout"
			fn = func(v any, _ ...any) (any, error) {
				s, err := Text(v)
				return strings.ToUpper(s) + "!", err
			}
		default:
			t.Fatal(fmt.Errorf("unknown fixture macro %q", name))
		}
		if err := f.Register(key, fn); err != nil {
			t.Fatal(err)
		}
	}
	return f
}

// These cases use Go syntax where the fixture owner's Rust transfer uses
// Rust syntax. Retain the PHP input and output in the shared case files.
var goTemplates = map[string]string{
	"value-function-call":      "{{ php.strtolower('Function Test') | slug }}",
	"value-ternary":            "{{ flag ? 'yes' : 'no' | upper }}",
	"context-php-block":        "@code word := \"c\"\n@endcode\n{{ word | upper }}",
	"bitwise-pipe-inside-call": "{{ php.trim('a' | 'b') | upper }}",
	"closure-then-filter":      "{{ func(x) => x + 1 | upper }}",
	"closure-arguments":        "{{ collect(items).filter(func(row) => row.on).count() | upper }}",
}

func TestStrInventory(t *testing.T) {
	var oracle struct {
		Methods []struct{ Name string }
	}
	readCases(t, "testdata/conformance/str-methods.json", &oracle)
	var direct struct{ Cases []fixtureCase }
	readCases(t, "testdata/cases/str.json", &direct)
	methods := make(map[string]bool)
	for _, c := range direct.Cases {
		methods[fold(c.Call)] = true
	}

	php := make(map[string]string)
	for _, method := range oracle.Methods {
		php[fold(method.Name)] = method.Name
	}
	for name := range strMethods {
		if php[name] == "" || !methods[name] {
			t.Errorf("Str helper %q needs a public PHP method and a conformance case", name)
		}
	}
	for name := range extraStr {
		if php[name] == "" || !methods[name] {
			t.Errorf("Str filter %q needs a public PHP method and a conformance case", name)
		}
	}
	f := New()
	for key, name := range php {
		if strMethods[key] != "" || extraStr[key] != nil || builtins[key] != nil || key == "hasmacro" {
			continue
		}
		if _, err := f.Apply(name, "value"); !errors.Is(err, ErrMissingFilter) {
			t.Errorf("unlisted Str method %q: %v", name, err)
		}
	}
}
