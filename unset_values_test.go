package kli

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"
)

// executeUnset runs a command with the given arguments and no environment.
func executeUnset(t *testing.T, define func(*CommandConfig), check func(*CommandContext), args ...string) error {
	t.Helper()
	var output bytes.Buffer
	cfg := New()
	cfg.SetEnv(func(string) string { return "" }).SetIO(nil, &output, &output)
	cfg.Command("run").
		Func(func(ctx *CommandContext) error {
			check(ctx)
			return nil
		}).
		Config(define)

	return cfg.Execute(append([]string{"app", "run"}, args...))
}

func expectZero[T comparable](t *testing.T, ctx *CommandContext, key string) {
	t.Helper()
	var zero T
	value, err := Get[T](ctx, key)
	if err != nil {
		t.Errorf("Get(%s): %v", key, err)
	}
	if value != zero {
		t.Errorf("Get(%s) = %v, want %v", key, value, zero)
	}
	if ctx.CommandConfig.Has(key) {
		t.Errorf("Has(%s) = true for a value that was not given", key)
	}
}

func expectEmptySlice[T any](t *testing.T, ctx *CommandContext, key string) {
	t.Helper()
	value, err := Get[[]T](ctx, key)
	if err != nil {
		t.Errorf("Get(%s): %v", key, err)
	}
	if value == nil || len(value) != 0 {
		t.Errorf("Get(%s) = %#v, want an empty slice", key, value)
	}
}

func TestUnsetOptionalValuesAreZero(t *testing.T) {
	define := func(cc *CommandConfig) {
		cc.Define("TEXT").String().Flag("text").Env("TEXT")
		cc.Define("MODE").String().Flag("mode").OneOf("new", "patch")
		cc.Define("ENABLED").Bool().Flag("enabled")
		cc.Define("COUNT").Int64().Flag("count").Range(1, 10)
		cc.Define("RATE").Float64().Flag("rate")
		cc.Define("WAIT").Duration().Flag("wait").MinDuration(time.Second)
		cc.Define("TAGS").StringSlice().Flag("tags").MinItems(1)
		cc.Define("NUMBERS").Int64Slice().Flag("numbers")
	}
	err := executeUnset(t, define, func(ctx *CommandContext) {
		expectZero[string](t, ctx, "TEXT")
		expectZero[string](t, ctx, "MODE")
		expectZero[bool](t, ctx, "ENABLED")
		expectZero[int64](t, ctx, "COUNT")
		expectZero[float64](t, ctx, "RATE")
		expectZero[float64](t, ctx, "COUNT")
		expectZero[time.Duration](t, ctx, "WAIT")
		expectEmptySlice[string](t, ctx, "TAGS")
		expectEmptySlice[int64](t, ctx, "NUMBERS")
	})
	if err != nil {
		t.Errorf("Execute: %v", err)
	}
}

func TestSlicesAreNeverNil(t *testing.T) {
	define := func(cc *CommandConfig) {
		cc.Define("NIL_TAGS").StringSlice().Default([]string(nil))
		cc.Define("NIL_NUMBERS").Int64Slice().Default([]int64(nil))
		cc.Define("TAGS").StringSlice().Flag("tags")
		cc.Define("NUMBERS").Int64Slice().Flag("numbers")
	}
	err := executeUnset(t, define, func(ctx *CommandContext) {
		expectEmptySlice[string](t, ctx, "NIL_TAGS")
		expectEmptySlice[int64](t, ctx, "NIL_NUMBERS")
		// A value that is given, with no entries.
		expectEmptySlice[string](t, ctx, "TAGS")
		expectEmptySlice[int64](t, ctx, "NUMBERS")

		encoded, encodeError := json.Marshal(MustGet[[]string](ctx, "NIL_TAGS"))
		if encodeError != nil || string(encoded) != "[]" {
			t.Errorf("JSON %s, %v, want []", encoded, encodeError)
		}
	}, "--tags", ",", "--numbers", ",")
	if err != nil {
		t.Errorf("Execute: %v", err)
	}
}

func TestUnsetValueReadAsAnotherTypeFails(t *testing.T) {
	define := func(cc *CommandConfig) {
		cc.Define("TEXT").String().Flag("text")
	}
	err := executeUnset(t, define, func(ctx *CommandContext) {
		_, getError := Get[int64](ctx, "TEXT")
		if getError == nil {
			t.Error("Get[int64] of an unset string value did not fail")
		}
	})
	if err == nil {
		t.Error("Execute did not report the failed Get")
	}
}

func TestGivenOneOfValueIsStillValidated(t *testing.T) {
	define := func(cc *CommandConfig) {
		cc.Define("MODE").String().Flag("mode").OneOf("new", "patch")
	}
	ran := false
	err := executeUnset(t, define, func(*CommandContext) {
		ran = true
	}, "--mode", "other")
	if ran {
		t.Error("the command ran with a value that is not allowed")
	}
	if ExitCode(err) != ExitUsage {
		t.Errorf("exit code %d, want %d", ExitCode(err), ExitUsage)
	}
}

func TestUndefinedKeyStillFails(t *testing.T) {
	define := func(*CommandConfig) {}
	err := executeUnset(t, define, func(ctx *CommandContext) {
		_, getError := Get[string](ctx, "MISSING")
		if getError == nil {
			t.Error("Get of an undefined key did not fail")
		}
	})
	if err == nil {
		t.Error("Execute did not report the failed Get")
	}
}
