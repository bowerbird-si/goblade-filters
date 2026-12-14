package filters

import (
	"fmt"
	"strings"

	"github.com/bowerbird-si/goblade"
)

const (
	pipeHelper = "gobladeFiltersPipe"
	echoHelper = "gobladeFiltersEcho"
	maxStages  = 64
)

func byteAt(s string, i int) byte {
	if i >= 0 && i < len(s) {
		return s[i]
	}
	return 0
}

func space(b byte) bool { return b == ' ' || b >= '\t' && b <= '\r' }
func alpha(b byte) bool { return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }
func digit(b byte) bool { return b >= '0' && b <= '9' }
func word(b byte) bool  { return alpha(b) || b == '_' || digit(b) }

func nameEnd(s string, i int) int {
	if b := byteAt(s, i); !alpha(b) && b != '_' {
		return i
	}
	for i++; i < len(s) && word(s[i]); i++ {
	}
	return i
}

func quoted(b byte) bool { return b == '"' || b == '\'' || b == '`' }

// quoteEnd returns the byte after a Go/Blade literal or -1 on an unclosed one.
func quoteEnd(s string, i int, multiline bool) int {
	q := s[i]
	for j := i + 1; j < len(s); j++ {
		switch {
		case s[j] == q:
			return j + 1
		case s[j] == '\\' && q != '`':
			j++
		case !multiline && q != '`' && (s[j] == '\n' || s[j] == '\r'):
			return -1
		}
	}
	return -1
}

func after(s string, i int, end string) int {
	if n := strings.Index(s[i:], end); n >= 0 {
		return i + n + len(end)
	}
	return -1
}

func commentEnd(s string, i int) int {
	switch {
	case strings.HasPrefix(s[i:], "//"):
		if n := strings.IndexAny(s[i+2:], "\r\n"); n >= 0 {
			return i + 2 + n
		}
		return len(s)
	case strings.HasPrefix(s[i:], "/*"):
		return after(s, i+2, "*/")
	case strings.HasPrefix(s[i:], "{{--"):
		return after(s, i+4, "--}}")
	default:
		return i
	}
}

func trivia(s string, i int) int {
	for i < len(s) {
		if space(s[i]) {
			i++
			continue
		}
		j := commentEnd(s, i)
		if j <= i {
			return i
		}
		i = j
	}
	return i
}

func closing(b byte) byte {
	switch b {
	case '(':
		return ')'
	case '[':
		return ']'
	case '{':
		return '}'
	default:
		return 0
	}
}

// expressionEnd finds a closing delimiter at depth zero in one forward scan.
// A failed scan is never retried from inside the same source range.
func expressionEnd(s string, start int, close string) int {
	var stack []byte
	for i := start; i < len(s); {
		if len(stack) == 0 && strings.HasPrefix(s[i:], close) {
			return i
		}
		b := s[i]
		if quoted(b) {
			i = quoteEnd(s, i, false)
			if i < 0 {
				return -1
			}
			continue
		}
		if end := commentEnd(s, i); end != i {
			if end < 0 {
				return -1
			}
			i = end
			continue
		}
		if c := closing(b); c != 0 {
			stack = append(stack, c)
		} else if b == ')' || b == ']' || b == '}' {
			if len(stack) == 0 || stack[len(stack)-1] != b {
				return -1
			}
			stack = stack[:len(stack)-1]
		}
		i++
	}
	return -1
}

func syntaxAt(at int, message string) error {
	return &goblade.Error{Kind: goblade.ErrSyntax, Message: fmt.Sprintf("%s (byte %d of the echo)", message, at)}
}

// Rewrite lowers the BladeFiltersCompiler pipe syntax in one escaped echo
// expression, for example Rewrite("name | trim"). Expressions without a pipe
// are returned as supplied.
func Rewrite(s string) (string, error) {
	return rewriteQuoted(s, '"')
}

func countLineBreaks(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\r' {
			if i+1 < len(s) && s[i+1] == '\n' {
				i++
			}
			n++
		} else if s[i] == '\n' {
			n++
		}
	}
	return n
}

func rewritePreservingLines(s string) (string, error) {
	lowered, err := rewriteQuoted(s, '"')
	if err != nil || lowered == s {
		return lowered, err
	}
	if diff := countLineBreaks(s) - countLineBreaks(lowered); diff > 0 {
		if len(lowered)+diff > maxFilterBytes {
			return "", goblade.ErrLimit
		}
		lowered += strings.Repeat("\n", diff)
	}
	return lowered, nil
}

