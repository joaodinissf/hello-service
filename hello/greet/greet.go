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
//	-f file
//		Read names from `file`, one per line. A `file` of "-" means
//		standard input.
//
//	-x names
//		Leave out the names in the comma-separated list. Names are
//		compared exactly and left out before -max limits them. An empty
//		name in the list is an error.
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
// name.
//
// The -f flag reads names from a file as well, one per line; -f -
// reads them from standard input. Argument names are greeted before
// file names. The -x flag leaves out names from a comma-separated list,
// before -max limits them. If every name is left out, hello greets nothing
// rather than greeting the world.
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
	spanishFlag := fs.Bool("es", false, `Greet in Spanish: "Hola" instead of "Hello"; -g wins if both are given; cannot be used with -pt, -fr, -it or -de`)
	portugueseFlag := fs.Bool("pt", false, `Greet in Portuguese: "Olá" instead of "Hello"; -g wins if both are given; cannot be used with -es, -fr, -it or -de`)
	frenchFlag := fs.Bool("fr", false, `Greet in French: "Bonjour" instead of "Hello"; -g wins if both are given; cannot be used with -es, -pt, -it or -de`)
	italianFlag := fs.Bool("it", false, `Greet in Italian: "Ciao" instead of "Hello"; -g wins if both are given; cannot be used with -es, -pt, -fr or -de`)
	germanFlag := fs.Bool("de", false, `Greet in German: "Hallo" instead of "Hello"; -g wins if both are given; cannot be used with -es, -pt, -fr or -it`)
	countFlag := fs.Int("n", 1, "Print the greeting `count` times")
	maxFlag := fs.Int("max", 0, "Greet at most `count` names")
	fileFlag := fs.String("f", "", "Read names from `file`, one per line; - means standard input")
	excludeFlag := fs.String("x", "", "Leave out comma-separated `names`")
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

	// The language flags -es, -pt, -fr, -it and -de cannot be combined. The
	// conflict is decided by the parsed values, not by whether the flags
	// were mentioned, so an explicit -pt=false or -es=false does not count.
	// It is an error whenever two are true, even when -g is also given:
	// -g wins over a single language flag, not over the conflict. When
	// -es and -pt are both set, including when several languages are set,
	// the error is the original Spanish/Portuguese one. The pairs that
	// involve -fr are checked next, so those errors are kept too; the
	// pairs that involve -it are checked after them, and the pairs that
	// involve -de are checked last, following the same pattern.
	if *spanishFlag && *portugueseFlag {
		logger.Printf("cannot use -pt with -es")
		return 2
	}
	if *frenchFlag && *spanishFlag {
		logger.Printf("cannot use -fr with -es")
		return 2
	}
	if *frenchFlag && *portugueseFlag {
		logger.Printf("cannot use -fr with -pt")
		return 2
	}
	if *italianFlag && *spanishFlag {
		logger.Printf("cannot use -it with -es")
		return 2
	}
	if *italianFlag && *portugueseFlag {
		logger.Printf("cannot use -it with -pt")
		return 2
	}
	if *italianFlag && *frenchFlag {
		logger.Printf("cannot use -it with -fr")
		return 2
	}
	if *germanFlag && *spanishFlag {
		logger.Printf("cannot use -de with -es")
		return 2
	}
	if *germanFlag && *portugueseFlag {
		logger.Printf("cannot use -de with -pt")
		return 2
	}
	if *germanFlag && *frenchFlag {
		logger.Printf("cannot use -de with -fr")
		return 2
	}
	if *germanFlag && *italianFlag {
		logger.Printf("cannot use -de with -it")
		return 2
	}

	// An explicitly empty -x value, or an empty item in its comma-separated
	// list, is an empty name and therefore an error. Without -x there are no
	// exclusions; the flag's empty default must not be treated as a list.
	var excluded map[string]bool
	excludeSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "x" {
			excludeSet = true
		}
	})
	if excludeSet {
		excluded = make(map[string]bool)
		for _, name := range strings.Split(*excludeFlag, ",") {
			if name == "" {
				logger.Printf("invalid name %q", name)
				return 1
			}
			excluded[name] = true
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
	// Leave out excluded names before -max, so they do not use up a slot.
	// The world default has already been chosen, so excluding every name
	// leaves nothing to greet rather than restoring the default.
	if len(excluded) > 0 {
		kept := make([]string, 0, len(names))
		for _, name := range names {
			if !excluded[name] {
				kept = append(kept, name)
			}
		}
		names = kept
	}
	// Drop repeated names before -max, so a name given more than once is
	// greeted once and does not use up a -max slot.
	names = uniqueNames(names)
	// Sort before -max, so the names -max keeps are the first in
	// alphabetical order, not the first given.
	if *sortFlag {
		sort.Strings(names)
	}
	// -es, -pt, -fr, -it and -de greet in Spanish, Portuguese, French,
	// Italian and German, but an explicit -g wins over any one of them,
	// whatever order the flags are given in. The language flags cannot be
	// combined, which was checked above.
	greet := *greeting
	if *spanishFlag {
		greet = "Hola"
	}
	if *portugueseFlag {
		greet = "Olá"
	}
	if *frenchFlag {
		greet = "Bonjour"
	}
	if *italianFlag {
		greet = "Ciao"
	}
	if *germanFlag {
		greet = "Hallo"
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

// readNames returns the names in the file named by path, one per line.
// A path of "-" means standard input. A trailing carriage return is dropped,
// so a file with Windows line endings reads like one with Unix line endings.
// The path "" means no file was given and no names are read.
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
	for sc.Scan() {
		names = append(names, strings.TrimSuffix(sc.Text(), "\r"))
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return names, nil
}
