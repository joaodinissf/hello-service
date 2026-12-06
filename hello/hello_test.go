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
		{"several sorted then limited", []string{"-s", "-max", "2", "cat", "ann", "bob"}, "Hello, ann!\nHello, bob!"},
		{"several sorted then limited upper", []string{"-s", "-max", "2", "-u", "cat", "ann", "bob"}, "HELLO, ANN!\nHELLO, BOB!"},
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
		{"colour", []string{"-c", "Drive"}, "\x1b[32mHello, Drive!\x1b[0m"},
		{"colour upper", []string{"-c", "-u", "Drive"}, "\x1b[32mHELLO, DRIVE!\x1b[0m"},
		{"colour reverse", []string{"-c", "-r", "Drive"}, "\x1b[32molleH, evirD!\x1b[0m"},
		{"colour several", []string{"-c", "ann", "bob"}, "\x1b[32mHello, ann!\x1b[0m\n\x1b[32mHello, bob!\x1b[0m"},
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
		{"colour", "Hello", "Drive", options{colour: true}, "\x1b[32mHello, Drive!\x1b[0m"},
		{"colour upper", "Hello", "Drive", options{colour: true, upper: true}, "\x1b[32mHELLO, DRIVE!\x1b[0m"},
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
	namesFile := filepath.Join(t.TempDir(), "names.txt")
	if err := os.WriteFile(namesFile, []byte("ann\nbob\n"), 0o600); err != nil {
		t.Fatal(err)
	}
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
		{"sorted then limited", []string{"-json", "-s", "-max", "2", "cat", "ann", "bob"}, []jsonGreeting{{"Hello", "ann"}, {"Hello", "bob"}}},
		{"count", []string{"-json", "-n", "3", "ann"}, []jsonGreeting{{"Hello", "ann"}, {"Hello", "ann"}, {"Hello", "ann"}}},
		{"max", []string{"-json", "-max", "2", "ann", "bob", "cat"}, []jsonGreeting{{"Hello", "ann"}, {"Hello", "bob"}}},
		{"max zero", []string{"-json", "-max", "0", "ann", "bob"}, []jsonGreeting{}},
		{"max with other flags", []string{"-json", "-max", "1", "-u", "ann", "bob"}, []jsonGreeting{{"HELLO", "ANN"}}},
		{"repeated", []string{"-json", "ada", "ada"}, []jsonGreeting{{"Hello", "ada"}}},
		{"repeated keeps first position", []string{"-json", "bob", "ann", "bob"}, []jsonGreeting{{"Hello", "bob"}, {"Hello", "ann"}}},
		{"repeated case differs", []string{"-json", "Ada", "ada"}, []jsonGreeting{{"Hello", "Ada"}, {"Hello", "ada"}}},
		{"repeated with count", []string{"-json", "-n", "2", "ada", "ada"}, []jsonGreeting{{"Hello", "ada"}, {"Hello", "ada"}}},
		{"repeated with max", []string{"-json", "-max", "2", "ada", "ada", "bob"}, []jsonGreeting{{"Hello", "ada"}, {"Hello", "bob"}}},
		{"file", []string{"-json", "-f", namesFile}, []jsonGreeting{{"Hello", "ann"}, {"Hello", "bob"}}},
		{"argument names first", []string{"-json", "-f", namesFile, "zed"}, []jsonGreeting{{"Hello", "zed"}, {"Hello", "ann"}, {"Hello", "bob"}}},
		{"colour ignored", []string{"-json", "-c", "Drive"}, []jsonGreeting{{"Hello", "Drive"}}},
		{"colour ignored with upper", []string{"-json", "-c", "-u", "Drive"}, []jsonGreeting{{"HELLO", "DRIVE"}}},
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

// TestNamesFromFile covers -f reading names from a file and from standard
// input, one per line, with the other flags applying and argument names
// greeted before file names.
func TestNamesFromFile(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	names := write("names.txt", "ann\nbob\n")
	unsorted := write("unsorted.txt", "cat\nann\nbob\n")

	for _, c := range []struct {
		name  string
		args  []string
		stdin string
		want  string
	}{
		{"file", []string{"-f", names}, "", "Hello, ann!\nHello, bob!"},
		{"file without final newline", []string{"-f", write("nonl.txt", "ann\nbob")}, "", "Hello, ann!\nHello, bob!"},
		{"file with windows line endings", []string{"-f", write("crlf.txt", "ann\r\nbob\r\n")}, "", "Hello, ann!\nHello, bob!"},
		{"standard input", []string{"-f", "-"}, "cat\ndog\n", "Hello, cat!\nHello, dog!"},
		{"upper applies", []string{"-u", "-f", names}, "", "HELLO, ANN!\nHELLO, BOB!"},
		{"reverse applies", []string{"-r", "-f", names}, "", "olleH, nna!\nolleH, bob!"},
		{"count applies", []string{"-n", "2", "-f", write("one.txt", "ada\n")}, "", "Hello, ada!\nHello, ada!"},
		{"max applies", []string{"-max", "1", "-f", names}, "", "Hello, ann!"},
		{"sort applies", []string{"-s", "-f", unsorted}, "", "Hello, ann!\nHello, bob!\nHello, cat!"},
		{"sort before max applies", []string{"-s", "-max", "2", "-f", unsorted}, "", "Hello, ann!\nHello, bob!"},
		{"argument names first", []string{"-f", names, "zed"}, "", "Hello, zed!\nHello, ann!\nHello, bob!"},
		{"argument name also in file keeps its place", []string{"-f", names, "bob"}, "", "Hello, bob!\nHello, ann!"},
		{"empty file greets the world", []string{"-f", write("empty.txt", "")}, "", "Hello, world!"},
	} {
		t.Run(c.name, func(t *testing.T) {
			cmd := exec.Command(helloBin, c.args...)
			cmd.Stdin = strings.NewReader(c.stdin)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("hello %s: %v\n%s", strings.Join(c.args, " "), err, out)
			}
			got := strings.TrimSpace(string(out))
			if got != c.want {
				t.Errorf("hello %s == %q, want %q", strings.Join(c.args, " "), got, c.want)
			}
		})
	}
}

func TestMissingFile(t *testing.T) {
	// A missing file is an error: the program exits non-zero, greets
	// nothing on stdout, and says which file it could not read on stderr.
	missing := filepath.Join(t.TempDir(), "missing.txt")
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(helloBin, "-f", missing)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if !errors.As(err, &exit) {
		t.Fatalf("hello -f %s: got %v, want exit error", missing, err)
	}
	if exit.ExitCode() == 0 {
		t.Errorf("hello -f %s: exit code %d, want non-zero", missing, exit.ExitCode())
	}
	if got := stdout.String(); got != "" {
		t.Errorf("hello -f %s: stdout == %q, want empty", missing, got)
	}
	if got := stderr.String(); !strings.Contains(got, filepath.Base(missing)) {
		t.Errorf("hello -f %s: stderr == %q, want it to mention the file", missing, got)
	}
}

func TestEmptyNameInFile(t *testing.T) {
	// A blank line in the file is an empty name, and an empty name is
	// still an error, exactly as hello '' is.
	path := filepath.Join(t.TempDir(), "blank.txt")
	if err := os.WriteFile(path, []byte("ann\n\nbob\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(helloBin, "-f", path).CombinedOutput()
	if err == nil {
		t.Fatalf("hello -f %s succeeded, want error\n%s", path, out)
	}
	if got := string(out); !strings.Contains(got, `invalid name ""`) {
		t.Errorf("hello -f %s == %q, want error containing %q", path, got, `invalid name ""`)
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
