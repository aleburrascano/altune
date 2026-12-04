package collabcheck

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

var Analyzer = &analysis.Analyzer{
	Name: "collabcheck",
	Doc:  "reports a nil check on an interface or func field a constructor sets, and an option func (one returning func(*T), or a With* builder) with an interface or func parameter",
	Run:  run,

	ResultType: reflect.TypeFor[struct{}](),
}

func run(pass *analysis.Pass) (any, error) {
	files := productionFiles(pass)
	constructed := constructorSetFields(pass, files)
	for _, file := range files {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BinaryExpr:
				reportNilCheck(pass, constructed, n)
			case *ast.FuncDecl:
				if !isSupportPackage(pass) {
					reportOption(pass, n)
				}
			}
			return true
		})
	}
	return struct{}{}, nil
}

func productionFiles(pass *analysis.Pass) []*ast.File {
	var files []*ast.File
	for _, f := range pass.Files {
		if !strings.HasSuffix(pass.Fset.Position(f.Pos()).Filename, "_test.go") {
			files = append(files, f)
		}
	}
	return files
}

func isCollaborator(t types.Type) bool {
	if t == nil {
		return false
	}
	switch u := t.Underlying().(type) {
	case *types.Signature:
		return true
	case *types.Interface:
		return u.NumMethods() > 0 && !types.Identical(t, types.Universe.Lookup("error").Type())
	}
	return false
}

func constructorSetFields(pass *analysis.Pass, files []*ast.File) map[*types.Var]bool {
	set := map[*types.Var]bool{}
	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || fn.Body == nil || !returnsNamedStruct(pass, fn) {
				continue
			}
			markConstructorWrites(pass, set, fn.Body)
		}
	}
	return set
}

func markConstructorWrites(pass *analysis.Pass, set map[*types.Var]bool, body *ast.BlockStmt) {
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			markKey(pass, set, n.Key)
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				markSelector(pass, set, lhs)
			}
		}
		return true
	})
}

func returnsNamedStruct(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if fn.Type.Results == nil {
		return false
	}
	for _, res := range fn.Type.Results.List {
		t := pass.TypesInfo.TypeOf(res.Type)
		if p, ok := t.(*types.Pointer); ok {
			t = p.Elem()
		}
		named, ok := t.(*types.Named)
		if !ok {
			continue
		}
		if _, isStruct := named.Underlying().(*types.Struct); isStruct && named.Obj().Pkg() == pass.Pkg {
			return true
		}
	}
	return false
}

func markKey(pass *analysis.Pass, set map[*types.Var]bool, key ast.Expr) {
	id, ok := key.(*ast.Ident)
	if !ok {
		return
	}
	if v, ok := pass.TypesInfo.Uses[id].(*types.Var); ok && v.IsField() {
		set[v] = true
	}
}

func markSelector(pass *analysis.Pass, set map[*types.Var]bool, expr ast.Expr) {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return
	}
	if v, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Var); ok && v.IsField() {
		set[v] = true
	}
}

func reportNilCheck(pass *analysis.Pass, constructed map[*types.Var]bool, n *ast.BinaryExpr) {
	if n.Op != token.EQL && n.Op != token.NEQ {
		return
	}
	subject := n.X
	switch {
	case isNil(pass, n.X):
		subject = n.Y
	case !isNil(pass, n.Y):
		return
	}
	sel, ok := ast.Unparen(subject).(*ast.SelectorExpr)
	if !ok {
		return
	}
	field, ok := pass.TypesInfo.Uses[sel.Sel].(*types.Var)
	if !ok || !field.IsField() || field.Exported() || !constructed[field] || !isCollaborator(field.Type()) {
		return
	}
	pass.Reportf(n.Pos(), "nil check on collaborator field %s that a constructor sets: make it a required constructor parameter and refuse nil there", field.Name())
}

func isNil(pass *analysis.Pass, e ast.Expr) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return false
	}
	_, isNilObj := pass.TypesInfo.Uses[id].(*types.Nil)
	return isNilObj
}

func reportOption(pass *analysis.Pass, fn *ast.FuncDecl) {
	obj, ok := pass.TypesInfo.Defs[fn.Name].(*types.Func)
	if !ok {
		return
	}
	sig, ok := obj.Type().(*types.Signature)
	if !ok || !isOption(pass, fn, sig) {
		return
	}
	params := sig.Params()
	for i := range params.Len() {
		param := params.At(i)
		if isCollaborator(parameterType(sig, i)) {
			pass.Reportf(reportPos(param, fn), "option %s takes a collaborator: make it a required constructor parameter", fn.Name.Name)
		}
	}
}

func isOption(pass *analysis.Pass, fn *ast.FuncDecl, sig *types.Signature) bool {
	return returnsOptionFunc(sig) || isOptionName(fn.Name.Name) && returnsOption(pass, fn)
}

func parameterType(sig *types.Signature, i int) types.Type {
	t := sig.Params().At(i).Type()
	slice, isSlice := t.(*types.Slice)
	if !sig.Variadic() || i != sig.Params().Len()-1 || !isSlice {
		return t
	}
	return slice.Elem()
}

func reportPos(param *types.Var, fn *ast.FuncDecl) token.Pos {
	if param.Pos().IsValid() {
		return param.Pos()
	}
	return fn.Name.Pos()
}

func returnsOptionFunc(sig *types.Signature) bool {
	if sig.Results().Len() != 1 {
		return false
	}
	result, ok := sig.Results().At(0).Type().Underlying().(*types.Signature)
	if !ok || result.Params().Len() != 1 || result.Results().Len() != 0 {
		return false
	}
	_, isPointer := result.Params().At(0).Type().(*types.Pointer)
	return isPointer
}

func isSupportPackage(pass *analysis.Pass) bool {
	return strings.HasSuffix(pass.Pkg.Name(), "test")
}

func returnsOption(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if fn.Type.Results == nil {
		return false
	}
	var receiver types.Type
	if fn.Recv != nil && len(fn.Recv.List) == 1 {
		receiver = derefType(pass.TypesInfo.TypeOf(fn.Recv.List[0].Type))
	}
	for _, res := range fn.Type.Results.List {
		t := pass.TypesInfo.TypeOf(res.Type)
		if _, isFunc := t.Underlying().(*types.Signature); isFunc {
			return true
		}
		if receiver != nil && types.Identical(derefType(t), receiver) {
			return true
		}
	}
	return false
}

func derefType(t types.Type) types.Type {
	if p, ok := t.(*types.Pointer); ok {
		return p.Elem()
	}
	return t
}

func isOptionName(name string) bool {
	rest, ok := strings.CutPrefix(name, "With")
	if !ok || rest == "" {
		return false
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return unicode.IsUpper(r)
}
