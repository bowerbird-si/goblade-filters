package filters

import (
	"strings"

	"github.com/bowerbird-si/goblade"
)

type sourceCompiler struct {
	text   string
	out    strings.Builder
	copied int
	err    error
}

func compileTemplate(text string, namespaces map[string]string, all bool) (string, error) {
	if len(text) > maxFilterBytes {
		return "", goblade.ErrLimit
	}
	if !strings.Contains(text, "|") {
		return text, nil
	}
	s := sourceCompiler{text: text}
	for i := 0; i < len(text) && s.err == nil; {
		if next, ok := s.echoAt(i, all, !all, '"'); ok {
			i = next
			continue
		}
		switch text[i] {
		case '@':
			i = skipDirective(text, i, all)
		case '<':
			switch {
			case strings.HasPrefix(text[i:], "<?="),
				len(text)-i >= 5 && fold(text[i:i+5]) == "<?php" && (i+5 == len(text) || space(text[i+5])):
				i = skipPHPTag(text, i+3)
			default:
				if name := componentNameEnd(text, i, namespaces); name > i {
					i = s.componentAttrs(name)
				} else {
					i++
				}
			}
		default:
			i++
		}
	}
	if s.err != nil {
		return "", s.err
	}
	if s.copied == 0 {
		return text, nil
	}
	if s.out.Len()+len(text)-s.copied > maxFilterBytes {
		return "", goblade.ErrLimit
	}
	s.out.WriteString(text[s.copied:])
	return s.out.String(), nil
}

// echoAt consumes an echo and records an edit only for an ordinary regular
// echo. Escaped, raw and triple echoes keep their original expressions. When
// commentOnly is true, an ordinary echo is rewritten only if it contains a
// Blade comment whose line breaks goblade's echo transform would otherwise lose.
func (s *sourceCompiler) echoAt(i int, rewrite, commentOnly bool, quote byte) (int, bool) {
	t := s.text
	if strings.HasPrefix(t[i:], "{{--") {
		end := after(t, i+4, "--}}")
		if end < 0 {
			end = len(t)
		}
		return end, true
	}
	at := i
	if byteAt(t, at) == '@' {
		at++
		rewrite, commentOnly = false, false
	}
	var open, close string
	switch {
	case strings.HasPrefix(t[at:], "{{{"):
		open, close, rewrite, commentOnly = "{{{", "}}}", false, false
	case strings.HasPrefix(t[at:], "{{"):
		open, close = "{{", "}}"
	case strings.HasPrefix(t[at:], "{!!"):
		open, close, rewrite, commentOnly = "{!!", "!!}", false, false
	default:
		return i, false
	}
	start := at + len(open)
	if at != i {
		if end := after(t, start, close); end >= 0 {
			return end, true
		}
		return len(t), true
	}
	end := expressionEnd(t, start, close)
	if end < 0 {
		return len(t), true
	}
	old := t[start:end]
	if rewrite || (commentOnly && strings.Contains(old, "{{--")) {
		src, ok := old, true
		if commentOnly {
			src, ok = stripBladeComments(old)
		}
		if ok {
			lowered, err := rewriteQuoted(src, quote)
			if err != nil {
				s.err = err
			} else if lowered != src {
				if diff := countLineBreaks(old) - countLineBreaks(lowered); diff > 0 {
					lowered += strings.Repeat("\n", diff)
				}
				if s.out.Len()+start-s.copied+len(lowered) > maxFilterBytes {
					s.err = goblade.ErrLimit
				} else {
					s.out.WriteString(t[s.copied:start])
					s.out.WriteString(lowered)
					s.copied = end
				}
			}
		}
	}
	return end + len(close), true
}

func stripBladeComments(s string) (string, bool) {
	if !strings.Contains(s, "{{--") {
		return s, true
	}
	var out strings.Builder
	out.Grow(len(s))
	for i := 0; i < len(s); {
		n := strings.Index(s[i:], "{{--")
		if n < 0 {
			out.WriteString(s[i:])
			break
		}
		out.WriteString(s[i : i+n])
		end := after(s, i+n+4, "--}}")
		if end < 0 {
			return "", false
		}
		i = end
	}
	return out.String(), true
}

func componentNameEnd(t string, start int, namespaces map[string]string) int {
	i := start + 1
	if byteAt(t, i) == '/' {
		i++
	}
	n := i
	for b := byteAt(t, i); word(b) || b == '-' || b == '.'; b = byteAt(t, i) {
		i++
	}
	switch {
	case strings.HasPrefix(t[n:], "x-"):
		i = n + 2
	case byteAt(t, i) == ':':
		if _, ok := namespaces[t[n:i]]; t[n:i] != "x" && !ok {
			return start
		}
		i++
	default:
		return start
	}
	name := i
	for b := byteAt(t, i); word(b) || b == '-' || b == '.' || b == ':'; b = byteAt(t, i) {
		i++
	}
	b := byteAt(t, i)
	if i == name || b != '>' && b != '/' && !space(b) {
		return start
	}
	return i
}

