package filters

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/bowerbird-si/goblade"
	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/str"
)

var strEngine = goblade.New(goblade.WithCache(128))

// The PHP spelling selects one fixed goblade Str helper. View data enters that
// helper as arguments, and a private capture receives the typed result.
var strMethods = func() map[string]string {
	methods := strings.Fields(`
		after afterLast ascii before beforeLast between betweenFirst camel charAt
		chopStart chopEnd contains doesntContain endsWith excerpt headline
		inlineMarkdown is isASCII isJSON isMatch isULID isURL isUUID kebab length
		limit lower ltrim markdown mask match matchAll padBoth padLeft padRight
		plural position remove repeat replace replaceFirst replaceLast replaceMatches
		rtrim singular slug snake squish startsWith studly substrReplace swap
		take title unwrap upper words wrap
	`)
	out := make(map[string]string, len(methods))
	for _, name := range methods {
		out[fold(name)] = name
	}
	return out
}()

var extraStr = map[string]Func{
	"apa": textFilter(str.Apa),
	"containsall": func(v any, a ...any) (any, error) {
		s := v.(string)
		if len(a) < 1 {
			return nil, ErrArgument
		}
		list := reflect.ValueOf(a[0])
		if !list.IsValid() || (list.Kind() != reflect.Array && list.Kind() != reflect.Slice) {
			return nil, ErrArgument
		}
		if list.Len() > format.DefaultLimits().MaxCollectionItems || list.Len() > maxFilterBytes/max(1, len(s)) {
			return nil, goblade.ErrLimit
		}
		values := make([]string, list.Len())
		remaining := maxFilterBytes
		for i := range values {
			var err error
			values[i], err = boundedText(list.Index(i).Interface())
			if err != nil {
				return nil, err
			}
			remaining -= len(values[i])
			if remaining < 0 {
				return nil, goblade.ErrLimit
			}
		}
		return str.ContainsAll(s, values, len(a) > 1 && truthy(a[1])), nil
	},
	"convertcase": func(v any, a ...any) (any, error) {
		// The encoding option is limited to UTF-8 by the Go Str library.
		if len(a) > 1 && a[1] != nil && !isUTF8(a[1]) {
			return nil, ErrArgument
		}
		if len(a) == 0 {
			return str.ConvertCase(v.(string))
		}
		i, err := requiredInt(a[0])
		if err != nil {
			return nil, err
		}
		return str.ConvertCase(v.(string), i)
	},
	"deduplicate": func(v any, a ...any) (any, error) {
		pattern, err := textArg(a, 0, " ")
		if err != nil {
			return nil, err
		}
		text := v.(string)
		if len(pattern) > 1 && len(text) > maxFilterBytes/len(pattern) {
			return nil, goblade.ErrLimit
		}
		s, _ := str.Deduplicate(text, pattern)
		return s, nil
	},
	"doesntendwith":   negateStr("endsWith"),
	"doesntstartwith": negateStr("startsWith"),
	"finish":          affix(str.Finish),
	"start":           affix(str.Start),
	"frombase64": func(v any, a ...any) (any, error) {
		s, ok := str.FromBase64(v.(string), len(a) > 0 && truthy(a[0]))
		if !ok {
			return false, nil
		}
		if !utf8.ValidString(s) {
			return nil, fmt.Errorf("%w: base64 decoded to invalid UTF-8", ErrArgument)
		}
		return s, nil
	},
	"initials": func(v any, a ...any) (any, error) {
		return str.Initials(v.(string), len(a) > 0 && truthy(a[0])), nil
	},
	"numbers": textFilter(str.Numbers),
	"pascal": func(v any, a ...any) (any, error) {
		return str.Pascal(v.(string), len(a) > 0 && truthy(a[0])), nil
	},
	"pluralpascal": pluralVariant(str.PluralPascal),
	"pluralstudly": pluralVariant(str.PluralStudly),
	"replacearray": replaceArray,
	"replaceend":   replaceEdge(str.ReplaceEnd),
	"replacestart": replaceEdge(str.ReplaceStart),
	"substrcount": func(v any, a ...any) (any, error) {
		if len(a) == 0 {
			return nil, ErrArgument
		}
		needle, err := boundedText(a[0])
		if err != nil {
			return nil, err
		}
		var offsets []int
		for i, x := range a[1:min(3, len(a))] {
			if i == 1 && x == nil {
				break
			}
			n, err := requiredInt(x)
			if err != nil {
				return nil, err
			}
			offsets = append(offsets, n)
		}
		return str.SubstrCount(v.(string), needle, offsets...)
	},
	"tobase64": textFilter(str.ToBase64),
	"transliterate": func(v any, a ...any) (any, error) {
		if len(a) == 0 || a[0] == nil {
			return str.Transliterate(v.(string)), nil
		}
		replacement, err := boundedText(a[0])
		if err != nil {
			return nil, err
		}
		s := v.(string)
		if len(replacement) > 1 && len(s) > maxFilterBytes/len(replacement) {
			return nil, goblade.ErrLimit
		}
		return str.Transliterate(s, &replacement), nil
	},
	"ucsplit": func(v any, _ ...any) (any, error) {
		s := v.(string)
		if len(s) > format.DefaultLimits().MaxCollectionItems {
			return nil, goblade.ErrLimit
		}
		return str.Ucsplit(s), nil
	},
	"ucwords": func(v any, a ...any) (any, error) {
		if len(a) == 0 {
			s, _ := str.Ucwords(v.(string))
			return s, nil
		}
		sep, err := boundedText(a[0])
		if err != nil {
			return nil, err
		}
		text := v.(string)
		if len(sep) > 1 && len(text) > maxFilterBytes/len(sep) {
			return nil, goblade.ErrLimit
		}
		s, _ := str.Ucwords(text, sep)
		return s, nil
	},
	"wordcount": func(v any, a ...any) (any, error) {
		chars, err := textArg(a, 0, "")
		if err != nil {
			return nil, err
		}
		return str.WordCount(v.(string), chars), nil
	},
	"wordwrap": wordWrap,
}

