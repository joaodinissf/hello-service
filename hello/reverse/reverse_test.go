// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package reverse

import "testing"

// TestStringCombiningMark checks that a combining mark stays with the rune it
// follows, so reversing a name like "noël" written as "noe" followed by a
// combining diaeresis (U+0308) does not move the diaeresis onto another
// letter.
func TestStringCombiningMark(t *testing.T) {
	for _, c := range []struct {
		in, want string
	}{
		{"noe\u0308l", "le\u0308on"},
		{"e\u0308", "e\u0308"},
		{"a\u0308b", "ba\u0308"},
		{"noe\u0308\u0301l", "le\u0308\u0301on"}, // two marks on one letter
		{"\u0308abc", "cba\u0308"},               // leading mark, no letter before it
	} {
		got := String(c.in)
		if got != c.want {
			t.Errorf("String(%q) == %q, want %q", c.in, got, c.want)
		}
	}
}

func TestString(t *testing.T) {
	for _, c := range []struct {
		in, want string
	}{
		{"Hello, world", "dlrow ,olleH"},
		{"Hello, 世界", "界世 ,olleH"},
		{"Drive", "evirD"},
		{"", ""},
		{"Zoë", "ëoZ"},
		{"A", "A"},
	} {
		got := String(c.in)
		if got != c.want {
			t.Errorf("String(%q) == %q, want %q", c.in, got, c.want)
		}
	}
}