func (s *sourceCompiler) componentAttrs(i int) int {
	t := s.text
	for i < len(t) && s.err == nil {
		if next, ok := s.echoAt(i, false, false, '"'); ok {
			i = next
			continue
		}
		if t[i] == '>' {
			return i + 1
		}
		if space(t[i]) {
			i++
			continue
		}
		start := i
		for i < len(t) && !space(t[i]) && !strings.ContainsRune("=><('\"", rune(t[i])) {
			i++
		}
		if i == start {
			i++
			continue
		}
		name := t[start:i]
		for space(byteAt(t, i)) {
			i++
		}
		if byteAt(t, i) == '(' && (fold(name) == "@class" || fold(name) == "@style") {
			if end := expressionEnd(t, i+1, ")"); end >= 0 {
				i = end + 1
				continue
			}
			return len(t)
		}
		if byteAt(t, i) != '=' {
			continue
		}
		i++
		for i < len(t) {
			if space(t[i]) {
				i++
				continue
			}
			if strings.HasPrefix(t[i:], "{{--") {
				end := after(t, i+4, "--}}")
				if end < 0 {
					return len(t)
				}
				i = end
				continue
			}
			break
		}
		rewrite := !strings.HasPrefix(name, ":") || strings.HasPrefix(name, "::")
		q := byteAt(t, i)
		if q != '\'' && q != '"' {
			q = 0
		} else {
			i++
		}
		quote := byte('"')
		if q == '"' {
			quote = '\''
		}
		for i < len(t) && s.err == nil {
			if next, ok := s.echoAt(i, rewrite, false, quote); ok {
				i = next
				continue
			}
			if q != 0 && t[i] == q {
				i++
				break
			}
			if q == 0 && (space(t[i]) || t[i] == '>' || strings.HasPrefix(t[i:], "/>")) {
				break
			}
			if q != 0 && t[i] == '\\' && i+1 < len(t) && (t[i+1] == q || t[i+1] == '\\') {
				i += 2
				continue
			}
			i++
		}
	}
	return i
}

func skipDirective(s string, i int, full bool) int {
	start := i + 1
	if byteAt(s, start) == '@' {
		return start + 1
	}
	end := nameEnd(s, start)
	if end == start {
		return start
	}
	name := fold(s[start:end])
	arg := end
	for b := byteAt(s, arg); b == ' ' || b == '\t'; b = byteAt(s, arg) {
		arg++
	}
	boundary := !word(byteAt(s, i-1)) && byteAt(s, i-1) != '@'
	switch name {
	case "verbatim", "php", "code":
		if byteAt(s, end) != ':' && byteAt(s, i-1) != '@' &&
			(name == "verbatim" || byteAt(s, arg) != '(') && (name != "code" || boundary) {
			return skipRawBlock(s, end, name)
		}
	}
	if boundary && byteAt(s, arg) == '(' {
		// The engine uses its own directive table. Recognize built-in
		// directive arguments here so embedded quoted echoes remain data.
		if _, ok := directiveArgs[name]; ok || !full {
			if j := expressionEnd(s, arg+1, ")"); j >= 0 {
				return j + 1
			}
			return len(s)
		}
	}
	return end
}

var directiveArgs = func() map[string]struct{} {
	out := make(map[string]struct{})
	for _, name := range strings.Fields(`
		if elseif unless isset empty foreach forelse for while switch case
		break continue use let set code php include includeif includewhen
		includeunless includefirst each extends section yield push pushonce
		prepend prependonce stack hassection sectionmissing auth guest can cannot
		canany error class style checked selected disabled readonly required
        bool csrf unset extendsfirst includeisolated parent vitereactrefresh fonts dump dd
        hasstack pushif context componentfirst once elseauth elseguest elsecan elsecannot elsecanany
		props aware component slot region env production session inject json js
		trans lang choice vite method fragment
	`) {
		out[name] = struct{}{}
	}
	return out
}()

func skipRawBlock(s string, i int, name string) int {
	close := "@end" + name
	code := name == "code"
	for i < len(s) {
		if s[i] == '@' && len(s)-i >= len(close) && fold(s[i:i+len(close)]) == close &&
			(!code || (!word(byteAt(s, i-1)) && byteAt(s, i-1) != '@' && !word(byteAt(s, i+len(close))))) {
			return i + len(close)
		}
		if code {
			if quoted(s[i]) {
				if j := quoteEnd(s, i, false); j >= 0 {
					i = j
					continue
				}
				if s[i] == '`' {
					return len(s)
				}
			}
			if j := commentEnd(s, i); j != i {
				if j < 0 {
					return len(s)
				}
				i = j
				continue
			}
		}
		i++
	}
	return i
}

func skipPHPTag(s string, i int) int {
	for i < len(s) {
		if strings.HasPrefix(s[i:], "?>") {
			return i + 2
		}
		if quoted(s[i]) {
			i = quoteEnd(s, i, true)
			if i < 0 {
				return len(s)
			}
			continue
		}
		if strings.HasPrefix(s[i:], "/*") {
			i = after(s, i+2, "*/")
			if i < 0 {
				return len(s)
			}
			continue
		}
		i++
	}
	return i
}
