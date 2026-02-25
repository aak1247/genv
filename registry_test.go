package genv

import "testing"

func TestGetLazySingleton(t *testing.T) {
	resetRegistryForTest()
	t.Cleanup(resetRegistryForTest)

	type cfg struct {
		Name string `env:"APP_NAME" default:"default-name"`
	}
	t.Setenv("APP_NAME", "lovetalk")

	c1, err := Get[cfg]()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	c2, err := Get[cfg]()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if c1 != c2 {
		t.Fatalf("Get() should return same singleton pointer")
	}
	if c1.Name != "lovetalk" {
		t.Fatalf("Name = %q, want lovetalk", c1.Name)
	}
}

func TestRegisterWithOptions(t *testing.T) {
	resetRegistryForTest()
	t.Cleanup(resetRegistryForTest)

	type cfg struct {
		Host string `default:"127.0.0.1"`
	}
	t.Setenv("HOST", "0.0.0.0")

	if err := Register[cfg](WithIgnorePrefix(true)); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	c, err := Get[cfg]()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if c.Host != "0.0.0.0" {
		t.Fatalf("Host = %q, want 0.0.0.0", c.Host)
	}
}

func TestRegisterAndGetRequired(t *testing.T) {
	resetRegistryForTest()
	t.Cleanup(resetRegistryForTest)

	type cfg struct {
		Token string `env:"APP_TOKEN" require:"true"`
	}
	t.Setenv("APP_TOKEN", "abc")

	if err := Register[cfg](); err != nil {
		t.Fatalf("Register() error = %v", err)
	}
	c, err := Get[cfg]()
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if c.Token != "abc" {
		t.Fatalf("Token = %q, want abc", c.Token)
	}
}

func TestMustRegisterPanicsOnError(t *testing.T) {
	resetRegistryForTest()
	t.Cleanup(resetRegistryForTest)

	type cfg struct {
		Token string `env:"MISSING_TOKEN" require:"true"`
	}

	defer func() {
		if recover() == nil {
			t.Fatalf("MustRegister() should panic when config cannot be initialized")
		}
	}()
	MustRegister[cfg]()
}

func TestGetNonStructType(t *testing.T) {
	resetRegistryForTest()
	t.Cleanup(resetRegistryForTest)

	if _, err := Get[int](); err == nil {
		t.Fatalf("Get[int]() should return error")
	}
	if err := Register[[]string](); err == nil {
		t.Fatalf("Register[[]string]() should return error")
	}
	defer func() {
		if recover() == nil {
			t.Fatalf("MustRegister[int]() should panic")
		}
	}()
	MustRegister[int]()
}
