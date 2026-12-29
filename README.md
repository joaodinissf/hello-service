# hello-service

A small Go program for trying out coding agents end to end: they clone it,
change it in a sandboxed box, and the change comes back as a pull request.
Its issues are the tickets.

The code is the `hello` module of [golang/example](https://github.com/golang/example)
at 7f05d21, under its BSD licence (see LICENSE and PATENTS).

```bash
cd hello && go vet ./... && go test ./...
```

## Names

Every distinct name given is greeted, one line each, in the order given. With
no name, it greets the world as before. The flags apply to every name.

```console
$ go run . -u ann bob
HELLO, ANN!
HELLO, BOB!
```

A repeated name is greeted once, keeping the first occurrence's position:
`hello ada ada` prints a single line. Names are compared exactly, so `Ada` and
`ada` are different names.

Handles and channel names are names too: a name that starts with `@` or `#` is
greeted as given, with nothing added and nothing special done.

```console
$ go run . @joaodinissf
Hello, @joaodinissf!
$ go run . '#1'
Hello, #1!
```

A `#` starts a comment in most shells, so a name like `#1` has to reach hello
quoted, as shown above.

An empty name is still an error.

## Names from a file

`-f file` adds every name in `file`, one per line, to the names given as
arguments. The names are greeted exactly as names given as arguments are, and
every other flag applies. Names given as arguments are greeted before names
read from the file; a repeated name is still greeted once.

```console
$ printf 'ann\nbob\n' > names.txt
$ go run . -f names.txt
Hello, ann!
Hello, bob!
```

`-f -` reads the names from standard input instead of a file, so a list from
another program can be piped in:

```console
$ printf 'ann\nbob\n' | go run . -f -
Hello, ann!
Hello, bob!
```

A file that cannot be read is an error. A blank line is an empty name, and an
empty name is an error. If the file has no names and no names are given on the
command line, hello greets the world, just as it does when no names are given
at all.

## Flags

| Flag | What it does | Default | Example |
| --- | --- | --- | --- |
| `-g greeting` | Greet with `greeting` instead of `Hello`. An empty greeting is an error. | `Hello` | `go run . -g Hi ann` prints `Hi, ann!` |
| `-es` | Greet in Spanish: `Hola` instead of `Hello`. If `-g` is also given, `-g` wins. Cannot be combined with `-pt`, `-fr`, `-it` or `-de`. | off | `go run . -es ana` prints `Hola, ana!`; `go run . -es -g Hi ana` prints `Hi, ana!` |
| `-pt` | Greet in Portuguese: `Olá` instead of `Hello`. If `-g` is also given, `-g` wins. Cannot be combined with `-es`, `-fr`, `-it` or `-de`: giving `-pt` with `-es` prints `hello: cannot use -pt with -es`, and with `-fr` prints `hello: cannot use -fr with -pt`; either exits 2, even if `-g` is also given. | off | `go run . -pt ana` prints `Olá, ana!`; `go run . -pt -g Hi ana` prints `Hi, ana!` |
| `-fr` | Greet in French: `Bonjour` instead of `Hello`. If `-g` is also given, `-g` wins. Cannot be combined with `-es`, `-pt`, `-it` or `-de`: giving `-fr` with `-es` prints `hello: cannot use -fr with -es`, and with `-pt` prints `hello: cannot use -fr with -pt`; either exits 2, even if `-g` is also given. | off | `go run . -fr ana` prints `Bonjour, ana!`; `go run . -fr -g Hi ana` prints `Hi, ana!` |
| `-it` | Greet in Italian: `Ciao` instead of `Hello`. If `-g` is also given, `-g` wins. Cannot be combined with `-es`, `-pt`, `-fr` or `-de`: giving `-it` with `-es` prints `hello: cannot use -it with -es`, with `-pt` prints `hello: cannot use -it with -pt`, and with `-fr` prints `hello: cannot use -it with -fr`; each exits 2, even if `-g` is also given. | off | `go run . -it ana` prints `Ciao, ana!`; `go run . -it -g Hi ana` prints `Hi, ana!` |
| `-de` | Greet in German: `Hallo` instead of `Hello`. If `-g` is also given, `-g` wins. Cannot be combined with `-es`, `-pt`, `-fr` or `-it`: giving `-de` with `-es` prints `hello: cannot use -de with -es`, with `-pt` prints `hello: cannot use -de with -pt`, with `-fr` prints `hello: cannot use -de with -fr`, and with `-it` prints `hello: cannot use -de with -it`; each exits 2, even if `-g` is also given. | off | `go run . -de ana` prints `Hallo, ana!`; `go run . -de -g Hi ana` prints `Hi, ana!` |
| `-n count` | Print the greeting `count` times, for every name. A count below 1, or one that is not a number, is an error. | `1` | `go run . -n 2 ann` prints `Hello, ann!` twice |
| `-max count` | Greet at most `count` names. Names are taken in the order given, or in alphabetical order with `-s`; repeats are removed first, so a repeated name does not use up a slot. `-max 0` greets none; a negative count is an error. | all names | `go run . -max 2 ann bob cat` prints `Hello, ann!` and `Hello, bob!` |
| `-r` | Reverse the greeting and the name. | off | `go run . -r Drive` prints `olleH, evirD!` |
| `-s` | Greet the names in alphabetical order instead of the order given. Applied before `-max`, so `-max` keeps the first names alphabetically. | off | `go run . -s cat ann bob` prints `Hello, ann!`, `Hello, bob!`, `Hello, cat!`; `go run . -s -max 2 cat ann bob` prints `Hello, ann!`, `Hello, bob!` |
| `-u` | Upper-case the greeting and the name. | off | `go run . -u Drive` prints `HELLO, DRIVE!` |
| `-c` | Print each greeting line in green. hello writes the ANSI colour codes itself, so no colour library is used and `go.mod` lists no dependencies. Not applied to `-json` output, which stays plain. | off | `go run . -c Drive` prints `Hello, Drive!` in green |
| `-json` | Print the greetings as a JSON array of objects with `greeting` and `name`, instead of lines. A single greeting is still an array, and `-max 0` prints `[]`, so the output is always valid JSON. The other flags apply as before. | off | `go run . -json Drive` prints `[{"greeting":"Hello","name":"Drive"}]` |
| `-f file` | Read names from `file`, one per line, and greet them after any names given as arguments. `-f -` reads them from standard input. A file that cannot be read is an error. | none | `go run . -f names.txt` greets every name in `names.txt` |
| `-x names` | Leave out the names in the comma-separated list. Names are compared exactly, as repeats are, and left out before `-max` counts them. If every name is left out, nothing is greeted rather than the world. An empty name in the list, including an empty `-x` value, is an error. | none | `go run . -x bob ann bob cy` prints `Hello, ann!` and `Hello, cy!` |
