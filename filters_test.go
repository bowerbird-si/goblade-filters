package filters

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade"
)

func TestRegistry(t *testing.T) {
	f := New()
	override := func(any, ...any) (any, error) { return "macro", nil }
	for _, name := range []string{"TRIM", "Currency", "substr", "date", "lcfirst", "ucfirst", "reverse", "HasMacro"} {
		if err := f.Register(name, override); !errors.Is(err, ErrReservedFilter) {
			t.Errorf("Register(%s): %v", name, err)
		}
	}
	for _, name := range []string{"", "1a", "foo-bar", "fóo"} {
		if err := f.Register(name, override); !errors.Is(err, ErrArgument) {
			t.Errorf("Register(%s): %v", name, err)
		}
	}
	for _, name := range []string{"slug", "ltrim", "rtrim"} {
		if err := f.Register(name, override); err != nil {
			t.Fatal(err)
		}
		assertApply(t, f, "macro", name, " A B ")
	}
	assertApply(t, f, "a-b", "Slug", " A B ")
	assertApply(t, f, true, "hasMacro", "slug")
	assertApply(t, f, false, "hasMacro", "Slug")

	other := New()
	if err := other.Register("slug", func(any, ...any) (any, error) { return "other", nil }); err != nil {
		t.Fatal(err)
	}
	f.Extend(other, false)
	assertApply(t, f, "macro", "slug", "a b")
	f.Extend(other, true)
	assertApply(t, f, "other", "slug", "a b")
	if err := f.Register("slug", override); err != nil {
		t.Fatal(err)
	}
	assertApply(t, f, "macro", "slug", "a b")
	f.Clear()
	assertApply(t, f, "a-b", "slug", "a b")
	assertApply(t, f, "a", "ltrim", "  a")
	assertApply(t, f, "a", "rtrim", "a  ")
	for _, name := range []string{"random", "password", "uuid", "macro", "toStringOr", "getenv"} {
		if _, err := f.Apply(name, "x"); !errors.Is(err, ErrMissingFilter) {
			t.Errorf("Apply(%s): %v", name, err)
		}
	}
}

func assertApply(t *testing.T, f *Filters, want any, name string, value any, args ...any) {
	t.Helper()
	got, err := f.Apply(name, value, args...)
	if got != want || err != nil {
		t.Fatalf("Apply(%q) = %#v, %v; want %#v", name, got, err, want)
	}
}

func TestCoercion(t *testing.T) {
	for _, value := range []any{"1junk", "0x12", "1_2", "\u00a01", "9223372036854775808", "-9223372036854775809", []int{1}, 1e30} {
		if _, err := Integer(value); !errors.Is(err, ErrArgument) {
			t.Errorf("Integer(%v): %v", value, err)
		}
	}
	for _, row := range []struct {
		value any
		want  int64
	}{
		{nil, 0}, {true, 1}, {"\t 2e1 ", 20}, {-2.9, -2}, {"+9007199254740993", 9007199254740993},
		{"-9223372036854775808", -9223372036854775808},
	} {
		if got, err := Integer(row.value); err != nil || got != row.want {
			t.Errorf("Integer(%v) = %d, %v; want %d", row.value, got, err, row.want)
		}
	}
}

func TestCompilerBoundaries(t *testing.T) {
	f := New()
	views := fstest.MapFS{"components/card.blade.html": {Data: []byte("[{{ title }}]")}}
	e := goblade.New(append(Extensions(WithFilters(f)), goblade.WithLoader(goblade.FSLoader(views)))...)
	for _, tt := range []struct{ source, want string }{
		{"{{\n ' A '\n | trim\n | lower\n }}", "a"},
		{"{{ 'a|b' /* look | here */ | upper }}", "A|B"},
		{"{{ 'a' // a | bar\n| upper }}", "A"},
		{"{{ ['a|b'][0] | upper }}", "A|B"},
		{"{{ 1. | currency }}", "$ 1"},
		{"{{ (func(s) => s)('a') | upper }}", "A"},
		{"{{-- {{ 'a' | upper }} --}}{{ 'b' | upper }}", "B"},
		{"@verbatim{{ 'a' | upper }}@endverbatim{{ 'b' | upper }}", "{{ 'a' | upper }}B"},
		{"@{{ 'a' | upper }}{{ 'b' | upper }}", "{{ 'a' | upper }}B"},
		{"<span title=\"{{ '<a>' | upper }}\"></span><!-- {{ 'b' | upper }} -->", "<span title=\"&lt;A&gt;\"></span><!-- B -->"},
		{"<x-card title=\"a {{ 'x|y' | upper }} b\" />", "[a X|Y b]"},
		{"<x:card title={{ 'a' | upper }} />", "[A]"},
		{"<x-card title=\"{{ '<b> & \\'x\\'' | upper }}\" />", "[&amp;lt;B&amp;gt; &amp;amp; &amp;#039;X&amp;#039;]"},
		{"@code word := `@endcode {{ 'a' | upper }}`\n@endcode:{{ 'b' | upper }}", ":B"},
	} {
		got, err := e.RenderString(tt.source, nil)
		if got != tt.want || err != nil {
			t.Errorf("%s\ngot %q, %v; want %q", tt.source, got, err, tt.want)
		}
		if strings.Contains(tt.source, "{{--") {
			continue
		}
		lowered, err := Precompile(goblade.Source{Text: tt.source})
		if err != nil {
			t.Fatal(err)
		}
		if got, err := e.RenderString(lowered, nil); got != tt.want || err != nil {
			t.Errorf("Precompile(%s): %q, %v", tt.source, got, err)
		}
	}
	for _, source := range []string{
		"{!! value | upper !!}", "@php {{ 'x' | upper }} @endphp", "<?php echo \"{{ x | upper }}\"; ?>",
		"<x-card :title=\"'x' | upper\" />", "{{ value }}", "@include('partial', {k: \"{{ x | upper }}\"})",
	} {
		got, err := Precompile(goblade.Source{Text: source})
		if got != source || err != nil {
			t.Errorf("Precompile(%q) = %q, %v", source, got, err)
		}
	}
}

