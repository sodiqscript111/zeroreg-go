package zeroreg

import (
	"testing"
)

// ============================================================
// Pattern core tests
// ============================================================

func TestNew(t *testing.T) {
	p := New(`\d+`)
	if p.Source() != `\d+` {
		t.Errorf("expected \\d+, got %s", p.Source())
	}
}

func TestThen(t *testing.T) {
	p := Digit().Then(Literal("-")).Then(Digit())
	if p.Source() != `\d-\d` {
		t.Errorf("expected \\d-\\d, got %s", p.Source())
	}
}

func TestThenStr(t *testing.T) {
	p := Digit().ThenStr("-").Then(Digit())
	if p.Source() != `\d-\d` {
		t.Errorf("expected \\d-\\d, got %s", p.Source())
	}
}

func TestOneOrMore(t *testing.T) {
	p := Digit().OneOrMore()
	if !p.Test("123") {
		t.Error("expected match for 123")
	}
	if p.Test("") {
		t.Error("expected no match for empty string")
	}
}

func TestZeroOrMore(t *testing.T) {
	p := StartOfLine().Then(Digit().ZeroOrMore()).Then(EndOfLine())
	if !p.Test("") {
		t.Error("expected match for empty string")
	}
	if !p.Test("42") {
		t.Error("expected match for 42")
	}
}

func TestOptional(t *testing.T) {
	p := StartOfLine().Then(Literal("+").Optional()).Then(Digit(3)).Then(EndOfLine())
	if !p.Test("123") {
		t.Error("expected match for 123")
	}
	if !p.Test("+123") {
		t.Error("expected match for +123")
	}
	if p.Test("++123") {
		t.Error("expected no match for ++123")
	}
}

func TestTimes(t *testing.T) {
	p := StartOfLine().Then(Digit().Times(3)).Then(EndOfLine())
	if !p.Test("123") {
		t.Error("expected match for 123")
	}
	if p.Test("12") {
		t.Error("expected no match for 12")
	}
	if p.Test("1234") {
		t.Error("expected no match for 1234")
	}
}

func TestBetween(t *testing.T) {
	p := StartOfLine().Then(Digit().Between(2, 4)).Then(EndOfLine())
	if p.Test("1") {
		t.Error("expected no match for 1")
	}
	if !p.Test("12") {
		t.Error("expected match for 12")
	}
	if !p.Test("1234") {
		t.Error("expected match for 1234")
	}
	if p.Test("12345") {
		t.Error("expected no match for 12345")
	}
}

func TestAtLeast(t *testing.T) {
	p := StartOfLine().Then(Digit().AtLeast(2)).Then(EndOfLine())
	if p.Test("1") {
		t.Error("expected no match for 1")
	}
	if !p.Test("12") {
		t.Error("expected match for 12")
	}
	if !p.Test("12345") {
		t.Error("expected match for 12345")
	}
}

func TestAtMost(t *testing.T) {
	p := StartOfLine().Then(Digit().AtMost(3)).Then(EndOfLine())
	if !p.Test("") {
		t.Error("expected match for empty string")
	}
	if !p.Test("123") {
		t.Error("expected match for 123")
	}
	if p.Test("1234") {
		t.Error("expected no match for 1234")
	}
}

func TestOr(t *testing.T) {
	p := Literal("cat").Or(Literal("dog"))
	if !p.Test("cat") {
		t.Error("expected match for cat")
	}
	if !p.Test("dog") {
		t.Error("expected match for dog")
	}
	if p.Test("bird") {
		t.Error("expected no match for bird")
	}
}

func TestToRegex(t *testing.T) {
	p := Digit(3)
	re := p.ToRegex()
	if re == nil {
		t.Fatal("expected non-nil regexp")
	}
	if !re.MatchString("123") {
		t.Error("expected compiled regex to match 123")
	}
}

func TestMatch(t *testing.T) {
	p := Capture(Digit(3), "area")
	m := p.Match("call 555-1234")
	if m == nil {
		t.Fatal("expected a match")
	}
	if m[1] != "555" {
		t.Errorf("expected 555, got %s", m[1])
	}
}

func TestMatchAll(t *testing.T) {
	p := Digit(3)
	matches := p.MatchAll("123-456-789")
	if len(matches) != 3 {
		t.Errorf("expected 3 matches, got %d", len(matches))
	}
}

func TestReplace(t *testing.T) {
	p := Digit()
	result := p.Replace("a1b2c3", "X")
	if result != "aXbXcX" {
		t.Errorf("expected aXbXcX, got %s", result)
	}
}

func TestString(t *testing.T) {
	p := Digit().OneOrMore()
	if p.String() != `\d+` {
		t.Errorf("expected \\d+, got %s", p.String())
	}
}
