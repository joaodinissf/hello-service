# hello-service

A small Go program for trying out coding agents end to end: they clone it,
change it in a sandboxed box, and the change comes back as a pull request.
Its issues are the tickets.

The code is the `hello` module of [golang/example](https://github.com/golang/example)
at 7f05d21, under its BSD licence (see LICENSE and PATENTS).

```bash
cd hello && go vet ./... && go test ./...
```

By default `hello` greets the world. Given one or more names, it greets
every name, one line each, in the order given; the flags apply to every name.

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

### Several names

Each name is greeted on its own line, in order, with the flags applied to
each.

```console
$ go run . -u ann bob
HELLO, ANN!
HELLO, BOB!
```
