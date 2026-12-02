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

With no name, hello greets the world. With one or more names, hello greets
each name, one per line, in the order given.

```console
$ go run . ann bob
Hello, ann!
Hello, bob!
```

The flags apply to every name.

```console
$ go run . -u ann bob
HELLO, ANN!
HELLO, BOB!
```

An empty name is an error, even among other names.

## Flags

### `-r`

Greet in reverse: the greeting and the name are each reversed.

```console
$ go run . -r Drive
olleH, evirD!
```

### `-u`

Greet in upper case: the greeting and the name are each upper-cased.

```console
$ go run . -u Drive
HELLO, DRIVE!
```