func TestEscaping(t *testing.T) {
	f := New()
	if err := f.Register("trusted", func(any, ...any) (any, error) {
		return goblade.TrustedHTML("<i>markup</i>"), nil
	}); err != nil {
		t.Fatal(err)
	}
	e := goblade.New(Extensions(WithFilters(f))...)
	input := "{{ name | upper }} <b>\x00 &"
	got, err := e.RenderString("{{ value | trim }}|{{ value | trusted }}|{!! html !!}", map[string]any{
		"value": input, "html": goblade.TrustedHTML("<q>HTML</q>"),
	})
	if err != nil || got != "{{ name | upper }} &lt;b&gt;\x00 &amp;|&lt;i&gt;markup&lt;/i&gt;|<q>HTML</q>" {
		t.Fatalf("render: %q, %v", got, err)
	}
	if _, err := e.RenderString("{!! value | trusted !!}", map[string]any{"value": input}); !errors.Is(err, goblade.ErrSyntax) {
		t.Fatalf("raw echo: %v", err)
	}
	_, err = e.RenderString("{{ value | missing }}", map[string]any{"value": "a"})
	if !errors.Is(err, ErrMissingFilter) || !errors.Is(err, goblade.ErrRender) {
		t.Fatalf("missing filter should retain the sentinel and goblade render kind: %v", err)
	}
}

func TestResourceLimits(t *testing.T) {
	if _, err := Rewrite("value" + strings.Repeat(" | trim", maxStages+1)); !errors.Is(err, goblade.ErrLimit) {
		t.Fatalf("chain limit: %v", err)
	}
	if _, err := Precompile(goblade.Source{Text: strings.Repeat("a", maxFilterBytes+1)}); !errors.Is(err, goblade.ErrLimit) {
		t.Fatalf("source limit: %v", err)
	}
	e := goblade.New(Extensions()...)
	if _, err := e.RenderString("{{ 'x' | repeat:999999999 }}", nil); !errors.Is(err, goblade.ErrLimit) {
		t.Fatalf("Str result limit: %v", err)
	}
	e = goblade.New(append(Extensions(), goblade.MaxSourceBytes(32))...)
	if _, err := e.RenderString("{{ 'x' | trim | upper }}", nil); !errors.Is(err, goblade.ErrLimit) {
		t.Fatalf("lowered source limit: %v", err)
	}
}

func TestConcurrentRegistry(t *testing.T) {
	f := New()
	e := goblade.New(Extensions(WithFilters(f))...)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 40 {
				if err := f.Register("suffix", func(v any, _ ...any) (any, error) {
					s, err := Text(v)
					return s + "!", err
				}); err != nil {
					t.Error(err)
				}
				got, err := e.RenderString("{{ 'a' | upper | suffix }}", nil)
				if err != nil || got != "A!" {
					t.Errorf("render = %q, %v", got, err)
				}
			}
		})
	}
	wg.Wait()
}