func negateStr(method string) Func {
	return func(v any, a ...any) (any, error) {
		result, err := callStr(context.Background(), method, append([]any{v}, a...))
		if err != nil {
			return nil, err
		}
		return !result.(bool), nil
	}
}

func requiredInt(v any) (int, error) {
	if v == nil {
		return 0, ErrArgument
	}
	x, err := Integer(v)
	if err != nil || int64(int(x)) != x {
		return 0, ErrArgument
	}
	return int(x), nil
}

func pluralValue(v any) (format.PhpNumber, error) {
	if v != nil {
		x := reflect.ValueOf(v)
		switch x.Kind() {
		case reflect.Array, reflect.Slice, reflect.Map:
			return format.Int(int64(x.Len())), nil
		}
	}
	s, err := Text(v)
	if err == nil {
		if n, ok := format.FromNumericString(s); ok {
			return n, nil
		}
	}
	return format.PhpNumber{}, ErrArgument
}

func pluralVariant(fn func(string, ...format.PhpNumber) string) Func {
	return func(v any, a ...any) (any, error) {
		if len(a) == 0 {
			return fn(v.(string)), nil
		}
		n, err := pluralValue(a[0])
		if err != nil {
			return nil, err
		}
		return fn(v.(string), n), nil
	}
}

func replaceEdge(fn func(string, string, string) string) Func {
	return func(v any, a ...any) (any, error) {
		if len(a) != 2 {
			return nil, ErrArgument
		}
		replacement, err := boundedText(a[0])
		if err != nil {
			return nil, err
		}
		s, err := boundedText(a[1])
		if err != nil {
			return nil, err
		}
		if len(s)+len(replacement) > maxFilterBytes {
			return nil, goblade.ErrLimit
		}
		return fn(v.(string), replacement, s), nil
	}
}

func replaceArray(v any, a ...any) (any, error) {
	if len(a) != 2 || a[0] == nil {
		return nil, ErrArgument
	}
	items := reflect.ValueOf(a[0])
	if items.Kind() != reflect.Slice && items.Kind() != reflect.Array {
		return nil, ErrArgument
	}
	if items.Len() > format.DefaultLimits().MaxCollectionItems {
		return nil, goblade.ErrLimit
	}
	s, err := boundedText(a[1])
	if err != nil {
		return nil, err
	}
	remaining := maxFilterBytes - len(s)
	replacements := make([]*string, items.Len())
	for i := range replacements {
		value := items.Index(i).Interface()
		if value == nil {
			continue
		}
		replacement, err := boundedText(value)
		if err != nil {
			return nil, err
		}
		remaining -= len(replacement)
		if remaining < 0 {
			return nil, goblade.ErrLimit
		}
		replacements[i] = &replacement
	}
	return str.ReplaceArray(v.(string), replacements, s)
}

func wordWrap(v any, a ...any) (any, error) {
	width := 75
	if len(a) > 0 {
		var err error
		width, err = requiredInt(a[0])
		if err != nil {
			return nil, err
		}
	}
	s := v.(string)
	lineBreak, err := textArg(a, 1, "\n")
	if err != nil {
		return nil, err
	}
	if len(lineBreak) > 1 && len(s) > (maxFilterBytes-len(s))/len(lineBreak) {
		return nil, goblade.ErrLimit
	}
	return str.WordWrap(s, str.WordWrapOptions{Width: width, Break: lineBreak, CutLongWords: len(a) > 2 && truthy(a[2])})
}

func missingFilter(name string) error { return fmt.Errorf("%w: %s", ErrMissingFilter, name) }

func applyStr(ctx context.Context, name string, value any, args []any) (any, error) {
	key := strings.ReplaceAll(fold(name), "_", "")
	method, extra := strMethods[key], extraStr[key]
	if method == "" && extra == nil {
		return nil, missingFilter(name)
	}
	out, err := runStr(ctx, key, method, extra, value, args)
	if err != nil {
		return nil, fmt.Errorf("filter %q: %w", name, err)
	}
	return limitResult(out)
}

