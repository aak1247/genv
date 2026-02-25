package genv

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
)

var singletonRegistry sync.Map

type singletonEntry struct {
	once   sync.Once
	parser *Parser
	value  any
	err    error
}

// Register initializes and caches config singleton for T.
//
// T must be a struct type. First registration wins for options.
func Register[T any](opts ...Option) error {
	key, err := configTypeKey[T]()
	if err != nil {
		return err
	}

	entryAny, _ := singletonRegistry.LoadOrStore(key, &singletonEntry{
		parser: New(opts...),
	})
	_, err = loadSingleton[T](entryAny.(*singletonEntry))
	return err
}

// MustRegister is like Register but panics on error.
//
// This is intended for fail-fast startup initialization.
func MustRegister[T any](opts ...Option) {
	if err := Register[T](opts...); err != nil {
		panic(err)
	}
}

// Get returns singleton config of T.
//
// If T is not registered yet, it is initialized lazily with default parser options.
func Get[T any]() (*T, error) {
	key, err := configTypeKey[T]()
	if err != nil {
		return nil, err
	}

	entryAny, _ := singletonRegistry.LoadOrStore(key, &singletonEntry{
		parser: New(),
	})
	return loadSingleton[T](entryAny.(*singletonEntry))
}

// resetRegistryForTest clears singleton registrations.
func resetRegistryForTest() {
	singletonRegistry = sync.Map{}
}

func loadSingleton[T any](entry *singletonEntry) (*T, error) {
	entry.once.Do(func() {
		if entry.parser == nil {
			entry.parser = New()
		}
		cfg := new(T)
		entry.err = entry.parser.Fill(cfg)
		if entry.err == nil {
			entry.value = cfg
		}
	})

	if entry.err != nil {
		return nil, entry.err
	}
	cfg, ok := entry.value.(*T)
	if !ok {
		return nil, fmt.Errorf("internal type mismatch for %s", reflect.TypeFor[T]().String())
	}
	return cfg, nil
}

func configTypeKey[T any]() (reflect.Type, error) {
	t := reflect.TypeFor[T]()
	if t.Kind() != reflect.Struct {
		return nil, errors.New("T must be a struct type")
	}
	return t, nil
}
