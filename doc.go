// Package genv decodes environment variables into structs.
//
// It provides two usage styles:
//   - direct parsing with Fill/Parse
//   - generic singleton config with Register/MustRegister/Get
//
// Supported tags:
//   - env: explicit env key. Use "-" to skip a field.
//   - default: fallback value when env key is absent.
//   - require: whether the env key must exist.
//   - sep: custom separator when generating nested env keys.
//   - slice_sep: element separator for slices (default ";").
package genv
