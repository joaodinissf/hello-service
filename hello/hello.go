// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Hello is a hello, world program, demonstrating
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
//	-n count
//		Print the greeting `count` times. The default is 1.
//
//	-max count
//		Greet at most `count` names. By default, all names are greeted.
//
//	-r
//		Greet in reverse.
//
//	-s
//		Greet the names in alphabetical order.
//
//	-u
//		Greet in upper case.
//
//	-json
//		Print the greetings as JSON instead of lines.
//
// By default, hello greets the world.
// If names are specified, hello greets every name, one line each,
// in the order given. A repeated name is greeted once, keeping the
// first occurrence's position; names that differ only in letter case
// are different names. The -s flag greets them in alphabetical order
// instead. The options apply to every name.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"golang.org/x/example/hello/reverse"
)

func usage() {
	fmt.Fprintf(os.Stderr, "usage: hello [options] [name...]\n")
	flag.PrintDefaults()
	os.Exit(2)
}

var (
	greeting    = flag.String("g", "Hello", "Greet with `greeting`")
	countFlag   = flag.Int("n", 1, "Print the greeting `count` times")
	maxFlag     = flag.Int("max", 0, "Greet at most `count` names")
	reverseFlag = flag.Bool("r", false, "Greet in reverse")
	sortFlag    = flag.Bool("s", false, "Greet the names in alphabetical order")
	upperFlag   = flag.Bool("u", false, "Greet in upper case")
	jsonFlag    = flag.Bool("json", false, "Print the greetings as JSON")
)

// options are the per-line formatting options that greetingLine applies.
type options struct {
	reverse bool
	upper   bool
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
// both parts, in that order.
func greetingLine(greeting, name string, opts options) string {
	greeting, name = greetingParts(greeting, name, opts)
	return fmt.Sprintf("%s, %s!", greeting, name)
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

func main() {
	// Configure logging for a command-line program.
	log.SetFlags(0)
	log.SetPrefix("hello: ")

	// Parse flags.
	flag.Usage = usage
	flag.Parse()

	// Parse and validate arguments.
	names := flag.Args()
	if len(names) == 0 {
		names = []string{"world"}
	}
	for _, name := range names {
		if name == "" { // hello '' is an error
			log.Fatalf("invalid name %q", name)
		}
	}
	// Drop repeated names before -max, so a name given more than once is
	// greeted once and does not use up a -max slot.
	names = uniqueNames(names)
	greet := *greeting
	if greet == "" { // hello -g '' is an error
		log.Fatalf("invalid greeting %q", greet)
	}
	count := *countFlag
	if count < 1 { // hello -n 0 is an error
		log.Printf("invalid count %d", count)
		usage()
	}
	max := *maxFlag
	maxSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "max" {
			maxSet = true
		}
	})
	if maxSet {
		if max < 0 { // hello -max -1 is an error
			log.Printf("invalid max %d", max)
			usage()
		}
		if len(names) > max {
			names = names[:max]
		}
	}

	// Run actual logic.
	if *sortFlag {
		sort.Strings(names)
	}
	opts := options{reverse: *reverseFlag, upper: *upperFlag}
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
		if err := json.NewEncoder(os.Stdout).Encode(greetings); err != nil {
			log.Fatalf("invalid JSON output: %v", err)
		}
		return
	}
	for _, name := range names {
		line := greetingLine(greet, name, opts)
		for i := 0; i < count; i++ {
			fmt.Println(line)
		}
	}
}
