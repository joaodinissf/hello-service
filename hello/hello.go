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
//	-r
//		Greet in reverse.
//
//	-u
//		Greet in upper case.
//
// By default, hello greets the world.
// If any names are specified, hello greets each name in turn.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"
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
	reverseFlag = flag.Bool("r", false, "Greet in reverse")
	upperFlag   = flag.Bool("u", false, "Greet in upper case")
)

func main() {
	// Configure logging for a command-line program.
	log.SetFlags(0)
	log.SetPrefix("hello: ")

	// Parse flags.
	flag.Usage = usage
	flag.Parse()

	// Parse and validate arguments.
	names := []string{"world"}
	args := flag.Args()
	if len(args) >= 1 {
		names = args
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

	// Run actual logic.
	for _, name := range names {
		greet := *greeting
		if *reverseFlag {
			greet = reverse.String(greet)
			name = reverse.String(name)
		}
		if *upperFlag {
			greet = strings.ToUpper(greet)
			name = strings.ToUpper(name)
		}
		fmt.Printf("%s, %s!\n", greet, name)
	}
}
