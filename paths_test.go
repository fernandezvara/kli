package kli

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func writeFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadFilesMergesInOrder(t *testing.T) {
	first := writeFile(t, "a.yaml", "name: first\nport: 1\n")
	second := writeFile(t, "b.toml", "name = \"second\"\n")

	h := newHarness(nil)
	if err := h.cfg.LoadFiles(first, second); err != nil {
		t.Fatal(err)
	}
	// File keys also match the lowercase of the definition key or File name
	h.cfg.Define("NAME").String()
	h.cfg.Define("LISTEN").Int64().File("PORT")
	h.cfg.Define("MISSING").String()
	if err := h.run(); err != nil {
		t.Fatalf("%v\n%s", err, h.stderr)
	}
	want := map[string]any{"NAME": "second", "LISTEN": int64(1), "MISSING": nil}
	if !reflect.DeepEqual(h.cfg.values, want) {
		t.Errorf("values = %#v, want %#v", h.cfg.values, want)
	}
}

func TestLoadFileFromEnv(t *testing.T) {
	path := writeFile(t, "a.json", `{"name": "x"}`)

	cfg := New().SetEnv(func(name string) string { return map[string]string{"CONF": path}[name] })
	if err := cfg.LoadFileFromEnv("UNSET"); err != nil || cfg.fileConfig != nil {
		t.Errorf("an unset variable must load nothing: %v", err)
	}
	if err := cfg.LoadFileFromEnv("CONF"); err != nil || cfg.fileConfig.data["name"] != "x" {
		t.Errorf("err %v, file %v", err, cfg.fileConfig)
	}
}

func TestLoadFileErrors(t *testing.T) {
	for name, path := range map[string]string{
		"missing":     filepath.Join(t.TempDir(), "none.json"),
		"unsupported": writeFile(t, "a.ini", "x=1"),
		"bad yaml":    writeFile(t, "a.yaml", "a: [1"),
		"bad toml":    writeFile(t, "a.toml", "a = "),
	} {
		if err := New().LoadFile(path); err == nil {
			t.Errorf("%s: expected an error", name)
		}
		if err := New().LoadFiles(path); err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("%s: LoadFiles must name the file: %v", name, err)
		}
	}
}

func TestFileTableIsNotAValue(t *testing.T) {
	h := newHarness(nil)
	if err := h.cfg.LoadFile(writeFile(t, "a.toml", "[server]\nport = 1\n")); err != nil {
		t.Fatal(err)
	}
	h.cfg.Define("server").String()
	if err := h.run(); ExitCode(err) != ExitUsage || !strings.Contains(h.stderr.String(), "unsupported value type") {
		t.Errorf("err %v\n%s", err, h.stderr)
	}
}

func TestConvertToString(t *testing.T) {
	converter := NewTypeConverter()
	for _, tt := range []struct {
		value any
		want  string
	}{
		{"a", "a"},
		{true, "true"},
		{7, "7"},
		{int64(-7), "-7"},
		{1e21, "1000000000000000000000"},
		{90 * time.Second, "1m30s"},
		{[]string{"a", "b"}, "a|b"},
		{[]int64{1, 2}, "1|2"},
		{[]any{"a", 1, 2e6}, "a|1|2000000"},
	} {
		got, err := converter.ConvertToString(tt.value, "|")
		if err != nil || got != tt.want {
			t.Errorf("ConvertToString(%#v) = %q, %v; want %q", tt.value, got, err, tt.want)
		}
		if !converter.IsSupportedType(tt.value) {
			t.Errorf("IsSupportedType(%#v) = false", tt.value)
		}
	}

	unsupported := map[string]int{"a": 1}
	if _, err := converter.ConvertToString(unsupported, ","); err == nil || converter.IsSupportedType(unsupported) {
		t.Error("a map must not be supported")
	}
	if got := converter.ConvertToDisplayString(unsupported, ","); got != "map[a:1]" {
		t.Errorf("ConvertToDisplayString = %q", got)
	}
}

