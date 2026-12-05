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

Every distinct name given is greeted, one line each, in the order given (or in
alphabetical order with `-s`). With no name, it greets the world as before.
The flags apply to every name.

```console
$ go run . -u ann bob
HELLO, ANN!
HELLO, BOB!
```

A repeated name is greeted once, keeping the first occurrence's position:
`hello ada ada` prints a single line. Names are compared exactly, so `Ada` and
`ada` are different names. Repeats are removed before `-max`, so a repeated name
does not use up one of its slots: `hello -max 2 ada ada bob` greets `ada` and
`bob`.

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

## Flags

### `-n`

Print the greeting `count` times. The default is 1, and the count applies
to every name.

```console
$ go run . -n 2 ann
Hello, ann!
Hello, ann!
```

A count below 1, or one that is not a number, is an error.

### `-max`

Greet at most `count` names, in the order given. By default, all names
are greeted.

```console
$ go run . -max 2 ann bob cat
Hello, ann!
Hello, bob!
```

`-max 0` greets no names. A negative count is an error. Repeated names are
removed first (see [Names](#names)), so a repeated name does not use up a slot.

### `-r`

Greet in reverse: the greeting and the name are each reversed.

```console
$ go run . -r Drive
olleH, evirD!
```

### `-s`

Greet the names in alphabetical order instead of the order given. The sorting
applies after `-max`, so `-max` still selects the first names given and `-s`
orders the names that are greeted.

```console
$ go run . -s cat ann bob
Hello, ann!
Hello, bob!
Hello, cat!
```

### `-u`

Greet in upper case: the greeting and the name are each upper-cased.

```console
$ go run . -u Drive
HELLO, DRIVE!
```

### `-json`

Print the greetings as JSON instead of lines. The output is a JSON array with
one object per greeting, each object carrying the `greeting` and the `name`.
A single greeting is still printed as an array, and `-max 0` prints an empty
one, so the whole output is always valid JSON.

```console
$ go run . -json Drive
[{"greeting":"Hello","name":"Drive"}]
```

The other flags apply as before. `-r` and `-u` transform the `greeting` and
`name` values, `-n` repeats the object, `-max` limits the names, and `-s`
orders them.

An empty name is still refused: `hello -json ''` writes the error to standard
error and nothing to standard output.

```console
$ go run . -json -u ann bob
[{"greeting":"HELLO","name":"ANN"},{"greeting":"HELLO","name":"BOB"}]
```
