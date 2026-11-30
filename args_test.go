package kli

import (
	"slices"
	"strings"
	"testing"
)

func TestArgumentsAreRejectedByDefault(t *testing.T) {
	lines := []string{
		"plain stray",
		"flags stray",
		"flags stray --name a",
		"flags stray --bogus",
		"flags --name a stray",
		"flags -- stray",
		"need stray --name a",
		"group stray",
		"group sub stray",
		"--name a stray",
	}
	for _, line := range lines {
		t.Run(line, func(t *testing.T) {
			h := newHarness(nil)
			ran := false
			run := func(*CommandContext) error { ran = true; return nil }
			optional := func(cc *CommandConfig) { cc.Define("NAME").String().Flag("name") }
			h.cfg.Command("").Func(run).Config(optional)
			h.cfg.Command("plain").Func(run)
			h.cfg.Command("flags").Func(run).Config(optional)
			h.cfg.Command("need").Func(run).Config(func(cc *CommandConfig) {
				cc.Define("NAME").String().Flag("name").Required()
			})
			// A subcommand doesn't inherit AllowArgs, and a group doesn't get
			// it from its subcommand.
			h.cfg.Command("group").Func(run).SubCommand("sub").Func(run)

			err := h.run(strings.Fields(line)...)
			if ran {
				t.Error("the command ran")
			}
			if ExitCode(err) != ExitUsage || !IsReported(err) || err.Error() != `unknown argument: "stray"` {
				t.Errorf("code %d reported %v err %v\n%s", ExitCode(err), IsReported(err), err, h.stderr)
			}
		})
	}
}

func TestAllowArgs(t *testing.T) {
	var positional []string
	run := func(ctx *CommandContext) error { positional = ctx.Positional(); return nil }
	optional := func(cc *CommandConfig) { cc.Define("NAME").String().Flag("name") }

	h := newHarness(nil)
	h.cfg.Command("plain").Func(run).AllowArgs()
	h.cfg.Command("flags").AllowArgs().Func(run).Config(optional)
	h.cfg.Command("inside").Func(run).Config(func(cc *CommandConfig) {
		optional(cc)
		cc.AllowArgs()
	})
	h.cfg.Command("group").SubCommand("sub").Func(run).AllowArgs()

	for line, want := range map[string][]string{
		"plain a b":          {"a", "b"},
		"flags --name x a b": {"a", "b"},
		"flags a --name x":   {"a", "--name", "x"},
		"flags -- --bogus":   {"--bogus"},
		"inside a":           {"a"},
		"group sub a":        {"a"},
		"flags --name x":     {},
		"plain":              {},
	} {
		positional = nil
		if err := h.run(strings.Fields(line)...); err != nil {
			t.Errorf("%s: %v\n%s", line, err, h.stderr)
		}
		if !slices.Equal(positional, want) {
			t.Errorf("%s: positional = %q, want %q", line, positional, want)
		}
	}

	if err := h.run("flags", "--bogus"); ExitCode(err) != ExitUsage {
		t.Errorf("AllowArgs must not allow unknown flags: %v", err)
	}
}

func TestArgumentsWithoutCommands(t *testing.T) {
	setup := func(allow bool) *harness {
		h := newHarness(nil)
		h.cfg.Define("NAME").String().Flag("name")
		h.cfg.Define("DRY").Bool().Flag("dry")
		if allow {
			h.cfg.AllowArgs()
		}
		return h
	}

	for _, allow := range []bool{false, true} {
		for _, line := range []string{"--bogus", "--name", "--dry=maybe", "--name a --bogus"} {
			h := setup(allow)
			err := h.run(strings.Fields(line)...)
			if ExitCode(err) != ExitUsage || !IsReported(err) || !strings.Contains(h.stderr.String(), "->") {
				t.Errorf("allow %v, %s: code %d err %v stderr %q", allow, line, ExitCode(err), err, h.stderr)
			}
		}
		for _, line := range []string{"", "--name a --dry", "--help", "-h", "help", "--full-help"} {
			h := setup(allow)
			if err := h.run(strings.Fields(line)...); err != nil {
				t.Errorf("allow %v, %q: %v\n%s", allow, line, err, h.stderr)
			}
		}
	}

	for _, line := range []string{"stray", "stray --bogus", "--name a stray", "-- stray"} {
		err := setup(false).run(strings.Fields(line)...)
		if ExitCode(err) != ExitUsage || !strings.Contains(err.Error(), "unknown argument") {
			t.Errorf("%s: %v", line, err)
		}
		if err := setup(true).run(strings.Fields(line)...); err != nil {
			t.Errorf("%s with AllowArgs: %v", line, err)
		}
	}
}

func TestWrongCommandLinesAreExplained(t *testing.T) {
	run := func(*CommandContext) error { return nil }
	withCommands := func(h *harness) {
		h.cfg.Command("status").Func(run)
		user := h.cfg.Command("user")
		user.SubCommand("list").Func(run)
		h.cfg.Command("broken")
	}
	defaultOnly := func(h *harness) { h.cfg.Command("").Func(run) }
	noCommands := func(h *harness) { h.cfg.Define("NAME").String().Flag("name") }

	tests := []struct {
		line  string
		setup func(*harness)
		code  int
		want  string // everything printed to stderr
	}{
		{"stauts", withCommands, ExitUsage,
			"Error: unknown command: \"stauts\"\nDid you mean: status?\nRun 'app --help' for usage.\n"},
		{"status stray", withCommands, ExitUsage,
			"Error: unknown argument: \"stray\"\nRun 'app status --help' for usage.\n"},
		{"user list stray", withCommands, ExitUsage,
			"Error: unknown argument: \"stray\"\nRun 'app user list --help' for usage.\n"},
		{"user typo", withCommands, ExitUsage,
			"Error: unknown command \"typo\" for \"user\"\nRun 'app user --help' for usage.\n"},
		{"broken", withCommands, ExitFailure,
			"Error: command 'broken' has no implementation\n"},
		{"--name a stray", noCommands, ExitUsage, "Error: unknown argument: \"stray\"\n"},
		{"-- stray", defaultOnly, ExitUsage,
			"Error: unknown argument: \"stray\"\nRun 'app --help' for usage.\n"},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			h := newHarness(nil)
			tt.setup(h)
			err := h.run(strings.Fields(tt.line)...)
			if ExitCode(err) != tt.code || !IsReported(err) {
				t.Errorf("code %d reported %v err %v", ExitCode(err), IsReported(err), err)
			}
			if got := h.stderr.String(); got != tt.want {
				t.Errorf("stderr = %q, want %q", got, tt.want)
			}
		})
	}
}
