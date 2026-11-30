package kli

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Large numbers must be read as written, from every file format and into every
// type, next to the ordinary values of a configuration file.
func TestLargeNumbersFromFiles(t *testing.T) {
	files := map[string]string{
		"config.json": `{
			"int": 1000000, "big": 9007199254740993, "negative": -25000000,
			"ints": [80, 1000000, 9007199254740993], "float": 2500000.5,
			"text": 1000000, "texts": [1000000, "a", 1.5, true], "bool": 1,
			"duration": "15m"
		}`,
		"config.yaml": `
int: 1000000
big: 9007199254740993
negative: -25000000
ints: [80, 1000000, 9007199254740993]
float: 2500000.5
text: 1000000
texts: [1000000, a, 1.5, true]
bool: 1
duration: 15m
`,
		"config.toml": `
int = 1000000
big = 9007199254740993
negative = -25000000
ints = [80, 1000000, 9007199254740993]
float = 2500000.5
text = 1000000
texts = [1000000, "a", 1.5, true]
bool = 1
duration = "15m"
`,
	}

	want := map[string]any{
		"int":      int64(1000000),
		"big":      int64(9007199254740993),
		"negative": int64(-25000000),
		"ints":     []int64{80, 1000000, 9007199254740993},
		"float":    2500000.5,
		"text":     "1000000",
		"texts":    []string{"1000000", "a", "1.5", "true"},
		"bool":     true,
		"duration": 15 * time.Minute,
	}

	for name, content := range files {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), name)
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
			h := newHarness(nil)
			if err := h.cfg.LoadFile(path); err != nil {
				t.Fatal(err)
			}
			h.cfg.Define("int").Int64()
			h.cfg.Define("big").Int64()
			h.cfg.Define("negative").Int64()
			h.cfg.Define("ints").Int64Slice()
			h.cfg.Define("float").Float64()
			h.cfg.Define("text").String()
			h.cfg.Define("texts").StringSlice()
			h.cfg.Define("bool").Bool()
			h.cfg.Define("duration").Duration()

			if err := h.run(); err != nil {
				t.Errorf("%v\n%s", err, h.stderr)
			}
			for key, value := range want {
				if got := h.cfg.values[key]; !reflect.DeepEqual(got, value) {
					t.Errorf("%s = %#v, want %#v", key, got, value)
				}
			}
		})
	}
}

// JSON has one kind of number: how it is written must not matter, and digits
// must not be lost.
func TestJSONNumberForms(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	content := `{"decimal": 80.0, "exponent": 1e6, "ints": [8e1, 443.0],
		"id": 12345678901234567890, "small": 0.0000001, "fraction": 1.5}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	h := newHarness(nil)
	if err := h.cfg.LoadFile(path); err != nil {
		t.Fatal(err)
	}
	h.cfg.Define("decimal").Int64()
	h.cfg.Define("exponent").Int64()
	h.cfg.Define("ints").Int64Slice()
	h.cfg.Define("id").String()
	h.cfg.Define("small").Float64()
	h.cfg.Define("fraction").Int64()

	// Only the fraction is not an integer
	err := h.run()
	if ExitCode(err) != ExitUsage || strings.Count(h.stderr.String(), " -> ") != 1 ||
		!strings.Contains(h.stderr.String(), "invalid int64: 1.5") {
		t.Errorf("err %v\n%s", err, h.stderr)
	}
	for key, value := range map[string]any{
		"decimal":  int64(80),
		"exponent": int64(1000000),
		"ints":     []int64{80, 443},
		"id":       "12345678901234567890",
		"small":    0.0000001,
	} {
		if got := h.cfg.values[key]; !reflect.DeepEqual(got, value) {
			t.Errorf("%s = %#v, want %#v", key, got, value)
		}
	}
}

func TestInvalidJSONFile(t *testing.T) {
	for _, content := range []string{"", "{", `{"a": 1} {"b": 2}`, `{"a": 1}x`, `[1]`} {
		path := filepath.Join(t.TempDir(), "config.json")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := New().LoadFile(path); err == nil {
			t.Errorf("%q: expected an error", content)
		}
	}
}
