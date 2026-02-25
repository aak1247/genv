package genv

import (
	"strings"
	"testing"
	"time"
)

type csvValues []string

func (c *csvValues) UnmarshalText(text []byte) error {
	*c = strings.Split(string(text), ",")
	return nil
}

func TestFillWithTagsAndDefaults(t *testing.T) {
	type nested struct {
		Host string `default:"127.0.0.1"`
		Port int    `default:"5432"`
	}
	type cfg struct {
		Name    string        `env:"APP_NAME" require:"true"`
		Debug   bool          `env:"APP_DEBUG" default:"false"`
		Timeout time.Duration `env:"APP_TIMEOUT" default:"5s"`
		Nested  nested
		Ignore  string `env:"-"`
	}

	t.Setenv("APP_NAME", "genv")
	t.Setenv("CFG_NESTED_HOST", "db.internal")

	var c cfg
	if err := Fill(&c); err != nil {
		t.Fatalf("Fill() error = %v", err)
	}

	if c.Name != "genv" {
		t.Fatalf("Name = %q, want genv", c.Name)
	}
	if c.Debug {
		t.Fatalf("Debug = true, want false")
	}
	if c.Timeout != 5*time.Second {
		t.Fatalf("Timeout = %v, want 5s", c.Timeout)
	}
	if c.Nested.Host != "db.internal" {
		t.Fatalf("Nested.Host = %q, want db.internal", c.Nested.Host)
	}
	if c.Nested.Port != 5432 {
		t.Fatalf("Nested.Port = %d, want 5432", c.Nested.Port)
	}
	if c.Ignore != "" {
		t.Fatalf("Ignore = %q, want empty", c.Ignore)
	}
}

func TestMissingRequired(t *testing.T) {
	type cfg struct {
		Name string `env:"REQUIRED_NAME" require:"true"`
	}

	var c cfg
	if err := Fill(&c); err == nil {
		t.Fatalf("Fill() expected error for missing required field")
	}
}

func TestOptionalNumberWithoutDefault(t *testing.T) {
	type cfg struct {
		Retries int `env:"OPTIONAL_RETRIES"`
	}

	var c cfg
	if err := Fill(&c); err != nil {
		t.Fatalf("Fill() error = %v", err)
	}
	if c.Retries != 0 {
		t.Fatalf("Retries = %d, want 0", c.Retries)
	}
}

func TestSliceParsing(t *testing.T) {
	type cfg struct {
		Ints      []int           `env:"APP_INTS" slice_sep:","`
		Bools     []bool          `env:"APP_BOOLS" slice_sep:","`
		Durations []time.Duration `env:"APP_DURATIONS" slice_sep:","`
	}

	t.Setenv("APP_INTS", "1,2,3")
	t.Setenv("APP_BOOLS", "true,false,true")
	t.Setenv("APP_DURATIONS", "1s,2s,3s")

	var c cfg
	if err := Fill(&c); err != nil {
		t.Fatalf("Fill() error = %v", err)
	}

	if len(c.Ints) != 3 || c.Ints[0] != 1 || c.Ints[1] != 2 || c.Ints[2] != 3 {
		t.Fatalf("Ints = %#v, want []int{1,2,3}", c.Ints)
	}
	if len(c.Bools) != 3 || !c.Bools[0] || c.Bools[1] || !c.Bools[2] {
		t.Fatalf("Bools = %#v, want []bool{true,false,true}", c.Bools)
	}
	if len(c.Durations) != 3 || c.Durations[0] != time.Second || c.Durations[1] != 2*time.Second || c.Durations[2] != 3*time.Second {
		t.Fatalf("Durations = %#v, want []time.Duration{1s,2s,3s}", c.Durations)
	}
}

func TestParseWithIgnorePrefix(t *testing.T) {
	type cfg struct {
		Host string `default:"127.0.0.1"`
		Port int    `default:"8080"`
	}

	t.Setenv("HOST", "0.0.0.0")

	var c cfg
	if err := Parse(&c, WithIgnorePrefix(true)); err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if c.Host != "0.0.0.0" {
		t.Fatalf("Host = %q, want 0.0.0.0", c.Host)
	}
	if c.Port != 8080 {
		t.Fatalf("Port = %d, want 8080", c.Port)
	}
}

func TestTextUnmarshaler(t *testing.T) {
	type cfg struct {
		Tags csvValues `env:"APP_TAGS"`
	}

	t.Setenv("APP_TAGS", "a,b,c")

	var c cfg
	if err := Fill(&c); err != nil {
		t.Fatalf("Fill() error = %v", err)
	}
	if len(c.Tags) != 3 || c.Tags[0] != "a" || c.Tags[1] != "b" || c.Tags[2] != "c" {
		t.Fatalf("Tags = %#v, want []string{\"a\",\"b\",\"c\"}", c.Tags)
	}
}
