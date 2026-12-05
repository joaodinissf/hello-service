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
//	-json
//		Print the greetings as JSON: a single JSON array with one object
//		per greeting line, each carrying the greeting and the name.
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
// By default, hello greets the world.
// If names are specified, hello greets every name, one line each,
// in the order given. The -s flag greets them in alphabetical order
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
	jsonFlag    = flag.Bool("json", false, "Print the greetings as JSON")
	countFlag   = flag.Int("n", 1, "Print the greeting `count` times")
	maxFlag     = flag.Int("max", 0, "Greet at most `count` names")
	reverseFlag = flag.Bool("r", false, "Greet in reverse")
	sortFlag    = flag.Bool("s", false, "Greet the names in alphabetical order")
	upperFlag   = flag.Bool("u", false, "Greet in upper case")
)

// options are the per-line formatting options that greetingLine applies.
type options struct {
	reverse bool
	upper   bool
}

// greetingName applies the per-line formatting options to the greeting and the
// name: the options reverse (-r) and upper-case (-u) both parts, in that order.
func greetingName(greeting, name string, opts options) (string, string) {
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
// formatted as "greeting, name!".
func greetingLine(greeting, name string, opts options) string {
	greeting, name = greetingName(greeting, name, opts)
	return fmt.Sprintf("%s, %s!", greeting, name)
}

// jsonGreeting is one greeting line in JSON output mode: the greeting and the
// name it greets.
type jsonGreeting struct {
	Greeting string `json:"greeting"`
	Name     string `json:"name"`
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
		greetings := make([]jsonGreeting, 0, len(names)*count)
		for _, name := range names {
			g, n := greetingName(greet, name, opts)
			for i := 0; i < count; i++ {
				greetings = append(greetings, jsonGreeting{Greeting: g, Name: n})
			}
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false)
		if err := enc.Encode(greetings); err != nil {
			log.Fatalf("json: %v", err)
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
