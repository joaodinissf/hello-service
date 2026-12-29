// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package greet

import "testing"

func TestLanguageConflictPairs(t *testing.T) {
	for _, c := range []struct {
		name          string
		first, second string
		want          string
	}{
		{name: "spanish portuguese", first: "-es", second: "-pt", want: "cannot use -pt with -es"},
		{name: "spanish french", first: "-es", second: "-fr", want: "cannot use -fr with -es"},
		{name: "portuguese french", first: "-pt", second: "-fr", want: "cannot use -fr with -pt"},
		{name: "spanish italian", first: "-es", second: "-it", want: "cannot use -it with -es"},
		{name: "portuguese italian", first: "-pt", second: "-it", want: "cannot use -it with -pt"},
		{name: "french italian", first: "-fr", second: "-it", want: "cannot use -it with -fr"},
		{name: "spanish german", first: "-es", second: "-de", want: "cannot use -de with -es"},
		{name: "portuguese german", first: "-pt", second: "-de", want: "cannot use -de with -pt"},
		{name: "french german", first: "-fr", second: "-de", want: "cannot use -de with -fr"},
		{name: "italian german", first: "-it", second: "-de", want: "cannot use -de with -it"},
	} {
		for _, order := range []struct {
			name string
			args []string
		}{
			{name: "first then second", args: []string{c.first, c.second, "ana"}},
			{name: "second then first", args: []string{c.second, c.first, "ana"}},
			{name: "custom greeting", args: []string{c.first, c.second, "-g", "Hi", "ana"}},
		} {
			t.Run(c.name+"/"+order.name, func(t *testing.T) {
				code, stdout, stderr := run(order.args)
				if code != 2 {
					t.Errorf("Run(%q): exit code %d, want 2", order.args, code)
				}
				if stdout != "" {
					t.Errorf("Run(%q): stdout == %q, want empty", order.args, stdout)
				}
				if want := "hello: " + c.want + "\n"; stderr != want {
					t.Errorf("Run(%q): stderr == %q, want %q", order.args, stderr, want)
				}
			})
		}
	}
}