func rewriteQuoted(s string, quote byte) (string, error) {
	if len(s) > maxFilterBytes {
		return "", goblade.ErrLimit
	}
	if !strings.Contains(s, "|") {
		return s, nil
	}
	var (
		pipes                                   [maxStages + 1]int
		count, depth, closureDepth              int
		complete, filterName, closure, afterDot bool
	)
	for i := 0; i < len(s); {
		b := s[i]
		if space(b) {
			i++
			continue
		}
		if j := commentEnd(s, i); j != i {
			if j < 0 {
				break
			}
			i = j
			continue
		}
		switch {
		case quoted(b):
			i = quoteEnd(s, i, false)
			if i < 0 {
				i = len(s)
			}
			complete = true
			afterDot = false
		case closing(b) != 0:
			depth++
			complete = false
			afterDot = false
			i++
		case b == ')' || b == ']' || b == '}':
			depth--
			complete = true
			afterDot = false
			i++
		case b == '|' && closure && depth == closureDepth:
			closure = false
			complete = false
			afterDot = false
			i++
		case b == '|' && byteAt(s, i+1) == '|':
			i += 2
			complete = false
			afterDot = false
		case b == '|' && !closure && depth == 0 && (complete || filterName):
			if count == maxStages {
				return "", goblade.ErrLimit
			}
			pipes[count] = i
			count++
			filterName, complete, afterDot = true, false, false
			i++
			continue
		case b == '|' && !complete && !closure:
			closure, closureDepth = true, depth
			afterDot = false
			i++
		case digit(b) || b == '.' && digit(byteAt(s, i+1)):
			complete = true
			afterDot = false
			i++
			for i < len(s) && (word(s[i]) || s[i] == '.' && byteAt(s, i+1) != '.') {
				i++
			}
		case word(b) || b == '$' || b >= 0x80:
			start := i
			i++
			for i < len(s) && (word(s[i]) || s[i] >= 0x80) {
				i++
			}
			if !filterName && s[start:i] == "in" && complete && !afterDot {
				complete = false
			} else {
				complete = true
			}
			afterDot = false
		default:
			afterDot = b == '.'
			complete = b == '?' && byteAt(s, i+1) != '?' && complete
			if b == '?' && byteAt(s, i+1) == '?' {
				i++
			}
			i++
		}
		filterName = false
	}
	if count == 0 {
		if start := trivia(s, 0); closure && closureDepth == 0 && byteAt(s, start) == '|' &&
			nameEnd(s, trivia(s, start+1)) > trivia(s, start+1) {
			return "", syntaxAt(start, "expected a value before the filter pipe")
		}
		return s, nil
	}
	pipes[count] = len(s)
	var out strings.Builder
	out.Grow(len(s) + count*(len(pipeHelper)+8))
	out.WriteString(echoHelper + "(")
	for range count - 1 {
		out.WriteString(pipeHelper + "(")
	}
	out.WriteByte('(')
	out.WriteString(operand(s[:pipes[0]]))
	out.WriteByte(')')
	for i := range count {
		part := s[pipes[i]+1 : pipes[i+1]]
		start := trivia(part, 0)
		end := nameEnd(part, start)
		if start == end {
			return "", syntaxAt(pipes[i]+1+start, "expected a filter name after the pipe")
		}
		out.WriteString(", ")
		out.WriteByte(quote)
		out.WriteString(part[start:end])
		out.WriteByte(quote)
		rest := trivia(part, end)
		if rest < len(part) {
			if part[rest] != ':' {
				return "", syntaxAt(pipes[i]+1+rest, "expected a colon or pipe after the filter name")
			}
			args := part[rest+1:]
			first := trivia(args, 0)
			if first == len(args) {
				return "", syntaxAt(pipes[i]+1+rest, "expected filter arguments after the colon")
			}
			if j := nameEnd(args, first); j > first && byteAt(args, trivia(args, j)) == ':' &&
				byteAt(args, trivia(args, j)+1) != ':' {
				return "", syntaxAt(pipes[i]+2+rest+first, "filter arguments are positional")
			}
			out.WriteString(", ")
			out.WriteString(operand(args))
		}
		out.WriteByte(')')
	}
	return out.String(), nil
}

// Trim outer trivia so a line break before a pipe cannot introduce a Go
// statement separator or put a generated delimiter inside a line comment.
func operand(s string) string {
	start, end := trivia(s, 0), 0
	for i := start; i < len(s); {
		if space(s[i]) {
			i++
			continue
		}
		if j := commentEnd(s, i); j != i {
			if j < 0 {
				return s[start:]
			}
			i = j
			continue
		}
		if quoted(s[i]) {
			i = quoteEnd(s, i, false)
			if i < 0 {
				return s[start:]
			}
		} else {
			i++
		}
		end = i
	}
	return s[start:max(start, end)]
}
