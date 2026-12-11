package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"reflect"
	"sort"
	"strconv"
)

type key struct {
	Key        string `json:"key"`
	HasDefault bool   `json:"hasDefault"`
}

func configKeys(sources []source) ([]key, error) {
	structs := map[string]*ast.StructType{}
	for _, s := range inDir(sources, configDir) {
		for _, decl := range s.ast.Decls {
			collectStructs(structs, decl)
		}
	}
	root, ok := structs[configStruct]
	if !ok {
		return nil, fmt.Errorf("%s declares no %s struct, so the config keys cannot be read", configDir, configStruct)
	}
	keys := []key{}
	if err := walkFields(structs, root, "", &keys, map[string]bool{}); err != nil {
		return nil, err
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].Key < keys[j].Key })
	return keys, nil
}

func collectStructs(structs map[string]*ast.StructType, decl ast.Decl) {
	gen, ok := decl.(*ast.GenDecl)
	if !ok || gen.Tok != token.TYPE {
		return
	}
	for _, spec := range gen.Specs {
		typed, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}
		if body, ok := typed.Type.(*ast.StructType); ok {
			structs[typed.Name.Name] = body
		}
	}
}

func walkFields(structs map[string]*ast.StructType, body *ast.StructType, prefix string, keys *[]key, visiting map[string]bool) error {
	for _, field := range body.Fields.List {
		if field.Tag == nil {
			continue
		}
		raw, err := strconv.Unquote(field.Tag.Value)
		if err != nil {
			return fmt.Errorf("read a struct tag in %s: %w", configDir, err)
		}
		tag := reflect.StructTag(raw)
		if name, ok := tag.Lookup("env"); ok {
			_, hasDefault := tag.Lookup("envDefault")
			*keys = append(*keys, key{Key: prefix + name, HasDefault: hasDefault})
			continue
		}
		if err := walkNested(structs, field, prefix+tag.Get("envPrefix"), keys, visiting); err != nil {
			return err
		}
	}
	return nil
}

func walkNested(structs map[string]*ast.StructType, field *ast.Field, prefix string, keys *[]key, visiting map[string]bool) error {
	kind, ok := field.Type.(*ast.Ident)
	if !ok {
		return nil
	}
	nested, ok := structs[kind.Name]
	if !ok || visiting[kind.Name] {
		return nil
	}
	visiting[kind.Name] = true
	defer delete(visiting, kind.Name)
	return walkFields(structs, nested, prefix, keys, visiting)
}
