package kli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// readSlice runs a command with one definition, X, and returns the value it read
func readSlice[T []string | []int64](t *testing.T, env map[string]string, define func(*CommandConfig), args ...string) (T, *harness, error) {
	t.Helper()
	var got T
	h := newHarness(env)
	h.cfg.Command("run").Config(define).Func(func(ctx *CommandContext) (err error) {
		got, err = Get[T](ctx, "X")
		return err
	})
	err := h.run(append([]string{"run"}, args...)...)
	return got, h, err
}

func tags(cc *CommandConfig) { cc.Define("X").StringSlice().Flag("t").Flag("tag") }
func verbatim(cc *CommandConfig) {
	cc.Define("X").StringSlice().Flag("build-arg").Env("ARG").Delimiter("")
}

func TestRepeatedStringSliceFlag(t *testing.T) {
	tests := []struct {
		name   string
		define func(*CommandConfig)
		args   []string
		want   []string
	}{
		{"repeated", tags, []string{"--tag", "a", "--tag", "b"}, []string{"a", "b"}},
		{"repeated and split", tags, []string{"--tag", "a,b", "--tag=c"}, []string{"a", "b", "c"}},
		{"aliases", tags, []string{"-t", "a", "--tag", "b", "-t=c"}, []string{"a", "b", "c"}},
		{"empty values", tags, []string{"--tag", "", "--tag", "a", "--tag="}, []string{"a"}},
		{"only empty values", tags, []string{"--tag", "", "--tag", ""}, []string{}},
		{"same value twice", tags, []string{"--tag", "a", "--tag", "a"}, []string{"a", "a"}},
		{"not split", verbatim, []string{"--build-arg", "A=1,2", "--build-arg=B= x "}, []string{"A=1,2", "B= x "}},
		{"not split, once", verbatim, []string{"--build-arg", "A=1,2"}, []string{"A=1,2"}},
		{"not split, dashed value", verbatim, []string{"--build-arg", "-x", "--build-arg", "--y"}, []string{"-x", "--y"}},
		{"not split, empty values", verbatim, []string{"--build-arg=", "--build-arg", "A="}, []string{"A="}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, h, err := readSlice[[]string](t, nil, tt.define, tt.args...)
			if err != nil {
				t.Fatalf("%v\n%s", err, h.stderr)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRepeatedInt64SliceFlag(t *testing.T) {
	ports := func(cc *CommandConfig) { cc.Define("X").Int64Slice().Flag("p") }

	got, h, err := readSlice[[]int64](t, nil, ports, "-p", "80", "-p", "443,8080")
	if err != nil || !slices.Equal(got, []int64{80, 443, 8080}) {
		t.Errorf("got %v, err %v\n%s", got, err, h.stderr)
	}

	_, h, err = readSlice[[]int64](t, nil, ports, "-p", "80", "-p", "http")
	if ExitCode(err) != ExitUsage || !strings.Contains(h.stderr.String(), "-p []int64 -> invalid int64 in array: http") {
		t.Errorf("err %v\n%s", err, h.stderr)
	}
}

func TestRepeatedFlagOfOtherTypesKeepsTheLast(t *testing.T) {
	h := newHarness(nil)
	var got string
	h.cfg.Command("run").Config(func(cc *CommandConfig) { cc.Define("X").String().Flag("name") }).
		Func(func(ctx *CommandContext) (err error) {
			got, err = Get[string](ctx, "X")
			return err
		})
	if err := h.run("run", "--name", "a", "--name", "b"); err != nil || got != "b" {
		t.Errorf("got %q, err %v", got, err)
	}
}

func TestRepeatedSliceFlagWithoutCommands(t *testing.T) {
	h := newHarness(nil)
	h.cfg.Define("X").StringSlice().Flag("tag")
	if err := h.run("--tag", "a", "--tag", "b"); err != nil {
		t.Fatalf("%v\n%s", err, h.stderr)
	}
	if got, _ := h.cfg.values["X"].([]string); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("got %q", got)
	}
}

func TestSliceSources(t *testing.T) {
	file := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(file, []byte(`{"X": ["a,b", " c "]}`), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name      string
		delimiter string
		env       string
		args      []string
		want      []string
	}{
		{name: "file", delimiter: ",", want: []string{"a", "b", "c"}},
		{name: "file not split", delimiter: "", want: []string{"a,b", " c "}},
		{name: "env not split", delimiter: "", env: "d,e", want: []string{"d,e"}},
		{name: "env split", delimiter: ",", env: "d,e", want: []string{"d", "e"}},
		{name: "flags replace the rest", delimiter: ",", env: "d", args: []string{"--tag", "f", "--tag", "g"}, want: []string{"f", "g"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			h := newHarness(map[string]string{"TAGS": tt.env})
			if err := h.cfg.LoadFile(file); err != nil {
				t.Fatal(err)
			}
			h.cfg.Command("run").Config(func(cc *CommandConfig) {
				cc.Define("X").StringSlice().Flag("tag").Env("TAGS").Default([]string{"z"}).Delimiter(tt.delimiter)
			}).Func(func(ctx *CommandContext) (err error) {
				got, err = Get[[]string](ctx, "X")
				return err
			})
			if err := h.run(append([]string{"run"}, tt.args...)...); err != nil {
				t.Fatalf("%v\n%s", err, h.stderr)
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestRepeatedSliceFlagValidations(t *testing.T) {
	limited := func(cc *CommandConfig) { cc.Define("X").StringSlice().Flag("tag").Required().MaxItems(2) }

	if got, h, err := readSlice[[]string](t, nil, limited, "--tag", "a", "--tag", "b"); err != nil || len(got) != 2 {
		t.Errorf("got %q, err %v\n%s", got, err, h.stderr)
	}
	for _, args := range [][]string{
		{"--tag", "a", "--tag", "b", "--tag", "c"}, // too many in total
		{},            // required
		{"--tag", ""}, // required
	} {
		if _, _, err := readSlice[[]string](t, nil, limited, args...); ExitCode(err) != ExitUsage {
			t.Errorf("%q: code %d, err %v", args, ExitCode(err), err)
		}
	}
}

func TestRepeatedSecretSliceFlag(t *testing.T) {
	h := newHarness(nil)
	var got string
	h.cfg.Command("run").Config(func(cc *CommandConfig) {
		cc.Define("X").StringSlice().Flag("key").Secret()
	}).Func(func(ctx *CommandContext) error {
		got = ctx.CommandConfig.GetSecret("X").String()
		return nil
	})
	if err := h.run("run", "--key", "a", "--key", "b"); err != nil {
		t.Fatalf("%v\n%s", err, h.stderr)
	}
	if got != "[a b]" {
		t.Errorf("got %q", got)
	}
}
