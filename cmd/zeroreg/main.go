package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	zeroreg "github.com/zenweb3/zeroreg-go"
	"github.com/zenweb3/zeroreg-go/patterns"
)

const (
	reset  = "\033[0m"
	bold   = "\033[1m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	cyan   = "\033[36m"
	dim    = "\033[2m"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "list":
		cmdList()
	case "test":
		cmdTest()
	case "match":
		cmdMatch()
	case "demo":
		cmdDemo()
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "%sUnknown command: %s%s\n\n", red, os.Args[1], reset)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Printf(`%s⚡ zeroreg cli%s — human-readable regex testing tool

%sUSAGE%s
  zeroreg <command> [arguments]

%sCOMMANDS%s
  %slist%s                           List all pre-built patterns
  %stest%s  <pattern-name> <input>   Test a pre-built pattern against input
  %smatch%s <regex> <input>          Test a raw regex against input
  %sdemo%s                           Run all patterns against example inputs

%sEXAMPLES%s
  zeroreg list
  zeroreg test email "hello@world.com"
  zeroreg test uuid "550e8400-e29b-41d4-a716-446655440000"
  zeroreg match "\d{3}-\d{4}" "555-1234"
  zeroreg demo
`, bold, reset,
		yellow, reset,
		yellow, reset,
		cyan, reset,
		cyan, reset,
		cyan, reset,
		cyan, reset,
		yellow, reset,
	)
}

func cmdList() {
	all := patterns.All()
	fmt.Printf("\n%s⚡ Available Patterns%s\n\n", bold, reset)
	fmt.Printf("  %s%-15s %-35s %s%s\n", dim, "NAME", "DESCRIPTION", "EXAMPLE", reset)
	fmt.Printf("  %s%s%s\n", dim, strings.Repeat("─", 70), reset)
	for _, p := range all {
		fmt.Printf("  %-15s %-35s %s%s%s\n", p.Name, p.Description, dim, p.Example, reset)
	}
	fmt.Printf("\n  %s+ strongpassword (function) — use: zeroreg test strongpassword <input>%s\n\n", dim, reset)
}

func cmdTest() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "%sUsage: zeroreg test <pattern-name> <input>%s\n", red, reset)
		os.Exit(1)
	}

	name := strings.ToLower(os.Args[2])
	input := os.Args[3]

	// Special case: strong password
	if name == "strongpassword" {
		result := patterns.StrongPassword(input)
		printResult("strongpassword", input, result)
		return
	}

	// Find the pattern
	all := patterns.All()
	for _, p := range all {
		if p.Name == name {
			result := p.Pattern.Test(input)
			fmt.Printf("  %sRegex:%s   %s\n", dim, reset, p.Pattern.Source())
			printResult(name, input, result)
			return
		}
	}

	fmt.Fprintf(os.Stderr, "%sUnknown pattern: %q%s\n", red, name, reset)
	fmt.Fprintf(os.Stderr, "Run %szeroreg list%s to see available patterns.\n", cyan, reset)
	os.Exit(1)
}

func cmdMatch() {
	if len(os.Args) < 4 {
		fmt.Fprintf(os.Stderr, "%sUsage: zeroreg match <regex> <input>%s\n", red, reset)
		os.Exit(1)
	}

	regexStr := os.Args[2]
	input := os.Args[3]

	fmt.Printf("\n  %sPattern:%s  %s\n", dim, reset, regexStr)
	fmt.Printf("  %sInput:%s    %s\n", dim, reset, input)

	re, err := regexp.Compile(regexStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "  %sError:%s    %s\n\n", red, reset, err)
		os.Exit(1)
	}

	p := zeroreg.Raw(regexStr)
	matched := re.MatchString(input)
	printResult(regexStr, input, matched)

	// Show captures if any
	matches := re.FindStringSubmatch(input)
	if len(matches) > 1 {
		fmt.Printf("  %sCaptures:%s\n", dim, reset)
		names := re.SubexpNames()
		for i, m := range matches[1:] {
			idx := i + 1
			if idx < len(names) && names[idx] != "" {
				fmt.Printf("    [%s] %s\n", names[idx], m)
			} else {
				fmt.Printf("    [%d] %s\n", idx, m)
			}
		}
		fmt.Println()
	}

	// Suppress unused variable warning
	_ = p
}

func cmdDemo() {
	all := patterns.All()
	fmt.Printf("\n%s⚡ Pattern Demo%s — testing all patterns against their examples\n\n", bold, reset)

	passed := 0
	failed := 0

	for _, p := range all {
		result := p.Pattern.Test(p.Example)
		if result {
			passed++
			fmt.Printf("  %s✔%s  %-15s %s%s%s\n", green, reset, p.Name, dim, p.Example, reset)
		} else {
			failed++
			fmt.Printf("  %s✘%s  %-15s %s%s%s\n", red, reset, p.Name, dim, p.Example, reset)
		}
	}

	// StrongPassword
	spResult := patterns.StrongPassword("MyP@ss1!")
	if spResult {
		passed++
		fmt.Printf("  %s✔%s  %-15s %s%s%s\n", green, reset, "strongpassword", dim, "MyP@ss1!", reset)
	} else {
		failed++
		fmt.Printf("  %s✘%s  %-15s %s%s%s\n", red, reset, "strongpassword", dim, "MyP@ss1!", reset)
	}

	fmt.Printf("\n  %s%d passed%s", green, passed, reset)
	if failed > 0 {
		fmt.Printf(", %s%d failed%s", red, failed, reset)
	}
	fmt.Printf(" %s(%d total)%s\n\n", dim, passed+failed, reset)
}

func printResult(name, input string, matched bool) {
	if matched {
		fmt.Printf("\n  %s✔ MATCH%s   %s(%s)%s\n", green, reset, dim, name, reset)
	} else {
		fmt.Printf("\n  %s✘ NO MATCH%s %s(%s)%s\n", red, reset, dim, name, reset)
	}
	fmt.Printf("  %sInput:%s   %s\n\n", dim, reset, input)
}