func FuzzPrecompile(f *testing.F) {
	for _, seed := range []string{
		"<x-card title=\"{{ 'x|y' | upper }}\"/>", "@verbatim{{ x | trim }}@endverbatim",
		"{{ '}}' | trim | upper }}", "@code x := `@endcode {{ x | trim }}`\n@endcode:",
		"{{ (func(x) => x)('a') | trim }}", "{{ 'a' // line\n | upper }}",
		"{{ 'a' | padLeft:2, '-' }}", "{!! x | upper !!}", "@{{x | trim}}", "{{ x | | trim }}",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		if len(source) > 16<<10 {
			t.Skip()
		}
		out, err := Precompile(goblade.Source{Text: source})
		if err != nil {
			return
		}
		if len(out) > len(source)*16 {
			t.Fatalf("excessive source growth (%d to %d)", len(source), len(out))
		}
		again, err := Precompile(goblade.Source{Text: out})
		if err != nil || again != out {
			t.Fatalf("precompiler is not idempotent on %q: %v", source, err)
		}
	})
}

func FuzzRenderFiltered(f *testing.F) {
	for _, seed := range []string{"<script>", "{{ name | upper }}", "'\"&", "\x00", "é|ß"} {
		f.Add(seed)
	}
	e := goblade.New(Extensions()...)
	baseline := goblade.New()
	f.Fuzz(func(t *testing.T, data string) {
		if len(data) > 16<<10 {
			t.Skip()
		}
		values := map[string]any{"data": data}
		want, err := baseline.RenderString("{{ data }}", values)
		if err != nil {
			t.Fatal(err)
		}
		got, err := e.RenderString("{{ data | reverse | reverse }}", values)
		// Unicode reverse replaces malformed UTF-8 bytes with replacement runes.
		if strings.ToValidUTF8(data, "") != data {
			return
		}
		if err != nil || got != want {
			t.Fatalf("filtered = %q, %v; unfiltered = %q", got, err, want)
		}
	})
}

func TestExactLowering(t *testing.T) {
	for _, value := range []string{"name", "'a|b'", "items[1]", "(func(x) => x)('a')", "flag ? 'a' : 'b'"} {
		input := "\n " + value + " // note\n | trim | substr: 0, (1+1)\n"
		want := echoHelper + "(" + pipeHelper + "((" + value + "), \"trim\"), \"substr\", 0, (1+1))"
		if got, err := Rewrite(input); got != want || err != nil {
			t.Errorf("Rewrite(%q) = %q, %v; want %q", input, got, err, want)
		}
	}
	for _, s := range []string{"name |", "name | | trim", "name | 1", "name | über", "name | 'trim'", "name | trim:", "| trim"} {
		if _, err := Rewrite(s); !errors.Is(err, goblade.ErrSyntax) {
			t.Errorf("Rewrite(%q) error = %v", s, err)
		}
	}
}

