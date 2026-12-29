// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package greet implements the hello command's greeting logic.
//
// It is a hello, world program, demonstrating
// how to write a simple command-line program.
//
// Usage:
//
//	hello [options] [name...]
//
// The options are:
//
//	-g greeting
//		Greet with the given greeting, instead of "Hello".
//
//	-es
//		Greet in Spanish: "Hola" instead of "Hello". If -g is also
//		given, -g wins. Cannot be combined with -pt, -fr, -it or -de.
//
//	-pt
//		Greet in Portuguese: "Olá" instead of "Hello". If -g is
//		also given, -g wins. Cannot be combined with -es, -fr, -it
//		or -de.
//
//	-fr
//		Greet in French: "Bonjour" instead of "Hello". If -g is
//		also given, -g wins. Cannot be combined with -es, -pt, -it
//		or -de.
//
//	-it
//		Greet in Italian: "Ciao" instead of "Hello". If -g is
//		also given, -g wins. Cannot be combined with -es, -pt, -fr
//		or -de.
//
//	-de
//		Greet in German: "Hallo" instead of "Hello". If -g is
//		also given, -g wins. Cannot be combined with -es, -pt, -fr
//		or -it.
//
//	-n count
//		Print the greeting `count` times. The default is 1.
//
//	-max count
//		Greet at most `count` names. By default, all names are greeted.
//		The names are taken in the order given, or in alphabetical
//		order when -s is set.
//
//	-x names
//		Do not greet the comma-separated list of names. Names are
//		compared exactly and left out before -max limits them. An empty
//		name in the list is an error.
//
//	-f file
//		Read names from `file`, one per line. A `file` of "-" means
//		standard input.
//
//	-r
//		Greet in reverse.
//
//	-s
//		Greet the names in alphabetical order. The names are sorted
//		before -max limits them, so -max keeps the first names
//		alphabetically.
//
//	-u
//		Greet in upper case.
//
//	-c
//		Print the greeting in green. hello writes the ANSI colour
//		codes itself, so no colour library is used. Not applied to
//		the JSON output.
//
//	-json
//		Print the greetings as JSON instead of lines.
//
// By default, hello greets the world.
// If names are specified, hello greets every name, one line each,
// in the order given. A repeated name is greeted once, keeping the
// first occurrence's position; names that differ only in letter case
// are different names. The -s flag greets them in alphabetical order
// instead, sorting before -max limits them. The options apply to every
// name. The -x flag leaves out a comma-separated list of names, compared
// exactly, before -max limits them. If every name is left out, hello greets
// nothing rather than defaulting to the world. An empty name in the -x list
// is an error.
//
// The -f flag reads names from a file as well, one per line; -f -
// reads them from standard input. Argument names are greeted before
// file names.
package greet

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"sort"
	"strings"

	"golang.org/x/example/hello/reverse"
)

// language describes one language flag. The order of languages is significant:
// each language is checked against the earlier ones from left to right, which
// determines the reported pair when more than two language flags are set.
type language struct {
	flag     string
	name     string
	greeting string
}

var languages = []language{
	{flag: "es", name: "Spanish", greeting: "Hola"},
	{flag: "pt", name: "Portuguese", greeting: "Olá"},
	{flag: "fr", name: "French", greeting: "Bonjour"},
	{flag: "it", name: "Italian", greeting: "Ciao"},
	{flag: "de", name: "German", greeting: "Hallo"},
}

// usage returns the help text for l, including all the other language flags.
func (l language) usage() string {
	others := make([]string, 0, len(languages)-1)
	for _, other := range languages {
		if other.flag != l.flag {
			others = append(others, "-"+other.flag)
		}
	}
	var list string
	switch len(others) {
	case 0:
	case 1:
		list = others[0]
	default:
		list = strings.Join(others[:len(others)-1], ", ") + " or " + others[len(others)-1]
	}
	return fmt.Sprintf(`Greet in %s: %q instead of "Hello"; -g wins if both are given; cannot be used with %s`, l.name, l.greeting, list)
}

