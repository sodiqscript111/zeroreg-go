package zeroreg

import (
	"fmt"
	"regexp"
	"strings"
)

type Pattern struct {
	source string
}

func New(source string) *Pattern {
	return &Pattern{source: source}
}

func Raw(source string) *Pattern {
	return New(source)
}

func Escape(s string) string {
	return regexp.QuoteMeta(s)
}

func (p *Pattern) Source() string {
	return p.source
}

func (p *Pattern) Then(next *Pattern) *Pattern {
	return New(p.source + next.source)
}

func (p *Pattern) ThenStr(s string) *Pattern {
	return New(p.source + Escape(s))
}

func (p *Pattern) OneOrMore() *Pattern {
	return New(p.wrap() + "+")
}

func (p *Pattern) ZeroOrMore() *Pattern {
	return New(p.wrap() + "*")
}

func (p *Pattern) Optional() *Pattern {
	return New(p.wrap() + "?")
}

func (p *Pattern) Times(n int) *Pattern {
	return New(fmt.Sprintf("%s{%d}", p.wrap(), n))
}

func (p *Pattern) Between(min, max int) *Pattern {
	return New(fmt.Sprintf("%s{%d,%d}", p.wrap(), min, max))
}

func (p *Pattern) AtLeast(n int) *Pattern {
	return New(fmt.Sprintf("%s{%d,}", p.wrap(), n))
}

func (p *Pattern) AtMost(n int) *Pattern {
	return New(fmt.Sprintf("%s{0,%d}", p.wrap(), n))
}

func (p *Pattern) Or(other *Pattern) *Pattern {
	return New(fmt.Sprintf("(?:%s|%s)", p.source, other.source))
}

func (p *Pattern) OrStr(s string) *Pattern {
	return New(fmt.Sprintf("(?:%s|%s)", p.source, Escape(s)))
}

func (p *Pattern) ToRegex() *regexp.Regexp {
	return regexp.MustCompile(p.source)
}

func (p *Pattern) Test(input string) bool {
	return p.ToRegex().MatchString(input)
}

func (p *Pattern) Match(input string) []string {
	return p.ToRegex().FindStringSubmatch(input)
}

func (p *Pattern) MatchAll(input string) [][]string {
	return p.ToRegex().FindAllStringSubmatch(input, -1)
}

func (p *Pattern) Replace(input, replacement string) string {
	return p.ToRegex().ReplaceAllString(input, replacement)
}

func (p *Pattern) String() string {
	return p.source
}

func (p *Pattern) wrap() string {
	if len(p.source) == 1 || p.isWrapped() {
		return p.source
	}
	return fmt.Sprintf("(?:%s)", p.source)
}

func (p *Pattern) isWrapped() bool {
	s := p.source
	return (strings.HasPrefix(s, "(?:") && strings.HasSuffix(s, ")")) ||
		(strings.HasPrefix(s, "(") && strings.HasSuffix(s, ")")) ||
		(strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]")) ||
		strings.HasPrefix(s, `\`)
}
