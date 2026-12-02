package main

import (
	"go/ast"
	"go/token"
	"strings"
)

const sectionTyped = sectionFileMap

var typedModules = map[string]bool{"library": true, "search": true, "download": true, "auth": true, "eventstream": true}

var basicTypes = map[string]bool{
	"string": true, "byte": true, "rune": true,
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true, "uintptr": true,
	"float32": true, "float64": true,
}

var idSuffixes = []string{"ID", "Id", "IDs", "Ids"}

func isTypedFile(segs []string) bool {
	if len(segs) >= 3 && segs[0] == "internal" && segs[1] == "domain" {
		return true
	}
	return len(segs) == 4 && segs[0] == "internal" && segs[1] == "adapters" && segs[2] == "handler" && segs[3] == "dto.go"
}

func (s *shapeScan) checkTyped(path string, fset *token.FileSet, f *ast.File) {
	bounds := typeParamBounds(f)
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.Ident:
			if x.Name == "any" && !bounds[x] {
				s.add(path, fset.Position(x.Pos()).Line, sectionTyped, "any carries no type; name the type this value has, so the wire and the domain say what it holds")
			}
		case *ast.InterfaceType:
			if len(x.Methods.List) == 0 && !bounds[x] {
				s.add(path, fset.Position(x.Pos()).Line, sectionTyped, "interface{} carries no type; name the type this value has, so the wire and the domain say what it holds")
			}
		case *ast.StructType:
			s.checkIDFields(path, fset, x)
		}
		return true
	})
}

func typeParamBounds(f *ast.File) map[ast.Node]bool {
	bounds := map[ast.Node]bool{}
	collect := func(list *ast.FieldList) {
		if list == nil {
			return
		}
		for _, field := range list.List {
			bounds[field.Type] = true
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncDecl:
			collect(x.Type.TypeParams)
		case *ast.TypeSpec:
			collect(x.TypeParams)
		}
		return true
	})
	return bounds
}

func (s *shapeScan) checkIDFields(path string, fset *token.FileSet, st *ast.StructType) {
	for _, field := range st.Fields.List {
		base := bareType(field.Type)
		if base == "" {
			continue
		}
		for _, name := range field.Names {
			if isIDName(name.Name) {
				s.add(path, fset.Position(name.Pos()).Line, sectionTyped, "field %s is an id held as a bare %s; give it a named type, so one kind of id cannot stand in for another", name.Name, base)
			}
		}
	}
}

func isIDName(name string) bool {
	if name == "id" || name == "ids" {
		return true
	}
	for _, suffix := range idSuffixes {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return false
}

func bareType(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.StarExpr:
		return bareType(x.X)
	case *ast.ArrayType:
		return bareType(x.Elt)
	case *ast.Ident:
		if basicTypes[x.Name] {
			return x.Name
		}
	}
	return ""
}
