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

Every name given is greeted, one line each, in the order given (or in
alphabetical order with `-s`). With no name, it greets the world as before.
The flags apply to every name.

```console
$ go run . -u ann bob
HELLO, ANN!
HELLO, BOB!
```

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

`-max 0` greets no names. A negative count is an error.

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

Print the greetings as JSON instead of plain lines: a single JSON array with
one object per greeting line, each carrying the greeting and the name. The
other flags apply: `-g`, `-r` and `-u` change the greeting and the name, `-n`
repeats the object, `-max` limits how many names are greeted, and `-s` orders
them.

```console
$ go run . -json -u ann bob
[{"greeting":"HELLO","name":"ANN"},{"greeting":"HELLO","name":"BOB"}]
```

With `-max 0`, no names are greeted and the output is the empty array `[]`.
