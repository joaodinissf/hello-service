// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// helloBin is the path to a hello binary built once for tests that need to
// observe the program's exit code (go run masks it as exit status 1).
var helloBin string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "hello-test")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	helloBin = filepath.Join(dir, "hello")
	if out, err := exec.Command("go", "build", "-o", helloBin, ".").CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "go build: %v\n%s", err, out)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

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
		{"several upper", []string{"-u", "ann", "bob"}, "HELLO, ANN!\nHELLO, BOB!"},
		{"several reverse", []string{"-r", "ann", "bob"}, "olleH, nna!\nolleH, bob!"},
		{"several upper reverse", []string{"-u", "-r", "ann", "bob"}, "OLLEH, NNA!\nOLLEH, BOB!"},
		{"several sorted", []string{"-s", "cat", "ann", "bob"}, "Hello, ann!\nHello, bob!\nHello, cat!"},
		{"several already sorted", []string{"-s", "ann", "bob"}, "Hello, ann!\nHello, bob!"},
		{"several sorted upper", []string{"-s", "-u", "bob", "ann"}, "HELLO, ANN!\nHELLO, BOB!"},
		{"count", []string{"-n", "3", "ann"}, "Hello, ann!\nHello, ann!\nHello, ann!"},
		{"max", []string{"-max", "2", "ann", "bob", "cat"}, "Hello, ann!\nHello, bob!"},
		{"max above number of names", []string{"-max", "3", "ann", "bob"}, "Hello, ann!\nHello, bob!"},
		{"max zero", []string{"-max", "0", "ann", "bob"}, ""},
		{"max with other flags", []string{"-max", "1", "-u", "ann", "bob"}, "HELLO, ANN!"},
		{"at sign name", []string{"@joaodinissf"}, "Hello, @joaodinissf!"},
		{"hash name", []string{"#1"}, "Hello, #1!"},
		{"repeated", []string{"ada", "ada"}, "Hello, ada!"},
		{"repeated keeps first position", []string{"bob", "ann", "bob"}, "Hello, bob!\nHello, ann!"},
		{"repeated case differs", []string{"Ada", "ada"}, "Hello, Ada!\nHello, ada!"},
		{"repeated with count", []string{"-n", "2", "ada", "ada"}, "Hello, ada!\nHello, ada!"},
		{"repeated with max", []string{"-max", "2", "ada", "ada", "bob"}, "Hello, ada!\nHello, bob!"},
		{"repeated with sort", []string{"-s", "cat", "ann", "ann", "bob"}, "Hello, ann!\nHello, bob!\nHello, cat!"},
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

func TestGreetingLine(t *testing.T) {
	for _, c := range []struct {
		name     string
		greeting string
		who      string
		opts     options
		want     string
	}{
		{"plain", "Hello", "world", options{}, "Hello, world!"},
		{"plain name", "Hello", "Drive", options{}, "Hello, Drive!"},
		{"reverse", "Hello", "Drive", options{reverse: true}, "olleH, evirD!"},
		{"upper", "Hello", "Drive", options{upper: true}, "HELLO, DRIVE!"},
		{"upper reverse", "Hello", "Drive", options{reverse: true, upper: true}, "OLLEH, EVIRD!"},
		{"multi-byte reverse", "Hello", "Zoë", options{reverse: true}, "olleH, ëoZ!"},
		{"multi-byte upper reverse", "Hello", "Zoë", options{reverse: true, upper: true}, "OLLEH, ËOZ!"},
		{"custom greeting", "Hi", "Drive", options{}, "Hi, Drive!"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := greetingLine(c.greeting, c.who, c.opts)
			if got != c.want {
				t.Errorf("greetingLine(%q, %q, %+v) == %q, want %q", c.greeting, c.who, c.opts, got, c.want)
			}
		})
	}
}

func TestUniqueNames(t *testing.T) {
	for _, c := range []struct {
		name  string
		names []string
		want  []string
	}{
		{"none repeated", []string{"ann", "bob"}, []string{"ann", "bob"}},
		{"one repeated", []string{"ada", "ada"}, []string{"ada"}},
		{"keeps first position", []string{"bob", "ann", "bob"}, []string{"bob", "ann"}},
		{"case matters", []string{"Ada", "ada"}, []string{"Ada", "ada"}},
		{"all repeated", []string{"x", "x", "x"}, []string{"x"}},
		{"empty", []string{}, []string{}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := uniqueNames(c.names)
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("uniqueNames(%q) == %q, want %q", c.names, got, c.want)
			}
		})
	}
}

