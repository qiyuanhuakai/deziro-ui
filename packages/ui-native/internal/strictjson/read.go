// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Package strictjson rejects ambiguous JSON before a recipe is compiled.
package strictjson

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"unicode/utf8"
)

// Check also covers untyped subtrees such as paths and scalar expressions.
func Check(raw []byte) error {
	if !utf8.Valid(raw) {
		return fmt.Errorf("invalid UTF-8")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.UseNumber()
	var item func(int) error
	item = func(depth int) error {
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
			for d.More() {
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
				}
				if e := item(depth + 1); e != nil {
					return e
				}
			}
			_, err = d.Token()
		}
		return err
	}
	if err := item(0); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return fmt.Errorf("expected one document")
	}
	return nil
}

func Decode(raw []byte, out any) error {
	if err := Check(raw); err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(out)
}
