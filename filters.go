package filters

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/bowerbird-si/goblade"
	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/carbon"
	"github.com/bowerbird-si/laravel-go-format/php"
	"github.com/bowerbird-si/laravel-go-format/str"
)

var (
	// ErrMissingFilter matches PHP's MissingBladeFilterException, for example for "unknown".
	ErrMissingFilter = errors.New("missing Blade filter")
	// ErrReservedFilter matches registration of a name such as "trim" that PHP resolves as a built-in.
	ErrReservedFilter = errors.New("reserved Blade filter")
	// ErrArgument matches invalid BladeFilters arguments, for example a slice passed to trim.
	ErrArgument = errors.New("invalid Blade filter argument")
)

const maxFilterBytes = 8 << 20

// Func runs a BladeFilters macro on a value and its positional arguments.
// For example, func(v any, _ ...any) (any, error) { return Text(v) }.
type Func func(value any, args ...any) (any, error)

// Filters is an application-local BladeFilters registry. Its zero value is
// ready for use, and registered functions may be invoked concurrently.
type Filters struct {
	mu     sync.RWMutex
	custom map[string]Func
}

// New creates a BladeFilters registry with the built-ins and Str fallback.
func New() *Filters { return &Filters{} }

// Register adds or replaces a BladeFilters macro, for example Register("label", label).
// Macro names are case-sensitive. Built-in names are reserved in every ASCII case.
func (f *Filters) Register(name string, fn Func) error {
	if builtins[fold(name)] != nil || fold(name) == "hasmacro" {
		return fmt.Errorf("%w: %s", ErrReservedFilter, name)
	}
	if nameEnd(name, 0) != len(name) || name == "" || fn == nil {
		return fmt.Errorf("%w: invalid macro name or function", ErrArgument)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.custom == nil {
		f.custom = make(map[string]Func)
	}
	f.custom[name] = fn
	return nil
}

// Contains implements BladeFilters::hasMacro, for example Contains("label").
func (f *Filters) Contains(name string) bool { return f.lookup(name) != nil }

func (f *Filters) lookup(name string) Func {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.custom[name]
}

// Extend implements BladeFilters::mixin. With replace false, existing names win.
func (f *Filters) Extend(other *Filters, replace bool) {
	if other == nil || f == other {
		return
	}
	other.mu.RLock()
	additions := maps.Clone(other.custom)
	other.mu.RUnlock()
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.custom == nil {
		f.custom = make(map[string]Func, len(additions))
	}
	for name, fn := range additions {
		if replace || f.custom[name] == nil {
			f.custom[name] = fn
		}
	}
}

// Clear implements BladeFilters::flushMacros. The built-ins and Str remain available.
func (f *Filters) Clear() {
	f.mu.Lock()
	defer f.mu.Unlock()
	clear(f.custom)
}

// Apply resolves a BladeFilters call, for example Apply("substr", "abc", 1).
// Resolution checks built-ins, exact macro names, then Str methods.
func (f *Filters) Apply(name string, value any, args ...any) (any, error) {
	return f.apply(context.Background(), name, value, args)
}

func (f *Filters) apply(ctx context.Context, name string, value any, args []any) (any, error) {
	key := fold(name)
	if key == "hasmacro" {
		name, ok := value.(string)
		return ok && f.Contains(name), nil
	}
	fn := builtins[key]
	if fn == nil {
		fn = f.lookup(name)
	}
	if fn == nil {
		return applyStr(ctx, name, value, args)
	}
	out, err := fn(value, args...)
	if err != nil {
		return nil, fmt.Errorf("filter %q: %w", name, err)
	}
	return limitResult(out)
}

func limitResult(out any) (any, error) {
	switch x := out.(type) {
	case string:
		if len(x) > maxFilterBytes {
			return nil, goblade.ErrLimit
		}
	case []string:
		if len(x) > format.DefaultLimits().MaxCollectionItems {
			return nil, goblade.ErrLimit
		}
	}
	return out, nil
}

var builtins = map[string]Func{
	"currency": currency, "date": date, "trim": textFilter(php.Trim),
	"substr": substr, "ucfirst": textFilter(upperFirst),
	"lcfirst": textFilter(str.Lcfirst), "reverse": textFilter(str.Reverse),
}

func textFilter(transform func(string) string) Func {
	return func(value any, _ ...any) (any, error) {
		s, err := boundedText(value)
		if err != nil {
			return nil, err
		}
		return transform(s), nil
	}
}

func boundedText(value any) (string, error) {
	s, err := Text(value)
	if len(s) > maxFilterBytes {
		return "", goblade.ErrLimit
	}
	return s, err
}

func textArg(args []any, pos int, fallback string) (string, error) {
	if pos >= len(args) {
		return fallback, nil
	}
	return boundedText(args[pos])
}

func currency(value any, args ...any) (any, error) {
	s, err := boundedText(value)
	if err != nil {
		return nil, err
	}
	symbol, err := textArg(args, 0, "$")
	if err != nil {
		return nil, err
	}
	if len(s)+len(symbol)+1 > maxFilterBytes {
		return nil, goblade.ErrLimit
	}
	if len(args) > 1 && !truthy(args[1]) {
		return s + " " + symbol, nil
	}
	return symbol + " " + s, nil
}

func substr(value any, args ...any) (any, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("%w: substr requires a start offset", ErrArgument)
	}
	s, err := boundedText(value)
	if err != nil {
		return nil, err
	}
	start, err := Integer(args[0])
	if err != nil {
		return nil, err
	}
	if len(args) == 1 || args[1] == nil {
		return php.MbSubstr(s, start)
	}
	length, err := Integer(args[1])
	if err != nil {
		return nil, err
	}
	return php.MbSubstr(s, start, length)
}

