// Copyright 2023 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package greet

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// run calls Run with the given arguments and returns its exit code, stdout and
// stderr.
func run(args []string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

// setStdin replaces os.Stdin with a pipe carrying s for the duration of the
// test and returns a function that restores it.
func setStdin(t *testing.T, s string) func() {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.WriteString(s); err != nil {
		t.Fatal(err)
	}
	w.Close()
	old := os.Stdin
	os.Stdin = r
	return func() {
		os.Stdin = old
		r.Close()
	}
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
		{"excluded", []string{"-x", "bob", "ann", "bob", "cy"}, "Hello, ann!\nHello, cy!"},
		{"excluded case differs", []string{"-x", "ada", "Ada", "ada"}, "Hello, Ada!"},
		{"excluded whitespace is exact", []string{"-x", "ann, bob", "ann", "bob"}, "Hello, bob!"},
		{"excluded before max", []string{"-max", "2", "-x", "ann", "ann", "bob", "cat"}, "Hello, bob!\nHello, cat!"},
		{"excluded before sorted max", []string{"-s", "-max", "2", "-x", "ann", "cat", "ann", "bob"}, "Hello, bob!\nHello, cat!"},
		{"all excluded", []string{"-x", "ann,bob", "ann", "bob"}, ""},
		{"implicit world excluded", []string{"-x", "world"}, ""},
		{"no match keeps implicit world", []string{"-x", "bob"}, "Hello, world!"},
		{"excluded with other flags", []string{"-x", "ann", "-u", "ann", "bob"}, "HELLO, BOB!"},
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
		{"spanish", []string{"-es", "ana"}, "Hola, ana!"},
		{"spanish default name", []string{"-es"}, "Hola, world!"},
		{"spanish custom g wins", []string{"-es", "-g", "Hi", "ana"}, "Hi, ana!"},
		{"spanish g wins whatever the order", []string{"-g", "Hi", "-es", "ana"}, "Hi, ana!"},
		{"spanish reverse", []string{"-es", "-r", "ana"}, "aloH, ana!"},
		{"spanish upper", []string{"-es", "-u", "ana"}, "HOLA, ANA!"},
		{"spanish upper reverse", []string{"-es", "-u", "-r", "ana"}, "ALOH, ANA!"},
		{"spanish count", []string{"-es", "-n", "2", "ana"}, "Hola, ana!\nHola, ana!"},
		{"spanish max", []string{"-es", "-max", "1", "ana", "bob"}, "Hola, ana!"},
		{"spanish sort", []string{"-es", "-s", "cat", "ann", "bob"}, "Hola, ann!\nHola, bob!\nHola, cat!"},
		{"spanish colour", []string{"-es", "-c", "ana"}, "\x1b[32mHola, ana!\x1b[0m"},
		{"portuguese", []string{"-pt", "ana"}, "Olá, ana!"},
		{"portuguese default name", []string{"-pt"}, "Olá, world!"},
		{"portuguese custom g wins", []string{"-pt", "-g", "Hi", "ana"}, "Hi, ana!"},
		{"portuguese g wins whatever the order", []string{"-g", "Hi", "-pt", "ana"}, "Hi, ana!"},
		{"portuguese reverse", []string{"-pt", "-r", "ana"}, "álO, ana!"},
		{"portuguese upper", []string{"-pt", "-u", "ana"}, "OLÁ, ANA!"},
		{"portuguese upper reverse", []string{"-pt", "-u", "-r", "ana"}, "ÁLO, ANA!"},
		{"portuguese count", []string{"-pt", "-n", "2", "ana"}, "Olá, ana!\nOlá, ana!"},
		{"portuguese max", []string{"-pt", "-max", "1", "ana", "bob"}, "Olá, ana!"},
		{"portuguese sort", []string{"-pt", "-s", "cat", "ann", "bob"}, "Olá, ann!\nOlá, bob!\nOlá, cat!"},
		{"portuguese colour", []string{"-pt", "-c", "ana"}, "\x1b[32mOlá, ana!\x1b[0m"},
		{"french", []string{"-fr", "ana"}, "Bonjour, ana!"},
		{"french default name", []string{"-fr"}, "Bonjour, world!"},
		{"french custom g wins", []string{"-fr", "-g", "Hi", "ana"}, "Hi, ana!"},
		{"french g wins whatever the order", []string{"-g", "Hi", "-fr", "ana"}, "Hi, ana!"},
		{"french reverse", []string{"-fr", "-r", "ana"}, "ruojnoB, ana!"},
		{"french upper", []string{"-fr", "-u", "ana"}, "BONJOUR, ANA!"},
		{"french upper reverse", []string{"-fr", "-u", "-r", "ana"}, "RUOJNOB, ANA!"},
		{"french count", []string{"-fr", "-n", "2", "ana"}, "Bonjour, ana!\nBonjour, ana!"},
		{"french max", []string{"-fr", "-max", "1", "ana", "bob"}, "Bonjour, ana!"},
		{"french sort", []string{"-fr", "-s", "cat", "ann", "bob"}, "Bonjour, ann!\nBonjour, bob!\nBonjour, cat!"},
		{"french colour", []string{"-fr", "-c", "ana"}, "\x1b[32mBonjour, ana!\x1b[0m"},
		{"italian", []string{"-it", "ana"}, "Ciao, ana!"},
		{"italian default name", []string{"-it"}, "Ciao, world!"},
		{"italian custom g wins", []string{"-it", "-g", "Hi", "ana"}, "Hi, ana!"},
		{"italian g wins whatever the order", []string{"-g", "Hi", "-it", "ana"}, "Hi, ana!"},
		{"italian reverse", []string{"-it", "-r", "ana"}, "oaiC, ana!"},
		{"italian upper", []string{"-it", "-u", "ana"}, "CIAO, ANA!"},
		{"italian upper reverse", []string{"-it", "-u", "-r", "ana"}, "OAIC, ANA!"},
		{"italian count", []string{"-it", "-n", "2", "ana"}, "Ciao, ana!\nCiao, ana!"},
		{"italian max", []string{"-it", "-max", "1", "ana", "bob"}, "Ciao, ana!"},
		{"italian sort", []string{"-it", "-s", "cat", "ann", "bob"}, "Ciao, ann!\nCiao, bob!\nCiao, cat!"},
		{"italian colour", []string{"-it", "-c", "ana"}, "\x1b[32mCiao, ana!\x1b[0m"},
		{"german", []string{"-de", "ana"}, "Hallo, ana!"},
		{"german default name", []string{"-de"}, "Hallo, world!"},
		{"german custom g wins", []string{"-de", "-g", "Hi", "ana"}, "Hi, ana!"},
		{"german g wins whatever the order", []string{"-g", "Hi", "-de", "ana"}, "Hi, ana!"},
		{"german reverse", []string{"-de", "-r", "ana"}, "ollaH, ana!"},
		{"german upper", []string{"-de", "-u", "ana"}, "HALLO, ANA!"},
		{"german upper reverse", []string{"-de", "-u", "-r", "ana"}, "OLLAH, ANA!"},
		{"german count", []string{"-de", "-n", "2", "ana"}, "Hallo, ana!\nHallo, ana!"},
		{"german max", []string{"-de", "-max", "1", "ana", "bob"}, "Hallo, ana!"},
		{"german sort", []string{"-de", "-s", "cat", "ann", "bob"}, "Hallo, ann!\nHallo, bob!\nHallo, cat!"},
		{"german colour", []string{"-de", "-c", "ana"}, "\x1b[32mHallo, ana!\x1b[0m"},
		{"portuguese false leaves spanish", []string{"-pt=false", "-es", "ana"}, "Hola, ana!"},
		{"spanish false leaves portuguese", []string{"-es=false", "-pt", "ana"}, "Olá, ana!"},
		{"french false leaves spanish", []string{"-fr=false", "-es", "ana"}, "Hola, ana!"},
		{"french false leaves portuguese", []string{"-fr=false", "-pt", "ana"}, "Olá, ana!"},
		{"italian false leaves spanish", []string{"-it=false", "-es", "ana"}, "Hola, ana!"},
		{"italian false leaves portuguese", []string{"-it=false", "-pt", "ana"}, "Olá, ana!"},
		{"italian false leaves french", []string{"-it=false", "-fr", "ana"}, "Bonjour, ana!"},
		{"german false leaves spanish", []string{"-de=false", "-es", "ana"}, "Hola, ana!"},
		{"german false leaves portuguese", []string{"-de=false", "-pt", "ana"}, "Olá, ana!"},
		{"german false leaves french", []string{"-de=false", "-fr", "ana"}, "Bonjour, ana!"},
		{"german false leaves italian", []string{"-de=false", "-it", "ana"}, "Ciao, ana!"},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, stdout, stderr := run(c.args)
			if code != 0 {
				t.Fatalf("Run(%q): exit code %d, want 0\nstderr: %s", c.args, code, stderr)
			}
			got := strings.TrimSpace(stdout)
			if got != c.want {
				t.Errorf("Run(%q) stdout == %q, want %q", c.args, got, c.want)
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
	bomNamesFile := filepath.Join(filepath.Dir(namesFile), "bom-names.txt")
	if err := os.WriteFile(bomNamesFile, []byte("\uFEFFann\nbob\n"), 0o600); err != nil {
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
		{"excluded", []string{"-json", "-x", "bob", "ann", "bob", "cy"}, []jsonGreeting{{"Hello", "ann"}, {"Hello", "cy"}}},
		{"excluded before max", []string{"-json", "-max", "2", "-x", "ann", "ann", "bob", "cat"}, []jsonGreeting{{"Hello", "bob"}, {"Hello", "cat"}}},
		{"all excluded", []string{"-json", "-x", "ann,bob", "ann", "bob"}, []jsonGreeting{}},
		{"implicit world excluded", []string{"-json", "-x", "world"}, []jsonGreeting{}},
		{"repeated", []string{"-json", "ada", "ada"}, []jsonGreeting{{"Hello", "ada"}}},
		{"repeated keeps first position", []string{"-json", "bob", "ann", "bob"}, []jsonGreeting{{"Hello", "bob"}, {"Hello", "ann"}}},
		{"repeated case differs", []string{"-json", "Ada", "ada"}, []jsonGreeting{{"Hello", "Ada"}, {"Hello", "ada"}}},
		{"repeated with count", []string{"-json", "-n", "2", "ada", "ada"}, []jsonGreeting{{"Hello", "ada"}, {"Hello", "ada"}}},
		{"repeated with max", []string{"-json", "-max", "2", "ada", "ada", "bob"}, []jsonGreeting{{"Hello", "ada"}, {"Hello", "bob"}}},
		{"file", []string{"-json", "-f", namesFile}, []jsonGreeting{{"Hello", "ann"}, {"Hello", "bob"}}},
		{"file with byte order mark", []string{"-json", "-f", bomNamesFile}, []jsonGreeting{{"Hello", "ann"}, {"Hello", "bob"}}},
		{"argument names first", []string{"-json", "-f", namesFile, "zed"}, []jsonGreeting{{"Hello", "zed"}, {"Hello", "ann"}, {"Hello", "bob"}}},
		{"colour ignored", []string{"-json", "-c", "Drive"}, []jsonGreeting{{"Hello", "Drive"}}},
		{"colour ignored with upper", []string{"-json", "-c", "-u", "Drive"}, []jsonGreeting{{"HELLO", "DRIVE"}}},
		{"spanish", []string{"-json", "-es", "ana"}, []jsonGreeting{{"Hola", "ana"}}},
		{"spanish custom g wins", []string{"-json", "-es", "-g", "Hi", "ana"}, []jsonGreeting{{"Hi", "ana"}}},
		{"spanish upper", []string{"-json", "-es", "-u", "ana"}, []jsonGreeting{{"HOLA", "ANA"}}},
		{"portuguese", []string{"-json", "-pt", "ana"}, []jsonGreeting{{"Olá", "ana"}}},
		{"portuguese custom g wins", []string{"-json", "-pt", "-g", "Hi", "ana"}, []jsonGreeting{{"Hi", "ana"}}},
		{"portuguese upper", []string{"-json", "-pt", "-u", "ana"}, []jsonGreeting{{"OLÁ", "ANA"}}},
		{"french", []string{"-json", "-fr", "ana"}, []jsonGreeting{{"Bonjour", "ana"}}},
		{"french custom g wins", []string{"-json", "-fr", "-g", "Hi", "ana"}, []jsonGreeting{{"Hi", "ana"}}},
		{"french upper", []string{"-json", "-fr", "-u", "ana"}, []jsonGreeting{{"BONJOUR", "ANA"}}},
		{"italian", []string{"-json", "-it", "ana"}, []jsonGreeting{{"Ciao", "ana"}}},
		{"italian custom g wins", []string{"-json", "-it", "-g", "Hi", "ana"}, []jsonGreeting{{"Hi", "ana"}}},
		{"italian upper", []string{"-json", "-it", "-u", "ana"}, []jsonGreeting{{"CIAO", "ANA"}}},
		{"german", []string{"-json", "-de", "ana"}, []jsonGreeting{{"Hallo", "ana"}}},
		{"german custom g wins", []string{"-json", "-de", "-g", "Hi", "ana"}, []jsonGreeting{{"Hi", "ana"}}},
		{"german upper", []string{"-json", "-de", "-u", "ana"}, []jsonGreeting{{"HALLO", "ANA"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, stdout, stderr := run(c.args)
			if code != 0 {
				t.Fatalf("Run(%q): exit code %d, want 0\nstderr: %s", c.args, code, stderr)
			}
			if len(c.want) == 0 && stdout != "[]\n" {
				t.Errorf("Run(%q) stdout == %q, want []\\n", c.args, stdout)
			}
			var got []jsonGreeting
			if err := json.Unmarshal([]byte(stdout), &got); err != nil {
				t.Fatalf("Run(%q): output is not valid JSON: %v\n%s", c.args, err, stdout)
			}
			if got == nil {
				got = []jsonGreeting{}
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("Run(%q) == %+v, want %+v", c.args, got, c.want)
			}
		})
	}
}

func TestJSONEmptyName(t *testing.T) {
	// An empty name is refused before any JSON is produced, so the error
	// goes to stderr and stdout stays empty.
	code, stdout, stderr := run([]string{"-json", ""})
	if code == 0 {
		t.Fatalf("Run(-json \"\"): exit code 0, want non-zero")
	}
	if stdout != "" {
		t.Errorf("Run(-json \"\"): stdout == %q, want empty", stdout)
	}
	if !strings.Contains(stderr, `invalid name ""`) {
		t.Errorf("Run(-json \"\"): stderr == %q, want error containing %q", stderr, `invalid name ""`)
	}
}

func TestEmptyName(t *testing.T) {
	code, stdout, stderr := run([]string{""})
	if code == 0 {
		t.Fatalf("Run(\"\") succeeded, want error\n%s", stdout+stderr)
	}
	if !strings.Contains(stderr, `invalid name ""`) {
		t.Errorf("Run(\"\") stderr == %q, want error containing %q", stderr, `invalid name ""`)
	}
}

func TestEmptyNameAmongNames(t *testing.T) {
	code, stdout, stderr := run([]string{"ann", "", "bob"})
	if code == 0 {
		t.Fatalf("Run(ann \"\" bob) succeeded, want error\n%s", stdout+stderr)
	}
	if !strings.Contains(stderr, `invalid name ""`) {
		t.Errorf("Run(ann \"\" bob) stderr == %q, want error containing %q", stderr, `invalid name ""`)
	}
}

func TestEmptyNameInExcludeList(t *testing.T) {
	for _, value := range []string{"", ",ann", "ann,", "ann,,bob", ","} {
		t.Run(value, func(t *testing.T) {
			code, stdout, stderr := run([]string{"-x", value, "ann"})
			if code == 0 {
				t.Fatalf("Run(-x %q ann) succeeded, want error\n%s", value, stdout+stderr)
			}
			if stdout != "" {
				t.Errorf("Run(-x %q ann): stdout == %q, want empty", value, stdout)
			}
			if !strings.Contains(stderr, `invalid name ""`) {
				t.Errorf("Run(-x %q ann) stderr == %q, want error containing %q", value, stderr, `invalid name ""`)
			}
		})
	}
}

func TestEmptyGreeting(t *testing.T) {
	code, stdout, stderr := run([]string{"-g", "", "world"})
	if code == 0 {
		t.Fatalf("Run(-g \"\" world) succeeded, want error\n%s", stdout+stderr)
	}
	if !strings.Contains(stderr, `invalid greeting ""`) {
		t.Errorf("Run(-g \"\" world) stderr == %q, want error containing %q", stderr, `invalid greeting ""`)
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
			code, stdout, stderr := run(c.args)
			if code != 2 {
				t.Errorf("Run(%q): exit code %d, want 2\n%s", c.args, code, stdout+stderr)
			}
			if got := stdout + stderr; !strings.Contains(got, "usage: hello") {
				t.Errorf("Run(%q) == %q, want usage", c.args, got)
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
		{"file with byte order mark", []string{"-f", write("bom.txt", "\uFEFFann\r\nbob\r\n")}, "", "Hello, ann!\nHello, bob!"},
		{"file byte order mark deduplicates argument", []string{"-f", write("bom-repeat.txt", "\uFEFFann\n"), "ann"}, "", "Hello, ann!"},
		{"file keeps byte order marks elsewhere", []string{"-f", write("bom-elsewhere.txt", "ann\uFEFF\n\uFEFFbob\n")}, "", "Hello, ann\uFEFF!\nHello, \uFEFFbob!"},
		{"standard input", []string{"-f", "-"}, "cat\ndog\n", "Hello, cat!\nHello, dog!"},
		{"standard input with byte order mark", []string{"-f", "-"}, "\uFEFFann\nbob\n", "Hello, ann!\nHello, bob!"},
		{"standard input keeps byte order marks elsewhere", []string{"-f", "-"}, "ann\uFEFF\n\uFEFFbob\n", "Hello, ann\uFEFF!\nHello, \uFEFFbob!"},
		{"upper applies", []string{"-u", "-f", names}, "", "HELLO, ANN!\nHELLO, BOB!"},
		{"reverse applies", []string{"-r", "-f", names}, "", "olleH, nna!\nolleH, bob!"},
		{"count applies", []string{"-n", "2", "-f", write("one.txt", "ada\n")}, "", "Hello, ada!\nHello, ada!"},
		{"max applies", []string{"-max", "1", "-f", names}, "", "Hello, ann!"},
		{"exclusion applies to argument and file names", []string{"-x", "zed,ann", "-f", names, "zed"}, "", "Hello, bob!"},
		{"exclusion before max applies", []string{"-max", "1", "-x", "ann", "-f", names}, "", "Hello, bob!"},
		{"all file names excluded", []string{"-x", "ann,bob", "-f", names}, "", ""},
		{"sort applies", []string{"-s", "-f", unsorted}, "", "Hello, ann!\nHello, bob!\nHello, cat!"},
		{"sort before max applies", []string{"-s", "-max", "2", "-f", unsorted}, "", "Hello, ann!\nHello, bob!"},
		{"argument names first", []string{"-f", names, "zed"}, "", "Hello, zed!\nHello, ann!\nHello, bob!"},
		{"argument name also in file keeps its place", []string{"-f", names, "bob"}, "", "Hello, bob!\nHello, ann!"},
		{"empty file greets the world", []string{"-f", write("empty.txt", "")}, "", "Hello, world!"},
		{"spanish applies", []string{"-es", "-f", names}, "", "Hola, ann!\nHola, bob!"},
		{"portuguese applies", []string{"-pt", "-f", names}, "", "Olá, ann!\nOlá, bob!"},
		{"french applies", []string{"-fr", "-f", names}, "", "Bonjour, ann!\nBonjour, bob!"},
		{"italian applies", []string{"-it", "-f", names}, "", "Ciao, ann!\nCiao, bob!"},
		{"german applies", []string{"-de", "-f", names}, "", "Hallo, ann!\nHallo, bob!"},
	} {
		t.Run(c.name, func(t *testing.T) {
			restore := setStdin(t, c.stdin)
			defer restore()
			code, stdout, stderr := run(c.args)
			if code != 0 {
				t.Fatalf("Run(%q): exit code %d, want 0\nstderr: %s", c.args, code, stderr)
			}
			got := strings.TrimSpace(stdout)
			if got != c.want {
				t.Errorf("Run(%q) == %q, want %q", c.args, got, c.want)
			}
		})
	}
}

func TestMissingFile(t *testing.T) {
	// A missing file is an error: the function exits non-zero, greets
	// nothing on stdout, and says which file it could not read on stderr.
	missing := filepath.Join(t.TempDir(), "missing.txt")
	code, stdout, stderr := run([]string{"-f", missing})
	if code == 0 {
		t.Fatalf("Run(-f %s): exit code 0, want non-zero", missing)
	}
	if stdout != "" {
		t.Errorf("Run(-f %s): stdout == %q, want empty", missing, stdout)
	}
	if !strings.Contains(stderr, filepath.Base(missing)) {
		t.Errorf("Run(-f %s): stderr == %q, want it to mention the file", missing, stderr)
	}
}

func TestEmptyNameInFile(t *testing.T) {
	// A blank line in the file is an empty name, and an empty name is
	// still an error, exactly as hello '' is.
	path := filepath.Join(t.TempDir(), "blank.txt")
	if err := os.WriteFile(path, []byte("ann\n\nbob\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := run([]string{"-f", path})
	if code == 0 {
		t.Fatalf("Run(-f %s) succeeded, want error\n%s", path, stdout+stderr)
	}
	if !strings.Contains(stderr, `invalid name ""`) {
		t.Errorf("Run(-f %s) stderr == %q, want error containing %q", path, stderr, `invalid name ""`)
	}
}

func TestByteOrderMarkOnly(t *testing.T) {
	// Removing the mark leaves an empty first name, which is an error just
	// like any other blank line in a names file.
	path := filepath.Join(t.TempDir(), "bom-only.txt")
	if err := os.WriteFile(path, []byte("\uFEFF"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name  string
		args  []string
		stdin string
	}{
		{"file", []string{"-f", path}, ""},
		{"standard input", []string{"-f", "-"}, "\uFEFF"},
	} {
		t.Run(c.name, func(t *testing.T) {
			restore := setStdin(t, c.stdin)
			defer restore()
			code, stdout, stderr := run(c.args)
			if code == 0 {
				t.Fatalf("Run(%q) succeeded, want error\n%s", c.args, stdout+stderr)
			}
			if stdout != "" {
				t.Errorf("Run(%q): stdout == %q, want empty", c.args, stdout)
			}
			if !strings.Contains(stderr, `invalid name ""`) {
				t.Errorf("Run(%q) stderr == %q, want error containing %q", c.args, stderr, `invalid name ""`)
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
			code, stdout, stderr := run(c.args)
			if code != 2 {
				t.Errorf("Run(%q): exit code %d, want 2\n%s", c.args, code, stdout+stderr)
			}
			if got := stdout + stderr; !strings.Contains(got, "usage: hello") {
				t.Errorf("Run(%q) == %q, want usage", c.args, got)
			}
		})
	}
}

// TestPortugueseSpanishConflict covers the Spanish/Portuguese pair:
// -pt and -es name two languages, so giving both is refused with exit code 2
// and no greeting on stdout. This holds even when -g is also given: -g wins
// over a single language flag, not over the conflict, and the same error is
// reported whatever order the flags are given in.
func TestPortugueseSpanishConflict(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
	}{
		{"pt then es", []string{"-pt", "-es", "ana"}},
		{"es then pt", []string{"-es", "-pt", "ana"}},
		{"pt, es and g", []string{"-pt", "-es", "-g", "Hi", "ana"}},
		{"g, pt and es", []string{"-g", "Hi", "-pt", "-es", "ana"}},
		{"pt and es explicitly true", []string{"-pt=true", "-es=true", "ana"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, stdout, stderr := run(c.args)
			if code != 2 {
				t.Errorf("Run(%q): exit code %d, want 2", c.args, code)
			}
			if stdout != "" {
				t.Errorf("Run(%q): stdout == %q, want empty", c.args, stdout)
			}
			if !strings.Contains(stderr, "cannot use -pt with -es") {
				t.Errorf("Run(%q): stderr == %q, want error containing %q", c.args, stderr, "cannot use -pt with -es")
			}
		})
	}
}

// TestFrenchLanguageConflict covers the language pairs that involve -fr:
// -fr cannot be combined with -es or -pt, so giving both is refused with exit
// code 2 and no greeting on stdout, even when -g is also given. The error
// names the pair. When all three languages are enabled, the original
// Spanish/Portuguese error is kept.
func TestFrenchLanguageConflict(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"fr then es", []string{"-fr", "-es", "ana"}, "cannot use -fr with -es"},
		{"es then fr", []string{"-es", "-fr", "ana"}, "cannot use -fr with -es"},
		{"fr then pt", []string{"-fr", "-pt", "ana"}, "cannot use -fr with -pt"},
		{"pt then fr", []string{"-pt", "-fr", "ana"}, "cannot use -fr with -pt"},
		{"fr, es and g", []string{"-fr", "-es", "-g", "Hi", "ana"}, "cannot use -fr with -es"},
		{"fr, pt and g", []string{"-fr", "-pt", "-g", "Hi", "ana"}, "cannot use -fr with -pt"},
		{"fr and es explicitly true", []string{"-fr=true", "-es=true", "ana"}, "cannot use -fr with -es"},
		{"fr and pt explicitly true", []string{"-fr=true", "-pt=true", "ana"}, "cannot use -fr with -pt"},
		{"all three", []string{"-fr", "-es", "-pt", "ana"}, "cannot use -pt with -es"},
		{"all three with g", []string{"-g", "Hi", "-fr", "-es", "-pt", "ana"}, "cannot use -pt with -es"},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, stdout, stderr := run(c.args)
			if code != 2 {
				t.Errorf("Run(%q): exit code %d, want 2", c.args, code)
			}
			if stdout != "" {
				t.Errorf("Run(%q): stdout == %q, want empty", c.args, stdout)
			}
			if !strings.Contains(stderr, c.want) {
				t.Errorf("Run(%q): stderr == %q, want error containing %q", c.args, stderr, c.want)
			}
		})
	}
}

// TestItalianLanguageConflict covers the language pairs that involve -it:
// -it cannot be combined with -es, -pt or -fr, so giving both is refused with
// exit code 2 and no greeting on stdout, even when -g is also given. The error
// names the pair. When several languages are enabled the same errors that
// existed before -it are kept: -fr with -es or -pt, and -es with -pt.
func TestItalianLanguageConflict(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"it then es", []string{"-it", "-es", "ana"}, "cannot use -it with -es"},
		{"es then it", []string{"-es", "-it", "ana"}, "cannot use -it with -es"},
		{"it then pt", []string{"-it", "-pt", "ana"}, "cannot use -it with -pt"},
		{"pt then it", []string{"-pt", "-it", "ana"}, "cannot use -it with -pt"},
		{"it then fr", []string{"-it", "-fr", "ana"}, "cannot use -it with -fr"},
		{"fr then it", []string{"-fr", "-it", "ana"}, "cannot use -it with -fr"},
		{"it, es and g", []string{"-it", "-es", "-g", "Hi", "ana"}, "cannot use -it with -es"},
		{"it, pt and g", []string{"-it", "-pt", "-g", "Hi", "ana"}, "cannot use -it with -pt"},
		{"it, fr and g", []string{"-it", "-fr", "-g", "Hi", "ana"}, "cannot use -it with -fr"},
		{"it and es explicitly true", []string{"-it=true", "-es=true", "ana"}, "cannot use -it with -es"},
		{"it and pt explicitly true", []string{"-it=true", "-pt=true", "ana"}, "cannot use -it with -pt"},
		{"it and fr explicitly true", []string{"-it=true", "-fr=true", "ana"}, "cannot use -it with -fr"},
		{"it, fr and es keeps fr with es", []string{"-it", "-fr", "-es", "ana"}, "cannot use -fr with -es"},
		{"it, fr and pt keeps fr with pt", []string{"-it", "-fr", "-pt", "ana"}, "cannot use -fr with -pt"},
		{"all four", []string{"-it", "-fr", "-es", "-pt", "ana"}, "cannot use -pt with -es"},
		{"all four with g", []string{"-g", "Hi", "-it", "-fr", "-es", "-pt", "ana"}, "cannot use -pt with -es"},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, stdout, stderr := run(c.args)
			if code != 2 {
				t.Errorf("Run(%q): exit code %d, want 2", c.args, code)
			}
			if stdout != "" {
				t.Errorf("Run(%q): stdout == %q, want empty", c.args, stdout)
			}
			if !strings.Contains(stderr, c.want) {
				t.Errorf("Run(%q): stderr == %q, want error containing %q", c.args, stderr, c.want)
			}
		})
	}
}

