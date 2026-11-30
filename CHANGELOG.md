# Changelog

## v0.4.0

### Added

- Slice flags can be repeated, collecting every value: `--tag a --tag b` gives `["a", "b"]`.
- `Delimiter("")` keeps each slice value as given, without splitting or trimming, for flags like `docker build --build-arg`.

### Fixed

- Secrets are no longer printed. Help showed a secret's default, and errors quoted a rejected secret value. Such errors now read `invalid value (not shown: secret)`.
- `Default("7d")` works for durations, as `7d` does from a flag or variable.
- The README said global flags go before the command word. They go after it.
- Numbers in JSON files are read as written. From 1000000 on, `Int64` and `Int64Slice` values were rejected and `String` values read as `1e+06`; integers beyond 2^53 lost precision.

### Changed

- A repeated slice flag, or two of its aliases, no longer keeps only the last value.
- `Delimiter("")` used to split values into single characters.
- A very large or very small number in a configuration file, read as a `String`, is written in full: `0.0000001` instead of `1e-07`.

## v0.3.7

### Fixed

- Unknown commands and unknown arguments are printed to stderr, with the help command to run. Before, `Execute` only returned them, so a program that didn't print the error exited in silence. So is a command with no implementation.

### Changed

- `IsReported` is true for those errors. A program that prints every error without checking it shows them twice.
- The `cli-tool` and `web-server` examples print their commands' errors and exit with `ExitCode`.

## v0.3.6

### Added

- `AllowArgs()` on commands and subcommands accepts arguments left after the flags. `Config.AllowArgs()` does the same for a program without commands.
- An `examples/read` program that takes a file path as an argument.

### Changed

- **Breaking**: arguments left after the flags are a usage error, `unknown argument: "x"`, with exit code 2. Before, the command ran, ignoring any flags that followed. Add `AllowArgs()` to commands that read `Positional()`. A boolean written with a space, `--force false`, now fails: write `--force=false`.

### Fixed

- A program without commands reports unknown flags and other flag errors instead of ignoring them.

## v0.3.5

### Added

- `CustomHelp(text)` on commands and subcommands replaces their generated help page. Configuration errors are still reported with the generated page.
- `Config` has `ShortHelp`, `LongHelp` and `CustomHelp` for the general help.

### Changed

- A command's help shows its `LongHelp`, else its `ShortHelp`. Before, it showed both. Command lists are unchanged.

## v0.3.4

### Changed

- **Breaking**: `Get` returns the zero value, without an error, for an optional value that no flag, environment variable, file or default provides: `""`, `false`, `0`, `0s` or an empty slice. Before, it failed with a type mismatch, and `MustGet` panicked. Code that read that error as "not given" must use `Has`.
- `Get` never returns a `nil` slice: a list with no entries is `[]string{}` or `[]int64{}`, also when it comes from a `nil` default, so it encodes to JSON as `[]`.
- A missing required value read with `Get` (while help is being shown) reports `not provided` instead of a type mismatch.
- `OneOf` and the other validations are unchanged: they run only on values that are given, defaults included, so an optional `OneOf` value needs no default.

## v0.3.3

### Changed

- Booleans from flags, environment variables, files and defaults all accept the same values, in any letter case: `true`, `1`, `yes` and `false`, `0`, `no`. `yes` and `no` are now accepted from flags, environment variables and files.
- **Breaking**: `t` and `f` are no longer accepted, nor are `on`, `off`, `enabled`, `disabled` or numbers other than `1` and `0` as defaults.

### Fixed

- An invalid boolean reads `invalid bool: <value> (use true/1/yes or false/0/no)`.
- An invalid boolean flag such as `--dry-run=maybe` is reported under that flag with the same message, instead of under `unknown_flag`.

## v0.3.2

### Added

- `Flag` can be called several times to give one value several names (`Flag("f").Flag("file")`). If several are passed, the last one wins.

### Changed

- `-h`, `--h`, `-help` and `--help` all show help, as do `-full-help` and `--full-help` for full help. Before, `-help` and `--h` were reported as errors.
- Help flags work in any position before `--`, not only last. `app help <command> <subcommand>` shows the subcommand's help.
- **Breaking**: `h` and `help` cannot be used as flag names; `Execute` fails with exit code 1 if any definition uses one.
- The error for a missing required value reads `not provided` instead of `Not provided`.
- Using one flag name on two values makes `Execute` fail with exit code 1, naming both, instead of panicking.
- Flag errors no longer cut hyphenated names (`--dry-run` was reported as `--dry`).
- Help and errors list all of a value's flags on one line (`-f --file string`). Single-character flags are shown with one dash, including when they are the only flag.

## v0.3.1

Help templates fix, added a newline to don't break the shell prompt.


## v0.3.0

Same release as v0.2.1; the tag was created without changes. The repository has change from `github.com/fernandezvara/cli` to `github.com/fernandezvara/kli`.

## v0.2.1

### Changed

- Command and subcommand lists show each command's `ShortHelp` (else the first line of its `LongHelp`); a command's own help shows its `ShortHelp` followed by its `LongHelp`.
- A command that declares no flags now rejects unknown flags (usage error, code 2) and exposes its leftover arguments through `Positional()`; global flags are still accepted.
- `app --help` and `app help` list the commands when the app has a default command next to other commands (a config-only app still shows the default command's help).
- Unknown-command errors omit "Did you mean" when nothing is close, and never suggest the default (unnamed) command.
- Help no longer shows `(default: )` for optional string flags with an empty default.

## v0.2.0

Made for programs that must control their exit code and be tested in-process.

### Added

- `kli.Exit(code, err)`, `kli.ExitCode(err)`, `kli.IsReported(err)` and `ExitOK`/`ExitFailure`/`ExitUsage`.
- `Config.SetEnv`, `Config.SetIO` and `Config.SetName`; `CommandContext.Getenv`, `Stdin`, `Stdout`, `Stderr`.
- `CommandContext.Positional()`: the arguments left after a command's flags.
- `help` as a word (`app help`, `app help <command>`, `app <command> help`).
- Real boolean flags: `--flag` and `--flag=false`.

### Changed

- **`Execute` never calls `os.Exit`.** Usage errors (unknown command or flag, missing or invalid flag value) return exit code 2 instead of exiting with 1; command errors are 1. `CommandResult.Handle` was removed.
- **Boolean flags no longer take the next argument**: `--verbose false` is now `--verbose` plus a leftover argument; write `--verbose=false`.
- Usage lines name the program and the full command: `Usage: app user list [options]`.
- A word after a group command that is not one of its subcommands is a usage error instead of showing help.
- Help is written to the configured stdout (default `os.Stdout`), errors to the configured stderr.

### Fixed

- README: subcommands are declared with `SubCommand`, not `Config(... cc.Command ...)`.
