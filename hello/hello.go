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
//	-r
//		Greet in reverse.
//
//	-u
//		Greet in upper case.
//
// By default, hello greets the world.
// If names are specified, hello greets every name, one line each,
// in the order given. The options apply to every name.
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
	countFlag   = flag.Int("n", 1, "Print the greeting `count` times")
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

	// Run actual logic.
	if *reverseFlag {
		greet = reverse.String(greet)
	}
	if *upperFlag {
		greet = strings.ToUpper(greet)
	}
	for _, name := range names {
		if *reverseFlag {
			name = reverse.String(name)
		}
		if *upperFlag {
			name = strings.ToUpper(name)
		}
		for i := 0; i < count; i++ {
			fmt.Printf("%s, %s!\n", greet, name)
		}
	}
}