// TestGermanLanguageConflict covers the language pairs that involve -de:
// -de cannot be combined with -es, -pt, -fr or -it, so giving both is refused
// with exit code 2 and no greeting on stdout, even when -g is also given. The
// error names the pair. When several languages are enabled the same errors
// that existed before -de are kept: -fr with -es or -pt, -es with -pt, and the
// pairs that involve -it.
func TestGermanLanguageConflict(t *testing.T) {
	for _, c := range []struct {
		name string
		args []string
		want string
	}{
		{"de then es", []string{"-de", "-es", "ana"}, "cannot use -de with -es"},
		{"es then de", []string{"-es", "-de", "ana"}, "cannot use -de with -es"},
		{"de then pt", []string{"-de", "-pt", "ana"}, "cannot use -de with -pt"},
		{"pt then de", []string{"-pt", "-de", "ana"}, "cannot use -de with -pt"},
		{"de then fr", []string{"-de", "-fr", "ana"}, "cannot use -de with -fr"},
		{"fr then de", []string{"-fr", "-de", "ana"}, "cannot use -de with -fr"},
		{"de then it", []string{"-de", "-it", "ana"}, "cannot use -de with -it"},
		{"it then de", []string{"-it", "-de", "ana"}, "cannot use -de with -it"},
		{"de, es and g", []string{"-de", "-es", "-g", "Hi", "ana"}, "cannot use -de with -es"},
		{"de, pt and g", []string{"-de", "-pt", "-g", "Hi", "ana"}, "cannot use -de with -pt"},
		{"de, fr and g", []string{"-de", "-fr", "-g", "Hi", "ana"}, "cannot use -de with -fr"},
		{"de, it and g", []string{"-de", "-it", "-g", "Hi", "ana"}, "cannot use -de with -it"},
		{"de and es explicitly true", []string{"-de=true", "-es=true", "ana"}, "cannot use -de with -es"},
		{"de and pt explicitly true", []string{"-de=true", "-pt=true", "ana"}, "cannot use -de with -pt"},
		{"de and fr explicitly true", []string{"-de=true", "-fr=true", "ana"}, "cannot use -de with -fr"},
		{"de and it explicitly true", []string{"-de=true", "-it=true", "ana"}, "cannot use -de with -it"},
		{"de, it and es keeps it with es", []string{"-de", "-it", "-es", "ana"}, "cannot use -it with -es"},
		{"de, fr and es keeps fr with es", []string{"-de", "-fr", "-es", "ana"}, "cannot use -fr with -es"},
		{"de, fr and pt keeps fr with pt", []string{"-de", "-fr", "-pt", "ana"}, "cannot use -fr with -pt"},
		{"all five", []string{"-de", "-it", "-fr", "-es", "-pt", "ana"}, "cannot use -pt with -es"},
		{"all five with g", []string{"-g", "Hi", "-de", "-it", "-fr", "-es", "-pt", "ana"}, "cannot use -pt with -es"},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, stdout, stderr := run(c.args)
			if code != 2 {
				t.Errorf("Run(%q): exit code %d, want 2", c.args, code)
			}
			if stdout != "" {
				t.Errorf("Run(%q): stdout == %q, want empty", c.args, stdout)
			}
			if !strings.Contains(stderr, c.want) {
				t.Errorf("Run(%q): stderr == %q, want error containing %q", c.args, stderr, c.want)
			}
		})
	}
}

