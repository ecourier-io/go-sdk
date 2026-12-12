package ecourier_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// Revive checks declarations and methods. Check individual exported struct fields as well.
func TestExportedFieldComments(t *testing.T) {
	paths := checked(filepath.Glob(filepath.Join(sourceRoot(t), "*.go")))
	for _, path := range paths {
		file := checked(parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments))
		for _, decl := range file.Decls {
			checkTypes(t, decl)
		}
	}
}

func checkTypes(t *testing.T, decl ast.Decl) {
	group, ok := decl.(*ast.GenDecl)
	if !ok {
		return
	}
	for _, spec := range group.Specs {
		typ, ok := spec.(*ast.TypeSpec)
		if !ok || !typ.Name.IsExported() {
			continue
		}
		structure, ok := typ.Type.(*ast.StructType)
		if !ok {
			continue
		}
		for _, field := range structure.Fields.List {
			checkFieldDoc(t, typ.Name.Name, field)
		}
	}
}

func checkFieldDoc(t *testing.T, parent string, field *ast.Field) {
	for _, name := range field.Names {
		if name.IsExported() && !strings.HasPrefix(field.Doc.Text(), name.Name+" ") {
			t.Errorf("%s.%s needs a documentation comment starting with the field name", parent, name)
		}
	}
}
