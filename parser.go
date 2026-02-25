package genv

import (
	"encoding"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"
)

const (
	defaultSep      = "_"
	defaultSliceSep = ";"
)

var (
	defaultParser       = New()
	durationType        = reflect.TypeOf(time.Duration(0))
	textUnmarshalerType = reflect.TypeOf((*encoding.TextUnmarshaler)(nil)).Elem()
)

// Option mutates parser behavior.
type Option func(*Parser)

// WithIgnorePrefix controls whether parser ignores root struct name as env prefix.
func WithIgnorePrefix(ignore bool) Option {
	return func(p *Parser) {
		p.ignorePrefix = ignore
	}
}

// Parser decodes env vars into structs.
type Parser struct {
	ignorePrefix bool
}

// New builds a parser.
func New(opts ...Option) *Parser {
	p := &Parser{}
	for _, opt := range opts {
		if opt != nil {
			opt(p)
		}
	}
	return p
}

// IgnorePrefix sets the global parser to ignore root struct name prefix.
func IgnorePrefix() {
	defaultParser.ignorePrefix = true
}

// Fill decodes env vars into v with the global parser.
func Fill(v any) error {
	return defaultParser.Fill(v)
}

// MustFill is like Fill but panics on error.
func MustFill(v any) {
	if err := Fill(v); err != nil {
		panic(err)
	}
}

// Parse creates a temporary parser and fills v.
func Parse(v any, opts ...Option) error {
	return New(opts...).Fill(v)
}

// Fill decodes env vars into v.
func (p *Parser) Fill(v any) error {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return errors.New("only a non-nil pointer to a struct is supported")
	}
	target := rv.Elem()
	if target.Kind() != reflect.Struct {
		return errors.New("only a non-nil pointer to a struct is supported")
	}

	prefix := strings.ToUpper(target.Type().Name())
	if p.ignorePrefix {
		prefix = ""
	}
	return fillStruct(prefix, target)
}

func fillStruct(prefix string, st reflect.Value) error {
	for i := 0; i < st.NumField(); i++ {
		sf := st.Type().Field(i)
		if !sf.IsExported() {
			continue
		}

		envName, skip := resolveEnvName(prefix, sf)
		if skip {
			continue
		}

		fv := st.Field(i)
		switch fv.Kind() {
		case reflect.Struct:
			if fv.Type() == durationType {
				if err := parseAndSet(envName, fv, sf); err != nil {
					return err
				}
				continue
			}
			if err := fillStruct(envName, fv); err != nil {
				return err
			}
		case reflect.Pointer:
			if fv.Type().Elem().Kind() == reflect.Struct {
				if fv.IsNil() {
					fv.Set(reflect.New(fv.Type().Elem()))
				}
				if err := fillStruct(envName, fv.Elem()); err != nil {
					return err
				}
				continue
			}
			if err := parseAndSet(envName, fv, sf); err != nil {
				return err
			}
		default:
			if err := parseAndSet(envName, fv, sf); err != nil {
				return err
			}
		}
	}
	return nil
}

func resolveEnvName(prefix string, sf reflect.StructField) (name string, skip bool) {
	if envName, ok := sf.Tag.Lookup("env"); ok {
		if envName == "-" {
			return "", true
		}
		return envName, false
	}
	sep, hasSep := sf.Tag.Lookup("sep")
	return combine(prefix, strings.ToUpper(sf.Name), sep, hasSep), false
}

func combine(prefix, name, sep string, custom bool) string {
	if prefix == "" {
		return name
	}
	if !custom {
		return prefix + defaultSep + name
	}
	return prefix + sep + name
}

func parseAndSet(key string, field reflect.Value, sf reflect.StructField) error {
	if !field.CanSet() {
		return nil
	}

	required, err := parseRequiredTag(sf.Tag.Get("require"))
	if err != nil {
		return fmt.Errorf("invalid require tag for %s: %w", key, err)
	}

	raw, exists := os.LookupEnv(key)
	if !exists {
		if required {
			return fmt.Errorf("%s is required, but has not been set", key)
		}
		if df, ok := sf.Tag.Lookup("default"); ok {
			raw = df
		} else {
			return nil
		}
	}

	if err := setValue(field, raw, sf); err != nil {
		return fmt.Errorf("%s:%w", key, err)
	}
	return nil
}