func date(value any, args ...any) (any, error) {
	s, err := boundedText(value)
	if err != nil {
		return nil, err
	}
	layout, err := textArg(args, 0, "Y-m-d")
	if err != nil {
		return nil, err
	}
	// The PHP layout formatter can expand each byte into a weekday, zone or full date.
	if len(layout) > maxFilterBytes/32 {
		return nil, goblade.ErrLimit
	}
	t := absoluteDate(strings.TrimSpace(s))
	return carbon.Format(carbon.FromTime(t), layout), nil
}

func fold(s string) string {
	for i := range len(s) {
		if s[i] >= 'A' && s[i] <= 'Z' {
			b := []byte(s)
			for j := i; j < len(b); j++ {
				if b[j] >= 'A' && b[j] <= 'Z' {
					b[j] += 'a' - 'A'
				}
			}
			return string(b)
		}
	}
	return s
}

func splitISODateClock(input string) (string, string, bool) {
	for i := 1; i+1 < len(input); i++ {
		if (input[i] == 'T' || input[i] == 't') && digit(input[i-1]) && digit(input[i+1]) {
			return input[:i], input[i+1:], true
		}
	}
	return input, "", false
}

func titleCaseASCIIWords(s string) string {
	var b []byte
	inWord := false
	for i := range len(s) {
		c := s[i]
		isUpper := c >= 'A' && c <= 'Z'
		isLower := c >= 'a' && c <= 'z'
		if isUpper || isLower {
			want := c
			if !inWord && isLower {
				want = c - ('a' - 'A')
			} else if inWord && isUpper {
				want = c + ('a' - 'A')
			}
			if want != c {
				if b == nil {
					b = []byte(s)
				}
				b[i] = want
			}
			inWord = true
		} else {
			inWord = false
		}
	}
	if b == nil {
		return s
	}
	return string(b)
}

func absoluteDate(input string) time.Time {
	epoch := time.Unix(0, 0).UTC()
	if len(input) > 256 {
		return epoch
	}
	date, clock, hasClock := splitISODateClock(input)
	if !hasClock {
		date = input
		if i := strings.LastIndexByte(date, ' '); i >= 0 && strings.Contains(date[i+1:], ":") {
			date, clock = date[:i], date[i+1:]
		}
	}
	normalizedDate := titleCaseASCIIWords(date)
	// Use a four-digit layout before short-year layouts so years such as 0099 stay literal.
	layouts := [...]string{
		"2006-1-2", "2006/1/2", "2006.1.2", "2-1-2006", "2.1.2006", "1/2/2006", "20060102",
		"2 January 2006", "January 2, 2006", "January 2 2006", "2 Jan 2006", "Jan 2, 2006", "Jan 2 2006",
		"2-1-06", "2.1.06", "1/2/06", "2 Jan 06", "Jan 2 06", "Jan 2, 06",
	}
	for _, layout := range layouts {
		parsed, err := time.Parse(layout, normalizedDate)
		if err != nil {
			continue
		}
		// PHP uses a 1970 pivot; Go's short-year layouts pivot at 1969.
		if parsed.Year() == 1969 && !strings.Contains(layout, "2006") {
			parsed = parsed.AddDate(100, 0, 0)
		}
		if clock == "" && !hasClock {
			return parsed
		}
		if strings.ContainsAny(clock, ".,") {
			break
		}
		for _, timeLayout := range [...]string{"15:04:05", "15:04"} {
			for _, zone := range [...]string{"", "Z07:00", "Z0700", "Z07"} {
				if at, err := time.Parse(timeLayout+zone, clock); err == nil {
					return time.Date(parsed.Year(), parsed.Month(), parsed.Day(), at.Hour(), at.Minute(), at.Second(), 0, at.Location()).UTC()
				}
			}
		}
		break
	}
	return epoch
}

func upperFirst(s string) string {
	// PHP's BladeFilters uppercases the first code point, including full
	// mappings such as ß to SS and ǆ to Ǆ.
	if s == "" {
		return s
	}
	_, width := utf8.DecodeRuneInString(s)
	return str.Upper(s[:width]) + s[width:]
}
