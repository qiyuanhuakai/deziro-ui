// SPDX-License-Identifier: LicenseRef-MITNC-1.0 OR GPL-3.0-only

// Command native prints the exported Go surface using the compiler's own
// export data. In particular an alias to an internal type carries its public
// fields and methods into the snapshot. No package is loaded or executed.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"go/importer"
	"go/token"
	"go/types"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const prefix = "github.com/qiyuanhuakai/deziro-ui/packages/"

func short(p *types.Package) string {
	if p == nil {
		return ""
	}
	return strings.TrimPrefix(p.Path(), prefix)
}

func signature(t types.Type) string { return types.TypeString(t, short) }

func params(ts *types.TypeParamList) string {
	if ts.Len() == 0 {
		return ""
	}
	var list []string
	for t := range ts.TypeParams() {
		list = append(list, t.Obj().Name()+" "+signature(t.Constraint()))
	}
	return "[" + strings.Join(list, ", ") + "]"
}

func baseShape(t types.Type) string {
	switch a := t.Underlying().(type) {
	case *types.Struct:
		var fields []string
		sealed := false
		for i := range a.NumFields() {
			field := a.Field(i)
			if !field.Exported() && !field.Embedded() {
				sealed = true
				continue
			}
			entry := field.Name() + " " + signature(field.Type())
			if field.Embedded() {
				entry = "embedded " + entry
			}
			if tag := a.Tag(i); tag != "" {
				entry += " " + fmt.Sprintf("%q", tag)
			}
			fields = append(fields, entry)
		}
		if sealed {
			fields = append(fields, "…")
		}
		return "struct { " + strings.Join(fields, "; ") + " }"
	default:
		return signature(a)
	}
}

func describe(t *types.TypeName) string {
	switch v := t.Type().(type) {
	case *types.Alias:
		return "alias" + params(v.TypeParams()) + " = " + signature(v.Rhs()) + " (" + baseShape(v) + ")"
	case *types.Named:
		return "type" + params(v.TypeParams()) + " " + baseShape(v)
	}
	return "type " + baseShape(t.Type())
}

func addPackage(out map[string]string, pkg *types.Package) {
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		o := scope.Lookup(name)
		if !o.Exported() {
			continue
		}
		key := short(pkg) + "." + name
		switch v := o.(type) {
		case *types.Const:
			out[key] = "const " + signature(v.Type()) + " = " + v.Val().ExactString()
		case *types.Var:
			out[key] = "var " + signature(v.Type())
		case *types.Func:
			out[key] = signature(v.Type())
		case *types.TypeName:
			out[key] = describe(v)
			// The complete method set, including embedded methods and
			// pointer-only receivers. Interface members are in baseShape.
			if _, iface := v.Type().Underlying().(*types.Interface); iface {
				continue
			}
			for _, pointer := range []bool{false, true} {
				receiver := v.Type()
				if pointer {
					receiver = types.NewPointer(receiver)
				}
				methods := types.NewMethodSet(receiver)
				for i := range methods.Len() {
					selection := methods.At(i)
					method := selection.Obj()
					if !method.Exported() {
						continue
					}
					label := key + "." + method.Name()
					if _, exists := out[label]; exists {
						continue
					}
					if pointer {
						out[label] = "pointer "
					}
					out[label] += signature(selection.Type())
				}
			}
		}
	}
}

func main() {
	root := "."
	if len(os.Args) > 1 {
		root = os.Args[1]
	}
	goTool := os.Getenv("DEZIRO_GO")
	if goTool == "" {
		goTool = "go"
	}
	exports := map[string]string{}
	var paths []string
	for _, module := range []string{"ui-native", "ui-presets"} {
		cmd := exec.Command(goTool, "list", "-deps", "-export", "-f", "{{if .Export}}{{.ImportPath}} {{.Export}}{{end}}", "./...")
		cmd.Dir = filepath.Join(root, "packages", module)
		cmd.Stderr = os.Stderr
		data, err := cmd.Output()
		if err != nil {
			log.Fatal(err)
		}
		lines := bufio.NewScanner(bytes.NewReader(data))
		for lines.Scan() {
			name, file, ok := strings.Cut(lines.Text(), " ")
			if !ok {
				continue
			}
			exports[name] = file
			if (name == prefix+module || strings.HasPrefix(name, prefix+module+"/")) &&
				!strings.Contains(name, "/internal/") && !strings.Contains(name, "/cmd/") && !strings.Contains(name, "/examples/") {
				paths = append(paths, name)
			}
		}
		if err := lines.Err(); err != nil {
			log.Fatal(err)
		}
	}
	if len(paths) == 0 {
		log.Fatal("no public Go packages")
	}
	imp := importer.ForCompiler(token.NewFileSet(), "gc", func(path string) (io.ReadCloser, error) {
		file, ok := exports[path]
		if !ok {
			return nil, fmt.Errorf("missing export data for %s", path)
		}
		return os.Open(file)
	})
	result := map[string]string{}
	slices.Sort(paths)
	for _, path := range slices.Compact(paths) {
		pkg, err := imp.Import(path)
		if err != nil {
			log.Fatal(err)
		}
		addPackage(result, pkg)
	}
	if err := json.NewEncoder(os.Stdout).Encode(result); err != nil {
		log.Fatal(err)
	}
}