func TestJSON(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		want []jsonGreeting
	}{
		{"default", []string{"-json"}, []jsonGreeting{{"Hello", "world"}}},
		{"name", []string{"-json", "Drive"}, []jsonGreeting{{"Hello", "Drive"}}},
		{"custom greeting", []string{"-json", "-g", "Hi", "Drive"}, []jsonGreeting{{"Hi", "Drive"}}},
		{"reverse", []string{"-json", "-r", "Drive"}, []jsonGreeting{{"olleH", "evirD"}}},
		{"upper", []string{"-json", "-u", "Drive"}, []jsonGreeting{{"HELLO", "DRIVE"}}},
		{"upper reverse", []string{"-json", "-u", "-r", "Drive"}, []jsonGreeting{{"OLLEH", "EVIRD"}}},
		{"multi-byte reverse", []string{"-json", "-r", "Zoë"}, []jsonGreeting{{"olleH", "ëoZ"}}},
		{"several", []string{"-json", "ann", "bob"}, []jsonGreeting{{"Hello", "ann"}, {"Hello", "bob"}}},
		{"several sorted", []string{"-json", "-s", "cat", "ann", "bob"}, []jsonGreeting{{"Hello", "ann"}, {"Hello", "bob"}, {"Hello", "cat"}}},
		{"count", []string{"-json", "-n", "3", "ann"}, []jsonGreeting{{"Hello", "ann"}, {"Hello", "ann"}, {"Hello", "ann"}}},
		{"max", []string{"-json", "-max", "2", "ann", "bob", "cat"}, []jsonGreeting{{"Hello", "ann"}, {"Hello", "bob"}}},
		{"max zero", []string{"-json", "-max", "0", "ann", "bob"}, []jsonGreeting{}},
		{"max with other flags", []string{"-json", "-max", "1", "-u", "ann", "bob"}, []jsonGreeting{{"HELLO", "ANN"}}},
		{"repeated", []string{"-json", "ada", "ada"}, []jsonGreeting{{"Hello", "ada"}}},
		{"repeated keeps first position", []string{"-json", "bob", "ann", "bob"}, []jsonGreeting{{"Hello", "bob"}, {"Hello", "ann"}}},
		{"repeated case differs", []string{"-json", "Ada", "ada"}, []jsonGreeting{{"Hello", "Ada"}, {"Hello", "ada"}}},
		{"repeated with count", []string{"-json", "-n", "2", "ada", "ada"}, []jsonGreeting{{"Hello", "ada"}, {"Hello", "ada"}}},
		{"repeated with max", []string{"-json", "-max", "2", "ada", "ada", "bob"}, []jsonGreeting{{"Hello", "ada"}, {"Hello", "bob"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := exec.Command("go", append([]string{"run", "."}, c.args...)...).CombinedOutput()
			if err != nil {
				t.Fatalf("go run . %s: %v\n%s", strings.Join(c.args, " "), err, out)
			}
			var got []jsonGreeting
			if err := json.Unmarshal(out, &got); err != nil {
				t.Fatalf("go run . %s: output is not valid JSON: %v\n%s", strings.Join(c.args, " "), err, out)
			}
			if got == nil {
				got = []jsonGreeting{}
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("go run . %s == %+v, want %+v", strings.Join(c.args, " "), got, c.want)
			}
		})
	}
}

func TestJSONEmptyName(t *testing.T) {
	// An empty name is refused before any JSON is produced, so the error
	// goes to stderr and stdout stays empty (built binary, so exit code is
	// the program's own, unlike go run).
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(helloBin, "-json", "")
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatalf("hello -json \"\": got %v, want exit error", err)
	}
	if exit.ExitCode() == 0 {
		t.Errorf("hello -json \"\": exit code %d, want non-zero", exit.ExitCode())
	}
	if got := stdout.String(); got != "" {
		t.Errorf("hello -json \"\": stdout == %q, want empty", got)
	}
	if got := stderr.String(); !strings.Contains(got, `invalid name ""`) {
		t.Errorf("hello -json \"\": stderr == %q, want error containing %q", got, `invalid name ""`)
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

func TestEmptyNameAmongNames(t *testing.T) {
	out, err := exec.Command("go", "run", ".", "ann", "", "bob").CombinedOutput()
	if err == nil {
		t.Fatalf("go run . ann \"\" bob succeeded, want error\n%s", out)
	}
	if got := strings.TrimSpace(string(out)); !strings.Contains(got, `invalid name ""`) {
		t.Errorf("go run . ann \"\" bob == %q, want error containing %q", got, `invalid name ""`)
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

func TestInvalidCount(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
	}{
		{"zero", []string{"-n", "0", "ann"}},
		{"negative", []string{"-n", "-1", "ann"}},
		{"not a number", []string{"-n", "x", "ann"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := exec.Command(helloBin, c.args...).CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				t.Fatalf("hello %s: got %v, want exit error\n%s", strings.Join(c.args, " "), err, out)
			}
			if exit.ExitCode() != 2 {
				t.Errorf("hello %s: exit code %d, want 2\n%s", strings.Join(c.args, " "), exit.ExitCode(), out)
			}
			if got := string(out); !strings.Contains(got, "usage: hello") {
				t.Errorf("hello %s == %q, want usage", strings.Join(c.args, " "), got)
			}
		})
	}
}

func TestInvalidMax(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
	}{
		{"negative", []string{"-max", "-1", "ann"}},
		{"not a number", []string{"-max", "x", "ann"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			out, err := exec.Command(helloBin, c.args...).CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) {
				t.Fatalf("hello %s: got %v, want exit error\n%s", strings.Join(c.args, " "), err, out)
			}
			if exit.ExitCode() != 2 {
				t.Errorf("hello %s: exit code %d, want 2\n%s", strings.Join(c.args, " "), exit.ExitCode(), out)
			}
			if got := string(out); !strings.Contains(got, "usage: hello") {
				t.Errorf("hello %s == %q, want usage", strings.Join(c.args, " "), got)
			}
		})
	}
}
