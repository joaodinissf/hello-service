// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// buildHello builds the hello command once and returns the path to the binary.
func buildHello(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "hello")
	out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin
}

func TestGreeting(t *testing.T) {
	bin := buildHello(t)
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"default", nil, "Hello, world!"},
		{"single", []string{"Drive"}, "Hello, Drive!"},
		{"reverse", []string{"-r", "Drive"}, "olleH, evirD!"},
		{"upper", []string{"-u", "Drive"}, "HELLO, DRIVE!"},
		{"upper reverse", []string{"-u", "-r", "Drive"}, "OLLEH, EVIRD!"},
		{"multi-byte", []string{"Zoë"}, "Hello, Zoë!"},
		{"multi-byte reverse", []string{"-r", "Zoë"}, "olleH, ëoZ!"},
		{"multi-byte upper reverse", []string{"-u", "-r", "Zoë"}, "OLLEH, ËOZ!"},
		{"multiple names", []string{"ann", "bob"}, "Hello, ann!\nHello, bob!"},
		{"multiple names upper", []string{"-u", "ann", "bob"}, "HELLO, ANN!\nHELLO, BOB!"},
		{"multiple names reverse", []string{"-r", "ann", "bob"}, "olleH, nna!\nolleH, bob!"},
		{"multiple names upper reverse", []string{"-u", "-r", "ann", "bob"}, "OLLEH, NNA!\nOLLEH, BOB!"},
		{"multiple names mixed length", []string{"Zoë", "Drive"}, "Hello, Zoë!\nHello, Drive!"},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := exec.Command(bin, c.args...).CombinedOutput()
			if err != nil {
				t.Fatalf("%s %s: %v\n%s", bin, strings.Join(c.args, " "), err, out)
			}
			got := strings.TrimSpace(string(out))
			if got != c.want {
				t.Errorf("%s %s == %q, want %q", bin, strings.Join(c.args, " "), got, c.want)
			}
		})
	}
}

func TestEmptyName(t *testing.T) {
	bin := buildHello(t)
	for _, args := range [][]string{
		{""},
		{"ann", "", "bob"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			out, err := exec.Command(bin, args...).CombinedOutput()
			if err == nil {
				t.Fatalf("%s %s succeeded, want error\n%s", bin, strings.Join(args, " "), out)
			}
			var exitErr *exec.ExitError
			if !errors.As(err, &exitErr) || exitErr.ExitCode() != 1 {
				t.Fatalf("%s %s: %v, want exit status 1\n%s", bin, strings.Join(args, " "), err, out)
			}
			got := strings.TrimSpace(string(out))
			if !strings.Contains(got, `invalid name ""`) {
				t.Errorf("%s %s output == %q, want error containing %q", bin, strings.Join(args, " "), got, `invalid name ""`)
			}
			if strings.Contains(got, "Hello,") || strings.Contains(got, "HELLO,") {
				t.Errorf("%s %s output greeted a name:\n%s", bin, strings.Join(args, " "), got)
			}
		})
	}
}

func TestEmptyGreeting(t *testing.T) {
	bin := buildHello(t)
	out, err := exec.Command(bin, "-g", "", "world").CombinedOutput()
	if err == nil {
		t.Fatalf("%s -g \"\" world succeeded, want error\n%s", bin, out)
	}
	if got := strings.TrimSpace(string(out)); !strings.Contains(got, `invalid greeting ""`) {
		t.Errorf("%s -g \"\" world == %q, want error containing %q", bin, got, `invalid greeting ""`)
	}
}
