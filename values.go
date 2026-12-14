package filters

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"

	"github.com/bowerbird-si/goblade"
	format "github.com/bowerbird-si/laravel-go-format"
	"github.com/bowerbird-si/laravel-go-format/php"
)

// Text returns the text a BladeFilters string operation receives from PHP.
// For example, Text(true) returns "1" and Text(nil) returns an empty string.
func Text(value any) (string, error) {
	switch v := value.(type) {
	case nil:
		return "", nil
	case goblade.HTML:
		return v.String(), nil
	case json.Number:
		if n, ok := format.FromNumericString(string(v)); ok {
			return php.Strval(n), nil
		}
	}
	if value != nil {
		v := reflect.ValueOf(value)
		switch v.Kind() {
		case reflect.String:
			return v.String(), nil
		case reflect.Bool:
			return php.Strval(v.Bool()), nil
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return php.Strval(v.Int()), nil
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			return fmt.Sprint(v.Uint()), nil
		case reflect.Float32, reflect.Float64:
			return php.Strval(v.Float()), nil
		}
	}
	return "", fmt.Errorf("%w: expected string-compatible value, got %T", ErrArgument, value)
}

// Integer reads a BladeFilters integer argument using PHP coercion, for example
// Integer(" 2e1 ") returns 20. A fractional value is truncated toward zero.
func Integer(value any) (int64, error) {
	if value == nil {
		return 0, nil
	}
	v := reflect.ValueOf(value)
	var n format.PhpNumber
	var ok bool
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return v.Int(), nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		if v.Uint() <= math.MaxInt64 {
			return int64(v.Uint()), nil
		}
	case reflect.Bool:
		if v.Bool() {
			return 1, nil
		}
		return 0, nil
	case reflect.Float64, reflect.Float32:
		n, ok = format.Float(v.Float()), true
	case reflect.String:
		s := strings.Trim(v.String(), " \t\n\r\v\f")
		digits := s
		if b := byteAt(digits, 0); b == '+' || b == '-' {
			digits = digits[1:]
		}
		if digits != "" && strings.Trim(digits, "0123456789") == "" {
			if n, err := strconv.ParseInt(s, 10, 64); err == nil {
				return n, nil
			}
		} else {
			n, ok = format.FromNumericString(s)
		}
	}
	if ok {
		if n.IsInt() {
			return n.Int64(), nil
		}
		if x := n.Float64(); x >= -0x1p63 && x < 0x1p63 {
			return int64(x), nil
		}
	}
	return 0, fmt.Errorf("%w: expected integer-compatible value, got %T", ErrArgument, value)
}

func truthy(value any) bool {
	if html, ok := value.(goblade.HTML); ok {
		value = html.String()
	}
	return php.Boolval(value)
}