// Run runs the hello command with the given arguments, not including the
// program name. It writes greetings to stdout and errors and usage to stderr,
// reads names from standard input when -f is "-", and returns the process exit
// code.
func Run(args []string, stdout, stderr io.Writer) int {
	// Configure logging so errors read like a command-line program's.
	logger := log.New(stderr, "hello: ", 0)

	fs := flag.NewFlagSet("hello", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "usage: hello [options] [name...]\n")
		fs.PrintDefaults()
	}

	greeting := fs.String("g", "Hello", "Greet with `greeting`")
	languageFlags := make([]*bool, len(languages))
	for i, language := range languages {
		languageFlags[i] = fs.Bool(language.flag, false, language.usage())
	}
	countFlag := fs.Int("n", 1, "Print the greeting `count` times")
	maxFlag := fs.Int("max", 0, "Greet at most `count` names")
	excludeFlag := fs.String("x", "", "Do not greet names in comma-separated `names`")
	fileFlag := fs.String("f", "", "Read names from `file`, one per line; - means standard input")
	reverseFlag := fs.Bool("r", false, "Greet in reverse")
	sortFlag := fs.Bool("s", false, "Greet the names in alphabetical order")
	upperFlag := fs.Bool("u", false, "Greet in upper case")
	colourFlag := fs.Bool("c", false, "Print the greeting in green")
	jsonFlag := fs.Bool("json", false, "Print the greetings as JSON")

	// Parse flags. On a parse error the flag set has already written the
	// message and usage to stderr, so just report the exit code.
	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}

	// The language flags cannot be combined. The conflict is decided by the
	// parsed values, not by whether the flags were mentioned, so an explicit
	// -pt=false or -es=false does not count. It is an error whenever two are
	// true, even when -g is also given: -g wins over a single language flag,
	// not over the conflict. Checking each language against the earlier ones
	// preserves the established pair precedence when several are set.
	for i := 1; i < len(languages); i++ {
		for j := 0; j < i; j++ {
			if *languageFlags[i] && *languageFlags[j] {
				logger.Printf("cannot use -%s with -%s", languages[i].flag, languages[j].flag)
				return 2
			}
		}
	}

	// An explicitly empty -x value contains an empty name, just as a leading,
	// trailing or doubled comma does. Without -x, its empty default means that
	// no names are excluded.
	var excludedNames []string
	excludeSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "x" {
			excludeSet = true
		}
	})
	if excludeSet {
		excludedNames = strings.Split(*excludeFlag, ",")
		for _, name := range excludedNames {
			if name == "" {
				logger.Printf("invalid name %q", name)
				return 1
			}
		}
	}

	// Parse and validate the argument names.
	names := fs.Args()
	for _, name := range names {
		if name == "" { // hello '' is an error
			logger.Printf("invalid name %q", name)
			return 1
		}
	}
	// Read names from the file, after the argument names. A missing file
	// is an error, so nothing is greeted.
	fileNames, err := readNames(*fileFlag)
	if err != nil {
		logger.Print(err)
		return 1
	}
	for _, name := range fileNames {
		if name == "" { // a blank line in the file is an error, like hello ''
			logger.Printf("invalid name %q", name)
			return 1
		}
	}
	names = append(names, fileNames...)
	if len(names) == 0 {
		names = []string{"world"}
	}
	// Drop repeated and excluded names before -max, so neither kind uses up a
	// -max slot. The default world name is added first, so excluding every name
	// (including an implicit world) leaves nobody to greet.
	names = uniqueNames(names)
	names = excludeNames(names, excludedNames)
	// Sort before -max, so the names -max keeps are the first in
	// alphabetical order, not the first given.
	if *sortFlag {
		sort.Strings(names)
	}
	// A language flag selects its greeting, but an explicit -g wins over any
	// one of them, whatever order the flags are given in. The language flags
	// cannot be combined, which was checked above.
	greet := *greeting
	for i, language := range languages {
		if *languageFlags[i] {
			greet = language.greeting
		}
	}
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "g" {
			greet = *greeting
		}
	})
	if greet == "" { // hello -g '' is an error
		logger.Printf("invalid greeting %q", greet)
		return 1
	}
	count := *countFlag
	if count < 1 { // hello -n 0 is an error
		logger.Printf("invalid count %d", count)
		fs.Usage()
		return 2
	}
	max := *maxFlag
	maxSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "max" {
			maxSet = true
		}
	})
	if maxSet {
		if max < 0 { // hello -max -1 is an error
			logger.Printf("invalid max %d", max)
			fs.Usage()
			return 2
		}
		if len(names) > max {
			names = names[:max]
		}
	}

	// Run actual logic.
	opts := options{reverse: *reverseFlag, upper: *upperFlag, colour: *colourFlag}
	if *jsonFlag {
		// Emit a single JSON array so the whole output is valid JSON,
		// whatever the number of names (including none).
		greetings := []jsonGreeting{}
		for _, name := range names {
			greetPart, namePart := greetingParts(greet, name, opts)
			for i := 0; i < count; i++ {
				greetings = append(greetings, jsonGreeting{Greeting: greetPart, Name: namePart})
			}
		}
		if err := json.NewEncoder(stdout).Encode(greetings); err != nil {
			logger.Printf("invalid JSON output: %v", err)
			return 1
		}
		return 0
	}
	for _, name := range names {
		line := greetingLine(greet, name, opts)
		for i := 0; i < count; i++ {
			fmt.Fprintln(stdout, line)
		}
	}
	return 0
}

