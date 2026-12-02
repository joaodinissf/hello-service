// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestGreeting(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"reverse", []string{"-r", "Drive"}, "olleH, evirD!"},
		{"upper", []string{"-u", "Drive"}, "HELLO, DRIVE!"},
		{"upper reverse", []string{"-u", "-r", "Drive"}, "OLLEH, EVIRD!"},
		{"multi-byte", []string{"Zoë"}, "Hello, Zoë!"},
		{"multi-byte reverse", []string{"-r", "Zoë"}, "olleH, ëoZ!"},
		{"multi-byte upper reverse", []string{"-u", "-r", "Zoë"}, "OLLEH, ËOZ!"},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := exec.Command("go", append([]string{"run", "."}, c.args...)...).CombinedOutput()
			if err != nil {
				t.Fatalf("go run . %s: %v\n%s", strings.Join(c.args, " "), err, out)
			}
			got := strings.TrimSpace(string(out))
			if got != c.want {
				t.Errorf("go run . %s == %q, want %q", strings.Join(c.args, " "), got, c.want)
			}
		})
	}
}

func TestSeveralNames(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"two names", []string{"ann", "bob"}, "Hello, ann!\nHello, bob!"},
		{"upper two names", []string{"-u", "ann", "bob"}, "HELLO, ANN!\nHELLO, BOB!"},
		{"reverse two names", []string{"-r", "ann", "bob"}, "olleH, nna!\nolleH, bob!"},
		{"upper reverse two names", []string{"-u", "-r", "ann", "bob"}, "OLLEH, NNA!\nOLLEH, BOB!"},
		{"three names", []string{"ann", "bob", "cara"}, "Hello, ann!\nHello, bob!\nHello, cara!"},
		{"greeting flag on every name", []string{"-g", "Hi", "ann", "bob"}, "Hi, ann!\nHi, bob!"},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := exec.Command("go", append([]string{"run", "."}, c.args...)...).CombinedOutput()
			if err != nil {
				t.Fatalf("go run . %s: %v\n%s", strings.Join(c.args, " "), err, out)
			}
			got := strings.TrimSpace(string(out))
			if got != c.want {
				t.Errorf("go run . %s == %q, want %q", strings.Join(c.args, " "), got, c.want)
			}
		})
	}
}

func TestEmptyNameAmongNames(t *testing.T) {
	out, err := exec.Command("go", "run", ".", "ann", "", "bob").CombinedOutput()
	if err == nil {
		t.Fatalf("go run . ann \"\" bob succeeded, want error\n%s", out)
	}
	if got := strings.TrimSpace(string(out)); !strings.Contains(got, `invalid name ""`) {
		t.Errorf("go run . ann \"\" bob == %q, want error containing %q", got, `invalid name ""`)
	}
}

func TestEmptyName(t *testing.T) {
	out, err := exec.Command("go", "run", ".", "").CombinedOutput()
	if err == nil {
		t.Fatalf("go run . \"\" succeeded, want error\n%s", out)
	}
	if got := strings.TrimSpace(string(out)); !strings.Contains(got, `invalid name ""`) {
		t.Errorf("go run . \"\" == %q, want error containing %q", got, `invalid name ""`)
	}
}

func TestEmptyGreeting(t *testing.T) {
	out, err := exec.Command("go", "run", ".", "-g", "", "world").CombinedOutput()
	if err == nil {
		t.Fatalf("go run . -g \"\" world succeeded, want error\n%s", out)
	}
	if got := strings.TrimSpace(string(out)); !strings.Contains(got, `invalid greeting ""`) {
		t.Errorf("go run . -g \"\" world == %q, want error containing %q", got, `invalid greeting ""`)
	}
}
