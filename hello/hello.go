// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Hello is a hello, world program. Its greeting logic lives in the
// golang.org/x/example/hello/greet package.
package main

import (
	"os"

	"golang.org/x/example/hello/greet"
)

func main() {
	os.Exit(greet.Run(os.Args[1:], os.Stdout, os.Stderr))
}