func TestDefaultValueConversion(t *testing.T) {
	for _, tt := range []struct {
		value  any
		target ValueType
		want   any // nil means an error
	}{
		{5, TypeString, "5"},
		{int8(5), TypeInt64, int64(5)},
		{uint32(5), TypeInt64, int64(5)},
		{uint64(5), TypeInt64, int64(5)},
		{uint64(1 << 63), TypeInt64, nil},
		{float32(5), TypeInt64, int64(5)},
		{1e30, TypeInt64, nil},
		{"5", TypeInt64, int64(5)},
		{true, TypeInt64, int64(1)},
		{false, TypeInt64, int64(0)},
		{[]int{1}, TypeInt64, nil},
		{int16(5), TypeFloat64, 5.0},
		{uint(5), TypeFloat64, 5.0},
		{float32(0.5), TypeFloat64, 0.5},
		{"0.5", TypeFloat64, 0.5},
		{"x", TypeFloat64, nil},
		{true, TypeFloat64, 1.0},
		{false, TypeFloat64, 0.0},
		{[]int{1}, TypeFloat64, nil},
		{"yes", TypeBool, true},
		{0, TypeBool, false},
		{2, TypeBool, nil},
		{[]int{1}, TypeBool, nil},
		{"2m", TypeDuration, 2 * time.Minute},
		{"7d", TypeDuration, 168 * time.Hour},
		{"", TypeDuration, nil},
		{"x", TypeDuration, nil},
		{2, TypeDuration, 2 * time.Second},
		{2.0, TypeDuration, 2 * time.Second},
		{true, TypeDuration, nil},
		{[]int64{1}, TypeStringSlice, []string{"1"}},
		{[]any{"a", 1}, TypeStringSlice, []string{"a", "1"}},
		{"a", TypeStringSlice, []string{"a"}},
		{5, TypeStringSlice, nil},
		{[]string{"1"}, TypeInt64Slice, []int64{1}},
		{[]string{"x"}, TypeInt64Slice, nil},
		{[]any{int64(1), 2.0, 3}, TypeInt64Slice, []int64{1, 2, 3}},
		{[]any{"x"}, TypeInt64Slice, nil},
		{"4", TypeInt64Slice, []int64{4}},
		{"x", TypeInt64Slice, nil},
		{5, TypeInt64Slice, nil},
		{5, ValueType(99), nil},
	} {
		got, err := convertDefaultValue(tt.value, tt.target)
		if tt.want == nil {
			if err == nil {
				t.Errorf("%#v to %s = %#v, want an error", tt.value, tt.target, got)
			}
			continue
		}
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%#v to %s = %#v, %v; want %#v", tt.value, tt.target, got, err, tt.want)
		}
	}
}

func TestGetCompatibleTypes(t *testing.T) {
	h := newHarness(nil)
	h.cfg.Command("run").Config(func(cc *CommandConfig) {
		cc.Define("TEXT").String().Default("12")
		cc.Define("WORD").String().Default("x")
		cc.Define("COUNT").Int64().Default(3)
	}).Func(func(ctx *CommandContext) error {
		if got, err := Get[int64](ctx, "TEXT"); err != nil || got != 12 {
			t.Errorf("string as int64 = %v, %v", got, err)
		}
		if got, err := Get[float64](ctx, "COUNT"); err != nil || got != 3 {
			t.Errorf("int64 as float64 = %v, %v", got, err)
		}
		if _, err := Get[int64](ctx, "WORD"); err == nil {
			t.Error("a word is not an int64")
		}
		if _, err := Get[bool](ctx, "COUNT"); err == nil {
			t.Error("an int64 is not a bool")
		}
		return nil
	})
	// A mismatch fails the run, even if the command ignores the error
	err := h.run("run")
	if ExitCode(err) != ExitUsage || strings.Count(h.stderr.String(), "type mismatch") != 2 {
		t.Errorf("err %v\n%s", err, h.stderr)
	}
}

func TestDumpMasksSecretsAndMarksUnset(t *testing.T) {
	h := newHarness(map[string]string{"TOKEN": "abc"})
	h.cfg.Define("NAME").String().Default("app")
	h.cfg.Define("MODE").String()
	h.cfg.Define("TOKEN").String().Secret().Env("TOKEN")
	h.cfg.Define("KEY").String().Secret()
	if err := h.run(); err != nil {
		t.Fatalf("%v\n%s", err, h.stderr)
	}
	defer h.cfg.Destroy()

	want := map[string]string{
		"NAME": "app", "MODE": "[not set]",
		"TOKEN": "[SECRET:3 bytes]", "KEY": "[SECRET:not set]",
	}
	if got := h.cfg.Dump(); !reflect.DeepEqual(got, want) {
		t.Errorf("Dump = %v, want %v", got, want)
	}
}

func TestExitErrorWrapping(t *testing.T) {
	cause := errors.New("cause")
	if err := Exit(3, cause); !errors.Is(err, cause) || err.Error() != "cause" || ExitCode(err) != 3 {
		t.Errorf("Exit(3, cause) = %v", err)
	}
	if err := Exit(3, nil); err.Error() != "" || ExitCode(err) != 3 {
		t.Errorf("Exit(3, nil) = %q", err.Error())
	}
}

func TestExecuteWithoutArguments(t *testing.T) {
	if err := New().Execute(nil); ExitCode(err) != ExitFailure {
		t.Errorf("err = %v", err)
	}
}
