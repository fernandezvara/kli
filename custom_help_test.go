package kli

import (
	"strings"
	"testing"
)

// helpOf runs a program and returns what it printed to stdout
func helpOf(t *testing.T, setup func(*Config), args ...string) string {
	t.Helper()
	h := newHarness(nil)
	setup(h.cfg)
	if err := h.run(args...); err != nil {
		t.Fatalf("%v: unexpected error: %v\n%s", args, err, h.stderr.String())
	}
	return h.stdout.String()
}

func TestCustomHelpReplacesCommandHelp(t *testing.T) {
	setup := func(cfg *Config) {
		run := func(*CommandContext) error { return nil }
		cfg.Command("deploy").Func(run).ShortHelp("short").LongHelp("long").
			CustomHelp("deploy custom").
			Config(func(cc *CommandConfig) { cc.Define("ENV").String().Flag("env") })
		user := cfg.Command("user").CustomHelp("user custom\n\n")
		user.SubCommand("list").Func(run).CustomHelp("list custom")
	}

	tests := map[string][]string{
		"deploy custom\n": {"deploy --help", "deploy help", "deploy -h", "deploy -help", "deploy --full-help", "help deploy", "--help deploy"},
		"user custom\n":   {"user", "user --help", "user help", "help user"},
		"list custom\n":   {"user list --help", "user list help", "help user list", "user -h list"},
	}
	for want, lines := range tests {
		for _, line := range lines {
			if got := helpOf(t, setup, strings.Fields(line)...); got != want {
				t.Errorf("%q printed %q, want %q", line, got, want)
			}
		}
	}
}

func TestCustomHelpReplacesGeneralHelp(t *testing.T) {
	setup := func(cfg *Config) {
		cfg.ShortHelp("short").LongHelp("long").CustomHelp("app custom")
		cfg.Command("deploy").Func(func(*CommandContext) error { return nil })
	}
	for _, args := range [][]string{{}, {"help"}, {"--help"}, {"-h"}, {"--full-help"}} {
		if got := helpOf(t, setup, args...); got != "app custom\n" {
			t.Errorf("%v printed %q", args, got)
		}
	}
	if got := helpOf(t, setup, "deploy", "--help"); !strings.Contains(got, "Usage: app deploy") {
		t.Errorf("a command without custom help lost its generated page: %q", got)
	}
}

func TestHelpDescriptionPrecedence(t *testing.T) {
	run := func(*CommandContext) error { return nil }
	tests := []struct {
		name  string
		setup func(*Config)
		args  []string
		want  string
		not   string
	}{
		{"general long", func(c *Config) {
			c.ShortHelp("app short").LongHelp("app long")
			c.Command("x").Func(run)
		}, []string{"help"}, "app long", "app short"},
		{"general short", func(c *Config) {
			c.ShortHelp("app short")
			c.Command("x").Func(run)
		}, []string{"help"}, "app short", ""},
		{"command long", func(c *Config) {
			c.Command("x").Func(run).ShortHelp("cmd short").LongHelp("cmd long")
		}, []string{"x", "--help"}, "cmd long", "cmd short"},
		{"command short", func(c *Config) {
			c.Command("x").Func(run).ShortHelp("cmd short")
		}, []string{"x", "--help"}, "cmd short", ""},
		{"only command, app custom", func(c *Config) {
			c.CustomHelp("app custom")
			c.Command("").Func(run).CustomHelp("cmd custom")
		}, []string{"--help"}, "app custom", "cmd custom"},
		{"only command, its custom", func(c *Config) {
			c.LongHelp("app long")
			c.Command("").Func(run).CustomHelp("cmd custom")
		}, []string{"--help"}, "cmd custom", "app long"},
		{"only command, its description", func(c *Config) {
			c.LongHelp("app long")
			c.Command("").Func(run).ShortHelp("cmd short")
		}, []string{"--help"}, "cmd short", "app long"},
		{"only command, app description", func(c *Config) {
			c.LongHelp("app long")
			c.Command("").Func(run)
		}, []string{"--help"}, "app long", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := helpOf(t, tt.setup, tt.args...)
			if !strings.Contains(got, tt.want) {
				t.Errorf("missing %q in:\n%s", tt.want, got)
			}
			if tt.not != "" && strings.Contains(got, tt.not) {
				t.Errorf("unexpected %q in:\n%s", tt.not, got)
			}
		})
	}
}

func TestCustomHelpDoesNotHideErrors(t *testing.T) {
	h := newHarness(nil)
	h.cfg.CustomHelp("app custom")
	h.cfg.Command("x").Func(func(*CommandContext) error { return nil }).CustomHelp("cmd custom").
		Config(func(cc *CommandConfig) { cc.Define("ENV").String().Flag("env").Required() })

	if err := h.run("x"); ExitCode(err) != ExitUsage {
		t.Fatalf("exit code %d, want %d", ExitCode(err), ExitUsage)
	}
	if out := h.stderr.String(); !strings.Contains(out, "--env string") || strings.Contains(out, "custom") {
		t.Errorf("unexpected output:\n%s", out)
	}
}
