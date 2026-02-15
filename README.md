
<p align="center">
  <img src="https://em-content.zobj.net/source/apple/391/crying-face_1f622.png" width="80" />
</p>

<h1 align="center">zeroreg-go</h1>

<p align="center">
  <strong>Regex was a mistake. Just like your ex.</strong>
</p>

<p align="center">
  Write regex without the tears or confusion.<br/>
  A human-readable regex builder for Go.
</p>

---

## The Problem

```go
re := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
```

Your coworker asks what it does. You mass tears. You mass confusion. You mass quit.

## The Solution

```go
import "github.com/zenweb3/zeroreg-go/patterns"

patterns.Email.Test("hello@world.com") // true
```

Or build your own:

```go
import zeroreg "github.com/zenweb3/zeroreg-go"

phone := zeroreg.OptionalStr("+").
    Then(zeroreg.Digit(3)).
    ThenStr("-").
    Then(zeroreg.Digit(3)).
    ThenStr("-").
    Then(zeroreg.Digit(4))

phone.Test("123-456-7890")  // true
phone.ToRegex()             // *regexp.Regexp
phone.Source()              // \+?\d{3}-\d{3}-\d{4}
```

## Installation

```bash
go get github.com/zenweb3/zeroreg-go
```

## Custom Patterns

The whole point — build regex that reads like code, not hieroglyphics.

### Basic Chaining

```go
p := zeroreg.Digit(3).ThenStr("-").Then(zeroreg.Digit(4))
p.Test("555-1234") // true
```

### Quantifiers

```go
zeroreg.Letter().OneOrMore()         // [a-zA-Z]+
zeroreg.Digit().ZeroOrMore()         // \d*
zeroreg.Digit().Times(4)             // \d{4}
zeroreg.Digit().Between(2, 4)        // \d{2,4}
zeroreg.Digit().AtLeast(3)           // \d{3,}
zeroreg.Word().AtMost(10)            // \w{0,10}
```

### Groups & Alternation

```go
zeroreg.Capture(zeroreg.Digit(3), "area")   // (?P<area>\d{3})
zeroreg.Group(zeroreg.Literal("ab"))        // (?:ab)
zeroreg.OneOf(
    zeroreg.Literal("cat"),
    zeroreg.Literal("dog"),
)                                           // (?:cat|dog)
zeroreg.OneOfStr("png", "jpg", "gif")       // (?:png|jpg|gif)
```

### Anchors

```go
zeroreg.StartOfLine().Then(zeroreg.Digit(3)).Then(zeroreg.EndOfLine())  // ^\d{3}$
zeroreg.WordBoundary().Then(zeroreg.Literal("go")).Then(zeroreg.WordBoundary()) // \bgo\b
```

### Raw Regex

When you already have a regex string:

```go
p := zeroreg.New(`\d{3}-\d{4}`)
p.Test("555-1234") // true
```

### Full Example: URL Slug Validator

```go
slug := zeroreg.StartOfLine().
    Then(zeroreg.Lowercase().OneOrMore()).
    Then(
        zeroreg.Group(
            zeroreg.Literal("-").Then(zeroreg.Alphanumeric().OneOrMore()),
        ).ZeroOrMore(),
    ).
    Then(zeroreg.EndOfLine())

slug.Test("my-cool-post")  // true
slug.Test("My-Cool-Post")  // false
slug.Source()               // ^[a-z]+(?:-[a-zA-Z0-9]+)*$
```

## API

### Character Classes

| Function | Regex |
|----------|-------|
| `Digit(n?)` | `\d` or `\d{n}` |
| `NonDigit()` | `\D` |
| `Word()` | `\w` |
| `NonWord()` | `\W` |
| `Whitespace()` | `\s` |
| `NonWhitespace()` | `\S` |
| `Letter()` | `[a-zA-Z]` |
| `Lowercase()` | `[a-z]` |
| `Uppercase()` | `[A-Z]` |
| `Alphanumeric()` | `[a-zA-Z0-9]` |
| `Any()` | `.` |
| `Literal(str)` | escaped |
| `CharIn(chars)` | `[...]` |
| `CharNotIn(chars)` | `[^...]` |
| `Range(from, to)` | `[a-z]` |

### Quantifiers (methods)

| Method | Description |
|--------|-------------|
| `.OneOrMore()` | 1+ times |
| `.ZeroOrMore()` | 0+ times |
| `.Optional()` | 0 or 1 |
| `.Times(n)` | Exactly n |
| `.Between(min, max)` | Range |
| `.AtLeast(n)` | n or more |
| `.AtMost(n)` | n or fewer |

### Groups

| Function | Description |
|----------|-------------|
| `Capture(pattern, name?)` | Capturing group |
| `Group(pattern)` | Non-capturing group |
| `OneOf(...patterns)` | Match any of |
| `OneOfStr(...strings)` | Match any literal |

### Anchors

| Function | Regex |
|----------|-------|
| `StartOfLine()` | `^` |
| `EndOfLine()` | `$` |
| `WordBoundary()` | `\b` |
| `NonWordBoundary()` | `\B` |

### Output

| Method | Description |
|--------|-------------|
| `.ToRegex(flags?)` | Get native `*regexp.Regexp` |
| `.Test(str)` | Test string |
| `.Match(str)` | First match |
| `.MatchAll(str)` | All matches |
| `.Replace(str, repl)` | Replace matches |
| `.Source()` | Raw regex string |

## Pre-built Patterns

```go
import "github.com/zenweb3/zeroreg-go/patterns"
```

`Email` · `URL` · `Phone` · `Date` · `Time` · `IPv4` · `IPv6` · `HexColor` · `Hex` · `UUID` · `Slug` · `Hashtag` · `Mention` · `CreditCard` · `SSN` · `ZipCode` · `Username` · `Semver` · `MACAddress`

Plus `StrongPassword(input)` as a function (Go's RE2 doesn't support lookaheads).

## CLI

```bash
go run ./cmd/zeroreg list
go run ./cmd/zeroreg test email "hello@world.com"
go run ./cmd/zeroreg match "\d{3}-\d{4}" "555-1234"
go run ./cmd/zeroreg demo
```

## License

MIT