// TestAllLanguageConflictPairs covers every pair of language flags in both
// orders, with the exact error and exit code for each pair.
func TestAllLanguageConflictPairs(t *testing.T) {
	for _, c := range []struct {
		name          string
		first, second string
		want          string
	}{
		{name: "spanish portuguese", first: "es", second: "pt", want: "hello: cannot use -pt with -es\n"},
		{name: "spanish french", first: "es", second: "fr", want: "hello: cannot use -fr with -es\n"},
		{name: "portuguese french", first: "pt", second: "fr", want: "hello: cannot use -fr with -pt\n"},
		{name: "spanish italian", first: "es", second: "it", want: "hello: cannot use -it with -es\n"},
		{name: "portuguese italian", first: "pt", second: "it", want: "hello: cannot use -it with -pt\n"},
		{name: "french italian", first: "fr", second: "it", want: "hello: cannot use -it with -fr\n"},
		{name: "spanish german", first: "es", second: "de", want: "hello: cannot use -de with -es\n"},
		{name: "portuguese german", first: "pt", second: "de", want: "hello: cannot use -de with -pt\n"},
		{name: "french german", first: "fr", second: "de", want: "hello: cannot use -de with -fr\n"},
		{name: "italian german", first: "it", second: "de", want: "hello: cannot use -de with -it\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, args := range [][]string{
				{"-" + c.first, "-" + c.second, "ana"},
				{"-" + c.second, "-" + c.first, "ana"},
			} {
				code, stdout, stderr := run(args)
				if code != 2 {
					t.Errorf("Run(%q): exit code %d, want 2", args, code)
				}
				if stdout != "" {
					t.Errorf("Run(%q): stdout == %q, want empty", args, stdout)
				}
				if stderr != c.want {
					t.Errorf("Run(%q): stderr == %q, want %q", args, stderr, c.want)
				}
			}
		})
	}
}
