// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package themecontract publishes the Native theme vocabulary and portable
// validation cases. Hosts may embed both files in a non-Go importer.
package themecontract

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
)

//go:embed native.json
var definition []byte

//go:embed cases.json
var cases []byte

// Definition returns a copy of the renderer contract in UTF-8 JSON.
// parameters[kind] lists required keys followed by optional keys.
func Definition() []byte { return bytes.Clone(definition) }

// Cases returns JSON examples for the FlatWhite palette with no asset resolver.
func Cases() []byte { return bytes.Clone(cases) }

type target struct{ States, Paint []string }
type contract struct {
	Capabilities, Materials, Density, Text, Easing, Inputs []string
	Controls                                               map[string][]string
	Targets                                                map[string]target
	Operators                                              map[string]int
	Parameters                                             map[string][2][]string
	Limits                                                 map[string]int
}

var rules = func() contract {
	var c contract
	if err := json.Unmarshal(definition, &c); err != nil {
		panic(err)
	}
	return c
}()

func Capabilities() []string { return slices.Clone(rules.Capabilities) }
func Material(v string) bool { return slices.Contains(rules.Materials, v) }
func Density(v string) bool  { return v == "" || slices.Contains(rules.Density, v) }
func Variant(role, value string) bool {
	variants, ok := rules.Controls[role]
	return ok && (value == "" || slices.Contains(variants, value))
}
func TextRole(v string) bool { return slices.Contains(rules.Text, v) }
func Easing(v string) bool   { return v == "" || slices.Contains(rules.Easing, v) }
func Input(v string) bool    { return slices.Contains(rules.Inputs, v) }
func Arity(op string) int    { return rules.Operators[op] }
func Limit(name string) int  { return rules.Limits[name] }

func CheckLayer(name, state, kind string) error {
	target, ok := rules.Targets[name]
	if !ok {
		return fmt.Errorf("unknown target %q", name)
	}
	if state != "" && !slices.Contains(target.States, state) {
		return fmt.Errorf("unsupported %s state for %s", state, name)
	}
	if !slices.Contains(target.Paint, kind) {
		return fmt.Errorf("%s does not support paint %q", name, kind)
	}
	return nil
}

// CheckPaint is the advanced card/section field set. The renderer performs
// numeric, geometry, palette and asset checks after this structural check.
func CheckPaint(kind string, fields map[string]json.RawMessage) error {
	spec, ok := rules.Parameters[kind]
	if !ok {
		return fmt.Errorf("unsupported paint %q", kind)
	}
	for _, key := range spec[0] {
		if _, ok := fields[key]; !ok {
			return fmt.Errorf("%s needs %s", kind, key)
		}
	}
	for field := range fields {
		if field == "type" || slices.Contains(spec[0], field) || slices.Contains(spec[1], field) {
			continue
		}
		if (field == "opacity" || field == "animation" || field == "expression") && kind != "path" && kind != "corners" && kind != "chamfer" {
			continue
		}
		return fmt.Errorf("%s does not support %q", kind, field)
	}
	return nil
}
