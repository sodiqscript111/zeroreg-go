package zeroreg

import (
	"testing"
)

func TestDigit(t *testing.T) {
	p := Digit()
	if p.Source() != `\d` {
		t.Errorf("expected \\d, got %s", p.Source())
	}
}

func TestDigitCount(t *testing.T) {
	p := Digit(3)
	if p.Source() != `\d{3}` {
		t.Errorf("expected \\d{3}, got %s", p.Source())
	}
}

func TestWord(t *testing.T) {
	if !Word().Test("a") {
		t.Error("expected match for 'a'")
	}
	if Word().Test(" ") {
		t.Error("expected no match for space")
	}
}

func TestNonWord(t *testing.T) {
	if !NonWord().Test(" ") {
		t.Error("expected match for space")
	}
}

func TestWhitespace(t *testing.T) {
	if !Whitespace().Test(" ") {
		t.Error("expected match for space")
	}
	if !Whitespace().Test("\t") {
		t.Error("expected match for tab")
	}
}

func TestLetter(t *testing.T) {
	if !Letter().Test("a") {
		t.Error("expected match for 'a'")
	}
	if !Letter().Test("Z") {
		t.Error("expected match for 'Z'")
	}
	if Letter().Test("1") {
		t.Error("expected no match for '1'")
	}
}

func TestLowercase(t *testing.T) {
	if !Lowercase().Test("a") {
		t.Error("expected match for a")
	}
	if Lowercase().Test("A") {
		t.Error("expected no match for A")
	}
}

func TestUppercase(t *testing.T) {
	if !Uppercase().Test("A") {
		t.Error("expected match for A")
	}
	if Uppercase().Test("a") {
		t.Error("expected no match for a")
	}
}

func TestAlphanumeric(t *testing.T) {
	if !Alphanumeric().Test("a") {
		t.Error("expected match for a")
	}
	if !Alphanumeric().Test("5") {
		t.Error("expected match for 5")
	}
	if Alphanumeric().Test("@") {
		t.Error("expected no match for @")
	}
}

func TestAny(t *testing.T) {
	if !Any().Test("x") {
		t.Error("expected match for x")
	}
}

func TestLiteral(t *testing.T) {
	p := Literal("hello.world")
	if !p.Test("hello.world") {
		t.Error("expected match for hello.world")
	}
	// The dot should be escaped
	if p.Test("helloXworld") {
		t.Error("expected no match for helloXworld (dot should be escaped)")
	}
}

func TestCharIn(t *testing.T) {
	p := CharIn("abc")
	if !p.Test("a") {
		t.Error("expected match for a")
	}
	if !p.Test("c") {
		t.Error("expected match for c")
	}
	if p.Test("d") {
		t.Error("expected no match for d")
	}
}

func TestCharNotIn(t *testing.T) {
	p := CharNotIn("abc")
	if p.Test("a") {
		t.Error("expected no match for a")
	}
	if !p.Test("d") {
		t.Error("expected match for d")
	}
}

func TestRange(t *testing.T) {
	p := Range("a", "f")
	if !p.Test("c") {
		t.Error("expected match for c")
	}
	if p.Test("z") {
		t.Error("expected no match for z")
	}
}

func TestOptionalBuilder(t *testing.T) {
	p := StartOfLine().Then(OptionalStr("+")).Then(Digit(3)).Then(EndOfLine())
	if !p.Test("123") {
		t.Error("expected match for 123")
	}
	if !p.Test("+123") {
		t.Error("expected match for +123")
	}
}

func TestOneOrMoreBuilder(t *testing.T) {
	p := StartOfLine().Then(OneOrMore(Digit())).Then(EndOfLine())
	if !p.Test("123") {
		t.Error("expected match for 123")
	}
	if p.Test("") {
		t.Error("expected no match for empty string")
	}
}

func TestZeroOrMoreBuilder(t *testing.T) {
	p := StartOfLine().Then(ZeroOrMore(Digit())).Then(EndOfLine())
	if !p.Test("") {
		t.Error("expected match for empty string")
	}
	if !p.Test("123") {
		t.Error("expected match for 123")
	}
}

func TestCapture(t *testing.T) {
	p := Capture(Digit(3))
	m := p.Match("abc123def")
	if m == nil || m[1] != "123" {
		t.Errorf("expected captured 123, got %v", m)
	}
}

func TestCaptureNamed(t *testing.T) {
	p := Capture(Digit(3), "num")
	re := p.ToRegex()
	match := re.FindStringSubmatch("abc123def")
	if match == nil {
		t.Fatal("expected a match")
	}
	// named group in Go is accessed via SubexpIndex
	idx := re.SubexpIndex("num")
	if idx < 0 || match[idx] != "123" {
		t.Errorf("expected named capture 'num' = 123, got %v", match)
	}
}

func TestGroup(t *testing.T) {
	p := Group(Literal("ab")).OneOrMore()
	if !p.Test("abab") {
		t.Error("expected match for abab")
	}
}

func TestOneOf(t *testing.T) {
	p := OneOf(Literal("cat"), Literal("dog"), Literal("bird"))
	if !p.Test("cat") {
		t.Error("expected match for cat")
	}
	if !p.Test("bird") {
		t.Error("expected match for bird")
	}
	if p.Test("fish") {
		t.Error("expected no match for fish")
	}
}

func TestOneOfStr(t *testing.T) {
	p := OneOfStr("cat", "dog")
	if !p.Test("cat") {
		t.Error("expected match for cat")
	}
	if !p.Test("dog") {
		t.Error("expected match for dog")
	}
}

func TestStartOfLine(t *testing.T) {
	p := StartOfLine().Then(Literal("hello"))
	if !p.Test("hello world") {
		t.Error("expected match for 'hello world'")
	}
	if p.Test("say hello") {
		t.Error("expected no match for 'say hello'")
	}
}

func TestEndOfLine(t *testing.T) {
	p := Literal("world").Then(EndOfLine())
	if !p.Test("hello world") {
		t.Error("expected match for 'hello world'")
	}
	if p.Test("world hello") {
		t.Error("expected no match for 'world hello'")
	}
}

func TestWordBoundary(t *testing.T) {
	p := WordBoundary().Then(Literal("cat")).Then(WordBoundary())
	if !p.Test("the cat sat") {
		t.Error("expected match for 'the cat sat'")
	}
	if p.Test("concatenate") {
		t.Error("expected no match for 'concatenate'")
	}
}

func TestNewline(t *testing.T) {
	if Newline().Source() != `\n` {
		t.Errorf("expected \\n, got %s", Newline().Source())
	}
}

func TestTab(t *testing.T) {
	if Tab().Source() != `\t` {
		t.Errorf("expected \\t, got %s", Tab().Source())
	}
}

func TestPhonePattern(t *testing.T) {
	phone := OptionalStr("+").
		Then(Digit(3)).
		ThenStr("-").
		Then(Digit(3)).
		ThenStr("-").
		Then(Digit(4))

	if !phone.Test("+123-456-7890") {
		t.Error("expected match for +123-456-7890")
	}
	if !phone.Test("123-456-7890") {
		t.Error("expected match for 123-456-7890")
	}
}