func TestGateRegressions(t *testing.T) {
	t.Run("escaped-echo-linear-precompile", func(t *testing.T) {
		src := strings.Repeat("@{{ // }}", 16000) + "|"
		got, err := Precompile(goblade.Source{Text: src})
		if err != nil || got != src {
			t.Fatalf("Precompile failed: err=%v, changed=%v", err, got != src)
		}
	})

	t.Run("component-interpolation-parity", func(t *testing.T) {
		e := goblade.New(append(Extensions(), goblade.WithLoader(goblade.MemoryLoader(map[string]string{
			"components.card": "[{{ title }}]",
		})))...)
		for _, tc := range []struct{ tpl, want string }{
			{`<x-card title="\{{ x | upper }}"/>`, `[\HI]`},
			{`<x-card title="\@{{ x | upper }}"/>`, `[\{{ x | upper }}]`},
			{`<x-card title={{-- note --}}"hello {{ x | upper }}"/>`, `[hello HI]`},
		} {
			got, err := e.RenderString(tc.tpl, map[string]any{"x": "hi"})
			if err != nil || got != tc.want {
				t.Errorf("%s: got %q, %v; want %q", tc.tpl, got, err, tc.want)
			}
		}
	})

	t.Run("in-identifier-and-property", func(t *testing.T) {
		e := goblade.New(Extensions()...)
		for _, tc := range []struct {
			tpl  string
			data map[string]any
			want string
		}{
			{"{{ in | upper }}", map[string]any{"in": "abc"}, "ABC"},
			{"{{ p.in | upper }}", map[string]any{"p": map[string]any{"in": "abc"}}, "ABC"},
			{"{{ p?.in | upper }}", map[string]any{"p": map[string]any{"in": "abc"}}, "ABC"},
		} {
			got, err := e.RenderString(tc.tpl, tc.data)
			if err != nil || got != tc.want {
				t.Errorf("%s: got %q, %v; want %q", tc.tpl, got, err, tc.want)
			}
		}
	})

	t.Run("diagnostic-line-preserved", func(t *testing.T) {
		e := goblade.New(Extensions()...)
		for _, tc := range []struct {
			name string
			tpl  string
			want int
		}{
			{"lf", "{{\n x\n | upper\n }}\n{{ 1 + }}", 5},
			{"comment", "{{ x {{-- a\nb\nc --}} | upper }}\n{{ 1 + }}", 4},
			{"cr", "{{\r x\r | upper\r }}\r{{ 1 + }}", 5},
		} {
			_, err := e.RenderString(tc.tpl, map[string]any{"x": "hi"})
			var ge *goblade.Error
			if !errors.As(err, &ge) || ge.Line != tc.want {
				t.Fatalf("%s (Engine): got err=%v (line=%v); want line %d", tc.name, err, ge, tc.want)
			}
			compiled, err := Precompile(goblade.Source{Text: tc.tpl})
			if err != nil {
				t.Fatalf("%s (Precompile): %v", tc.name, err)
			}
			if got := countLineBreaks(compiled); got != countLineBreaks(tc.tpl) {
				t.Fatalf("%s (Precompile): line breaks = %d, want %d", tc.name, got, countLineBreaks(tc.tpl))
			}
		}
		for _, tc := range []struct {
			tpl  string
			data map[string]any
			want string
		}{
			{"{{ x | up{{-- note --}}per }}", map[string]any{"x": "hi"}, "HI"},
			{"{{ a |{{-- note --}}| b }}", map[string]any{"a": false, "b": true}, "true"},
		} {
			got, err := e.RenderString(tc.tpl, tc.data)
			if err != nil || got != tc.want {
				t.Fatalf("%s: got %q, %v; want %q", tc.tpl, got, err, tc.want)
			}
		}
	})

	t.Run("str-defaults-and-coercion", func(t *testing.T) {
		e := goblade.New(Extensions()...)
		for _, tc := range []struct{ tpl, want string }{
			{"{{ 'abc' | limit }}", "abc"},
			{"{{ 'abc' | limit:'1' }}", "a..."},
			{"{{ 'hello world' | words }}", "hello world"},
			{"{{ 'hello world' | words:'1' }}", "hello..."},
			{"{{ 'hello world' | excerpt }}", "hello world"},
		} {
			got, err := e.RenderString(tc.tpl, nil)
			if err != nil || got != tc.want {
				t.Errorf("%s: got %q, %v; want %q", tc.tpl, got, err, tc.want)
			}
		}
	})

	t.Run("uppercase-month-date", func(t *testing.T) {
		got, err := New().Apply("date", "1 OCTOBER 2024")
		if err != nil || got != "2024-10-01" {
			t.Fatalf("Apply(date, 1 OCTOBER 2024) = %v, %v; want 2024-10-01", got, err)
		}
	})

	t.Run("typed-intermediate-value", func(t *testing.T) {
		reg := New()
		if err := reg.Register("typeName", func(v any, _ ...any) (any, error) {
			return fmt.Sprintf("%T", v), nil
		}); err != nil {
			t.Fatal(err)
		}
		e := goblade.New(Extensions(WithFilters(reg))...)
		got, err := e.RenderString("{{ 'abc' | length | typeName }}", nil)
		if err != nil || got != "int" {
			t.Fatalf("got %q, %v; want int", got, err)
		}
	})

	t.Run("bounded-intermediate-work", func(t *testing.T) {
		reg := New()
		big := strings.Repeat("a", 5000)
		if _, err := reg.Apply("deduplicate", big, strings.Repeat("$0", 2000)); !errors.Is(err, goblade.ErrLimit) {
			t.Fatalf("deduplicate: got %v, want ErrLimit", err)
		}
		if _, err := reg.Apply("ucwords", big, strings.Repeat(" ", 2000)); !errors.Is(err, goblade.ErrLimit) {
			t.Fatalf("ucwords: got %v, want ErrLimit", err)
		}
		bigMap := make(map[string]any, 2000)
		for i := range 2000 {
			bigMap[fmt.Sprintf("k%d", i)] = "v"
		}
		if _, err := reg.Apply("swap", bigMap, big); !errors.Is(err, goblade.ErrLimit) {
			t.Fatalf("swap: got %v, want ErrLimit", err)
		}
		if _, err := reg.Apply("swap", &bigMap, strings.Repeat("a", 10000)); !errors.Is(err, goblade.ErrLimit) {
			t.Fatalf("swap pointer: got %v, want ErrLimit", err)
		}
		longKeys := make(map[string]string, 20)
		for i := range 20 {
			longKeys[fmt.Sprintf("%s%d", strings.Repeat("a", 1000), i)] = "v"
		}
		if _, err := reg.Apply("swap", longKeys, strings.Repeat("a", 10000)); !errors.Is(err, goblade.ErrLimit) {
			t.Fatalf("swap long keys: got %v, want ErrLimit", err)
		}
	})
}
