# kli Read Example

A command that takes an argument besides its flags, using `AllowArgs()` and `ctx.Positional()`.

## Usage

```bash
cd examples/read
go run . read main.go            # print a file
go run . read --number main.go   # number the lines (or -n)
go run . read --help
```

- Flags go before the file: everything from the first non-flag argument on is an argument, so `read main.go -n` fails with the usage message.
- `AllowArgs()` accepts any number of arguments. The command checks that it got exactly one.
- The generated help doesn't know about arguments, so `ShortHelp` describes them.