func parseRequiredTag(v string) (bool, error) {
	if v == "" {
		return false, nil
	}
	return strconv.ParseBool(v)
}

func parseBoolValue(v string) (bool, error) {
	if strings.TrimSpace(v) == "" {
		return false, nil
	}
	return strconv.ParseBool(strings.TrimSpace(v))
}

func setValue(field reflect.Value, raw string, sf reflect.StructField) error {
	if field.Kind() == reflect.Pointer {
		elem := reflect.New(field.Type().Elem()).Elem()
		if err := setValue(elem, raw, sf); err != nil {
			return err
		}
		ptr := reflect.New(field.Type().Elem())
		ptr.Elem().Set(elem)
		field.Set(ptr)
		return nil
	}

	// Prefer TextUnmarshaler for custom named types.
	if field.CanAddr() && field.Addr().Type().Implements(textUnmarshalerType) {
		return field.Addr().Interface().(encoding.TextUnmarshaler).UnmarshalText([]byte(raw))
	}

	switch field.Kind() {
	case reflect.String:
		field.SetString(raw)
	case reflect.Bool:
		b, err := parseBoolValue(raw)
		if err != nil {
			return err
		}
		field.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if field.Type() == durationType {
			d, err := time.ParseDuration(strings.TrimSpace(raw))
			if err != nil {
				return err
			}
			field.Set(reflect.ValueOf(d))
			return nil
		}
		i, err := strconv.ParseInt(strings.TrimSpace(raw), 10, field.Type().Bits())
		if err != nil {
			return err
		}
		field.SetInt(i)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u, err := strconv.ParseUint(strings.TrimSpace(raw), 10, field.Type().Bits())
		if err != nil {
			return err
		}
		field.SetUint(u)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(strings.TrimSpace(raw), field.Type().Bits())
		if err != nil {
			return err
		}
		field.SetFloat(f)
	case reflect.Slice:
		return setSliceValue(field, raw, sf)
	default:
		return fmt.Errorf("unsupported kind %s", field.Kind())
	}
	return nil
}

func setSliceValue(field reflect.Value, raw string, sf reflect.StructField) error {
	sep := defaultSliceSep
	if custom, ok := sf.Tag.Lookup("slice_sep"); ok && custom != "" {
		sep = custom
	}

	if strings.TrimSpace(raw) == "" {
		field.Set(reflect.MakeSlice(field.Type(), 0, 0))
		return nil
	}

	parts := strings.Split(raw, sep)
	result := reflect.MakeSlice(field.Type(), len(parts), len(parts))
	for i := range parts {
		if err := setSliceElement(result.Index(i), parts[i]); err != nil {
			return err
		}
	}
	field.Set(result)
	return nil
}

func setSliceElement(elem reflect.Value, raw string) error {
	if elem.CanAddr() && elem.Addr().Type().Implements(textUnmarshalerType) {
		return elem.Addr().Interface().(encoding.TextUnmarshaler).UnmarshalText([]byte(raw))
	}

	switch elem.Kind() {
	case reflect.String:
		elem.SetString(raw)
	case reflect.Bool:
		b, err := parseBoolValue(raw)
		if err != nil {
			return err
		}
		elem.SetBool(b)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if elem.Type() == durationType {
			d, err := time.ParseDuration(strings.TrimSpace(raw))
			if err != nil {
				return err
			}
			elem.Set(reflect.ValueOf(d))
			return nil
		}
		i, err := strconv.ParseInt(strings.TrimSpace(raw), 10, elem.Type().Bits())
		if err != nil {
			return err
		}
		elem.SetInt(i)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u, err := strconv.ParseUint(strings.TrimSpace(raw), 10, elem.Type().Bits())
		if err != nil {
			return err
		}
		elem.SetUint(u)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(strings.TrimSpace(raw), elem.Type().Bits())
		if err != nil {
			return err
		}
		elem.SetFloat(f)
	default:
		return fmt.Errorf("unsupported slice element kind %s", elem.Kind())
	}
	return nil
}
