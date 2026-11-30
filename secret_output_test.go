package kli

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// A secret value must not appear in help or errors, wherever it comes from
func TestSecretsAreNotPrinted(t *testing.T) {
	const value = "hunter2secret"

	for _, tt := range []struct {
		name   string
		define func(*DefinitionBuilder)
		env    string
		args   []string
		fails  bool
	}{
		{name: "default in help", define: func(b *DefinitionBuilder) { b.Default(value) }, args: []string{"--help"}},
		{name: "default in an error", define: func(b *DefinitionBuilder) { b.Default(value).OneOf("a") }, fails: true},
		{name: "unconvertible default", define: func(b *DefinitionBuilder) { b.Default(value).Int64() }, fails: true},
		{name: "validation", define: func(b *DefinitionBuilder) { b.OneOf("a") }, env: value, fails: true},
		{name: "custom validation", define: func(b *DefinitionBuilder) {
			b.Custom("check", func(v any) error { return fmt.Errorf("bad %v", v) })
		}, args: []string{"--key", value}, fails: true},
		{name: "parsing", define: func(b *DefinitionBuilder) { b.Int64() }, args: []string{"--key", value}, fails: true},
		{name: "slice parsing", define: func(b *DefinitionBuilder) { b.Int64Slice() }, args: []string{"--key", "1", "--key", value}, fails: true},
		{name: "bool flag", define: func(b *DefinitionBuilder) { b.Bool() }, args: []string{"--key=" + value}, fails: true},
		{name: "bool variable", define: func(b *DefinitionBuilder) { b.Bool() }, env: value, fails: true},
		{name: "duration", define: func(b *DefinitionBuilder) { b.Duration() }, env: value, fails: true},
	} {
		for _, global := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, global %v", tt.name, global), func(t *testing.T) {
				h := newHarness(map[string]string{"KEY": tt.env})
				define := func(b *DefinitionBuilder) { tt.define(b.Flag("key").Env("KEY").Secret()) }
				var args []string
				if global { // a program without commands
					define(h.cfg.Define("KEY"))
				} else {
					h.cfg.Command("run").Func(func(*CommandContext) error { return nil }).
						Config(func(cc *CommandConfig) { define(cc.Define("KEY")) })
					args = []string{"run"}
				}

				err := h.run(append(args, tt.args...)...)
				output := h.stdout.String() + h.stderr.String()
				if err != nil {
					output += err.Error()
				}
				if strings.Contains(output, value) {
					t.Errorf("the secret was printed:\n%s", output)
				}
				if tt.fails && (ExitCode(err) != ExitUsage || !strings.Contains(output, "--key")) {
					t.Errorf("expected a usage error naming the flag: %v\n%s", err, output)
				}
				if tt.fails && !strings.Contains(output, "not shown: secret") {
					t.Errorf("the error must say why it has no detail:\n%s", output)
				}
			})
		}
	}
}

func TestMissingSecretIsReportedAsSuch(t *testing.T) {
	h := newHarness(nil)
	h.cfg.Command("run").Func(func(*CommandContext) error { return nil }).Config(func(cc *CommandConfig) {
		cc.Define("KEY").Flag("key").Secret().Required()
	})
	if err := h.run("run"); ExitCode(err) != ExitUsage || !strings.Contains(h.stderr.String(), "not provided") {
		t.Errorf("err %v\n%s", err, h.stderr)
	}
}

func TestDayDurations(t *testing.T) {
	h := newHarness(map[string]string{"B": "2d"})
	var a, b, c time.Duration
	h.cfg.Command("run").Config(func(cc *CommandConfig) {
		cc.Define("A").Duration().Default("7d")
		cc.Define("B").Duration().Env("B")
		cc.Define("C").Default("1d").Duration() // converted when read
	}).Func(func(ctx *CommandContext) error {
		a, b, c = MustGet[time.Duration](ctx, "A"), MustGet[time.Duration](ctx, "B"), MustGet[time.Duration](ctx, "C")
		return nil
	})
	if err := h.run("run"); err != nil {
		t.Fatalf("%v\n%s", err, h.stderr)
	}
	if a != 168*time.Hour || b != 48*time.Hour || c != 24*time.Hour {
		t.Errorf("got %v %v %v", a, b, c)
	}
}

// What the README says about global flags
func TestGlobalFlagPosition(t *testing.T) {
	h := newHarness(nil)
	h.cfg.Define("verbose").Bool().Flag("verbose")
	var verbose bool
	run := func(ctx *CommandContext) (err error) {
		verbose, err = Get[bool](ctx, "verbose")
		return err
	}
	own := func(cc *CommandConfig) { cc.Define("name").Flag("name") }
	h.cfg.Command("plain").Func(run)
	h.cfg.Command("own").Func(run).Config(own)
	h.cfg.Define("late").Bool().Flag("late")

	for line, ok := range map[string]bool{
		"plain --verbose":        true,
		"own --verbose":          true,
		"own --name a --verbose": true,
		"--verbose plain":        false,
		"plain --late":           true,
		"own --late":             false, // defined after the command's Config
	} {
		verbose = false
		err := h.run(strings.Fields(line)...)
		if (err == nil) != ok || (ok && strings.Contains(line, "--verbose") && !verbose) {
			t.Errorf("%s: verbose %v, err %v", line, verbose, err)
		}
	}
}
