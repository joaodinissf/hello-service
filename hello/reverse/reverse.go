// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package reverse can reverse things, particularly strings.
package reverse

import "unicode"

// String returns its argument string reversed left to right, keeping each
// combining mark with the rune it follows. A rune and the marks after it form
// one unit and move together, so a name like "noël" written as "noe" followed
// by a combining diaeresis reverses to "lëon" rather than putting the
// diaeresis on the "l".
func String(s string) string {
	r := []rune(s)
	reversed := make([]rune, 0, len(r))
	for i := len(r); i > 0; {
		// Find the start of the unit that ends just before i: the base
		// rune, with any combining marks after it.
		j := i - 1
		for j > 0 && unicode.IsMark(r[j]) {
			j--
		}
		reversed = append(reversed, r[j:i]...)
		i = j
	}
	return string(reversed)
}