// options are the per-line formatting options that greetingLine applies.
type options struct {
	reverse bool
	upper   bool
	colour  bool
}

// green wraps s in the ANSI escape codes that print it in green and reset the
// colour afterwards. hello writes the codes itself, so it needs no colour
// library and go.mod stays free of dependencies.
func green(s string) string {
	return "\x1b[32m" + s + "\x1b[0m"
}

// jsonGreeting is the JSON form of one greeting: the greeting and the name,
// after the -r and -u options have been applied, in that order.
type jsonGreeting struct {
	Greeting string `json:"greeting"`
	Name     string `json:"name"`
}

// greetingParts returns the greeting and the name as formatted by the options,
// reverse (-r) and upper-case (-u) both parts, in that order.
func greetingParts(greeting, name string, opts options) (string, string) {
	if opts.reverse {
		greeting = reverse.String(greeting)
	}
	if opts.upper {
		greeting = strings.ToUpper(greeting)
	}
	if opts.reverse {
		name = reverse.String(name)
	}
	if opts.upper {
		name = strings.ToUpper(name)
	}
	return greeting, name
}

// greetingLine returns the greeting line for name: the greeting and the name
// formatted as "greeting, name!". The options reverse (-r) and upper-case (-u)
// both parts, in that order. The colour option (-c) wraps the whole line in
// green ANSI escape codes.
func greetingLine(greeting, name string, opts options) string {
	greeting, name = greetingParts(greeting, name, opts)
	line := fmt.Sprintf("%s, %s!", greeting, name)
	if opts.colour {
		line = green(line)
	}
	return line
}

// uniqueNames returns the names with repeats removed, keeping the first
// occurrence's position, so a name given more than once is greeted once.
// Names are compared exactly: names that differ only in letter case are
// different names.
func uniqueNames(names []string) []string {
	seen := make(map[string]bool, len(names))
	unique := make([]string, 0, len(names))
	for _, name := range names {
		if seen[name] {
			continue
		}
		seen[name] = true
		unique = append(unique, name)
	}
	return unique
}

// excludeNames returns the names without those in excluded, keeping the
// remaining names in their original order. Names are compared exactly.
func excludeNames(names, excluded []string) []string {
	omit := make(map[string]bool, len(excluded))
	for _, name := range excluded {
		omit[name] = true
	}
	kept := make([]string, 0, len(names))
	for _, name := range names {
		if !omit[name] {
			kept = append(kept, name)
		}
	}
	return kept
}

// readNames returns the names in the file named by path, one per line.
// A path of "-" means standard input. A trailing carriage return is dropped,
// so a file with Windows line endings reads like one with Unix line endings.
// A UTF-8 byte order mark at the start of the input is ignored; one anywhere
// else is kept as part of the name. The path "" means no file was given and no
// names are read.
func readNames(path string) ([]string, error) {
	if path == "" {
		return nil, nil
	}
	var r io.Reader
	if path == "-" {
		r = os.Stdin
	} else {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		r = f
	}
	var names []string
	sc := bufio.NewScanner(r)
	firstLine := true
	for sc.Scan() {
		name := sc.Text()
		if firstLine {
			name = strings.TrimPrefix(name, "\uFEFF")
			firstLine = false
		}
		names = append(names, strings.TrimSuffix(name, "\r"))
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return names, nil
}