func runStr(ctx context.Context, key, method string, extra Func, value any, args []any) (any, error) {
	switch key {
	case "isjson", "isurl", "isuuid", "isulid":
		if value == nil || reflect.TypeOf(value).Kind() != reflect.String {
			return false, nil
		}
	case "convertcase", "deduplicate", "repeat":
		if value == nil {
			return nil, ErrArgument
		}
	case "swap":
		if len(args) != 1 {
			return nil, ErrArgument
		}
		s, err := boundedText(args[0])
		if err != nil {
			return nil, err
		}
		if err := checkSwapBudget(value, len(s)); err != nil {
			return nil, err
		}
		return callStr(ctx, method, []any{value, s})
	}
	s, err := boundedText(value)
	if err != nil {
		return nil, err
	}
	if extra != nil {
		return extra(s, args...)
	}
	if key == "plural" && len(args) > 0 {
		n, err := pluralValue(args[0])
		if err != nil {
			return nil, err
		}
		var count any = n.Int64()
		if n.IsFloat() {
			count = n.Float64()
		}
		if len(args) > 1 && truthy(args[1]) {
			method = "counted"
		}
		args = []any{count}
	}
	if (key == "take" || key == "repeat") && len(args) == 1 {
		n, err := requiredInt(args[0])
		if err != nil {
			return nil, err
		}
		args = []any{n}
	}
	switch key {
	case "limit", "words":
		if len(args) == 0 {
			args = []any{100}
		} else {
			n, err := requiredInt(args[0])
			if err != nil {
				return nil, err
			}
			args = append([]any{n}, args[1:]...)
		}
	case "excerpt":
		if len(args) == 0 {
			args = []any{""}
		}
	}
	return callStr(ctx, method, append([]any{s}, args...))
}

func unwrapValue(v reflect.Value) (reflect.Value, bool) {
	for range 16 {
		if !v.IsValid() || (v.Kind() != reflect.Pointer && v.Kind() != reflect.Interface) {
			return v, true
		}
		if v.IsNil() {
			return reflect.Value{}, true
		}
		v = v.Elem()
	}
	return reflect.Value{}, false
}

func checkSwapBudget(mapping any, subjectLen int) error {
	v, ok := unwrapValue(reflect.ValueOf(mapping))
	if !ok {
		return goblade.ErrLimit
	}
	if !v.IsValid() || v.Kind() != reflect.Map {
		return nil
	}
	if v.Len() > format.DefaultLimits().MaxCollectionItems {
		return goblade.ErrLimit
	}
	if subjectLen > 0 && v.Len() > maxFilterBytes/subjectLen {
		return goblade.ErrLimit
	}
	total, keyBytes := 0, 0
	iter := v.MapRange()
	for iter.Next() {
		k, ok := unwrapValue(iter.Key())
		if !ok {
			return goblade.ErrLimit
		}
		kLen := 1
		if k.IsValid() && k.Kind() == reflect.String {
			kLen = k.Len()
			total += kLen
		}
		keyBytes += max(1, kLen)
		if subjectLen > 0 && keyBytes > maxFilterBytes/subjectLen {
			return goblade.ErrLimit
		}
		val, ok := unwrapValue(iter.Value())
		if !ok {
			return goblade.ErrLimit
		}
		if val.IsValid() && val.Kind() == reflect.String {
			total += val.Len()
		}
		if total > maxFilterBytes {
			return goblade.ErrLimit
		}
	}
	return nil
}

func callStr(ctx context.Context, method string, args []any) (any, error) {
	if len(args) > 64 {
		return nil, goblade.ErrLimit
	}
	var source strings.Builder
	source.WriteString("{{ capture(str.")
	source.WriteString(method)
	source.WriteByte('(')
	for i := range args {
		if i > 0 {
			source.WriteByte(',')
		}
		source.WriteString("args[")
		source.WriteString(strconv.Itoa(i))
		source.WriteByte(']')
	}
	source.WriteString(")) }}")
	var out any
	_, err := strEngine.RenderString(source.String(), map[string]any{
		"args":    args,
		"capture": func(value any) string { out = value; return "" },
	}, goblade.WithContext(ctx))
	if err != nil {
		if errors.Is(err, goblade.ErrLimit) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, err
		}
		return nil, fmt.Errorf("%w: %w", ErrArgument, err)
	}
	if html, ok := out.(goblade.HTML); ok {
		out = html.String()
	}
	return out, nil
}

func isUTF8(value any) bool {
	s, ok := value.(string)
	return ok && strings.EqualFold(s, "UTF-8")
}

func affix(fn func(string, string) string) Func {
	return func(v any, a ...any) (any, error) {
		if len(a) != 1 {
			return nil, ErrArgument
		}
		s := v.(string)
		marker, err := boundedText(a[0])
		if err != nil {
			return nil, err
		}
		if len(s)+len(marker) > maxFilterBytes {
			return nil, goblade.ErrLimit
		}
		return fn(s, marker), nil
	}
}
