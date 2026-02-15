package zeroreg

import (
	"fmt"
	"regexp"
	"strings"
)

func Digit(count ...int) *Pattern {
	if len(count) > 0 && count[0] > 0 {
		return New(fmt.Sprintf(`\d{%d}`, count[0]))
	}
	return New(`\d`)
}

func NonDigit() *Pattern {
	return New(`\D`)
}

func Word() *Pattern {
	return New(`\w`)
}

func NonWord() *Pattern {
	return New(`\W`)
}

func Whitespace() *Pattern {
	return New(`\s`)
}

func NonWhitespace() *Pattern {
	return New(`\S`)
}

func Letter() *Pattern {
	return New(`[a-zA-Z]`)
}

func Lowercase() *Pattern {
	return New(`[a-z]`)
}

func Uppercase() *Pattern {
	return New(`[A-Z]`)
}

func Alphanumeric() *Pattern {
	return New(`[a-zA-Z0-9]`)
}

func Any() *Pattern {
	return New(`.`)
}

func Literal(s string) *Pattern {
	return New(regexp.QuoteMeta(s))
}

func CharIn(chars string) *Pattern {
	escaped := escapeCharClass(chars)
	return New(fmt.Sprintf("[%s]", escaped))
}

func CharNotIn(chars string) *Pattern {
	escaped := escapeCharClass(chars)
	return New(fmt.Sprintf("[^%s]", escaped))
}

func Range(from, to string) *Pattern {
	return New(fmt.Sprintf("[%s-%s]", from, to))
}

func Optional(p *Pattern) *Pattern {
	return p.Optional()
}

func OptionalStr(s string) *Pattern {
	return New(fmt.Sprintf("(?:%s)?", regexp.QuoteMeta(s)))
}

func OneOrMore(p *Pattern) *Pattern {
	return p.OneOrMore()
}

func ZeroOrMore(p *Pattern) *Pattern {
	return p.ZeroOrMore()
}

func Capture(p *Pattern, name ...string) *Pattern {
	if len(name) > 0 && name[0] != "" {
		return New(fmt.Sprintf("(?P<%s>%s)", name[0], p.source))
	}
	return New(fmt.Sprintf("(%s)", p.source))
}

func Group(p *Pattern) *Pattern {
	return New(fmt.Sprintf("(?:%s)", p.source))
}

func OneOf(patterns ...*Pattern) *Pattern {
	sources := make([]string, len(patterns))
	for i, p := range patterns {
		sources[i] = p.source
	}
	return New(fmt.Sprintf("(?:%s)", strings.Join(sources, "|")))
}

func OneOfStr(strs ...string) *Pattern {
	escaped := make([]string, len(strs))
	for i, s := range strs {
		escaped[i] = regexp.QuoteMeta(s)
	}
	return New(fmt.Sprintf("(?:%s)", strings.Join(escaped, "|")))
}

func StartOfLine() *Pattern {
	return New(`^`)
}

func EndOfLine() *Pattern {
	return New(`$`)
}

func WordBoundary() *Pattern {
	return New(`\b`)
}

func NonWordBoundary() *Pattern {
	return New(`\B`)
}

func Newline() *Pattern {
	return New(`\n`)
}

func Tab() *Pattern {
	return New(`\t`)
}

func CarriageReturn() *Pattern {
	return New(`\r`)
}

func escapeCharClass(chars string) string {
	replacer := strings.NewReplacer(
		`]`, `\]`,
		`\`, `\\`,
		`^`, `\^`,
		`-`, `\-`,
	)
	return replacer.Replace(chars)
}
