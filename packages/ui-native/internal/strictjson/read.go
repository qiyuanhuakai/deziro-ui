// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package strictjson rejects ambiguous JSON before a recipe is compiled.
package strictjson

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strings"
	"unicode/utf8"
)

// Check also covers untyped subtrees such as paths and scalar expressions.
func Check(raw []byte) error { return check(raw, nil) }

// encoding/json treats struct keys case-insensitively. Require the same
// spelling as other renderers without restricting user-defined map keys.
func fieldType(t reflect.Type, key string) (reflect.Type, error) {
	if t == nil {
		return nil, nil
	}
	if t.Kind() == reflect.Map {
		return t.Elem(), nil
	}
	if t.Kind() != reflect.Struct {
		return nil, nil
	}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" {
			name = strings.ToLower(f.Name[:1]) + f.Name[1:]
			if f.Name == "ID" {
				name = "id"
			}
		}
		if name == key && name != "-" && f.IsExported() {
			return f.Type, nil
		}
	}
	return nil, fmt.Errorf("unknown field %q", key)
}

func check(raw []byte, schema reflect.Type) error {
	if !utf8.Valid(raw) {
		return fmt.Errorf("invalid UTF-8")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var item func(int, reflect.Type) error
	item = func(depth int, typ reflect.Type) error {
		for typ != nil && typ.Kind() == reflect.Pointer {
			typ = typ.Elem()
		}
		if typ == reflect.TypeFor[json.RawMessage]() {
			typ = nil
		}
		if depth > 96 {
			return fmt.Errorf("too many nested values")
		}
		token, err := d.Token()
		if err != nil {
			return err
		}
		if token == nil {
			return fmt.Errorf("unexpected null value")
		}
		if token == json.Delim('{') || token == json.Delim('[') {
			var keys map[string]bool
			if token == json.Delim('{') {
				keys = make(map[string]bool)
			}
			for index := 0; d.More(); index++ {
				var field string
				var child reflect.Type
				if keys != nil {
					key, e := d.Token()
					if e != nil {
						return e
					}
					name, ok := key.(string)
					if !ok || keys[name] {
						return fmt.Errorf("invalid or duplicate field %q", name)
					}
					keys[name] = true
					field = name
					child, err = fieldType(typ, name)
					if err != nil {
						return err
					}
				} else if typ != nil && (typ.Kind() == reflect.Slice || typ.Kind() == reflect.Array) {
					child = typ.Elem()
				}
				if e := item(depth+1, child); e != nil {
					if keys != nil {
						return fmt.Errorf("%s: %w", field, e)
					}
					return fmt.Errorf("[%d]: %w", index, e)
				}
			}
			_, err = d.Token()
		}
		return err
	}
	if err := item(0, schema); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return fmt.Errorf("expected one document")
	}
	return nil
}

func Decode(raw []byte, out any) error {
	if err := check(raw, reflect.TypeOf(out)); err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(out)
}
