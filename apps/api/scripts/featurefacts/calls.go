package main

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

const (
	egressPackage = "/platform/outbound/internal/adapters/egress"
	policyType    = "Policy"
	cachePackage  = "/shared/expiringcache"
	cacheFunc     = "New"
)

func namedCalls(ctx context.Context, root string) (clients, caches []string, err error) {
	packages, err := loadTyped(ctx, root)
	if err != nil {
		return nil, nil, err
	}
	clientSet := map[string]bool{}
	cacheSet := map[string]bool{}
	var errs []error
	for _, p := range packages {
		errs = append(errs, nameFinder{p}.collectNames(clientSet, cacheSet)...)
	}
	if len(errs) > 0 {
		return nil, nil, errors.Join(errs...)
	}
	return sortedSet(clientSet), sortedSet(cacheSet), nil
}

type nameFinder struct{ typedPackage }

func (p nameFinder) collectNames(clients, caches map[string]bool) []error {
	var errs []error
	for _, file := range p.files {
		var enclosing []ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				enclosing = enclosing[:len(enclosing)-1]
				return true
			}
			enclosing = append(enclosing, n)
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			switch {
			case p.isCacheNew(call):
				errs = p.addName(errs, caches, call, "cache")
			case p.isClientConstructor(call) && !p.forwardsOwnName(call.Args[0], enclosing):
				errs = p.addName(errs, clients, call, "outbound client")
			}
			return true
		})
	}
	return errs
}

func (p nameFinder) addName(errs []error, set map[string]bool, call *ast.CallExpr, kind string) []error {
	name := p.constantString(call.Args[0])
	if name == "" {
		return append(errs, fmt.Errorf("%s: the name of a %s is a non-empty constant string, so the facts can read it", p.where(call.Pos()), kind))
	}
	set[name] = true
	return errs
}

func (p nameFinder) constantString(expr ast.Expr) string {
	tv, ok := p.info.Types[expr]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.String {
		return ""
	}
	return constant.StringVal(tv.Value)
}

func (p nameFinder) isCacheNew(call *ast.CallExpr) bool {
	fn := p.calledFunc(call)
	return fn != nil && fn.Name() == cacheFunc && fn.Pkg() != nil && strings.HasSuffix(fn.Pkg().Path(), cachePackage)
}

func (p nameFinder) calledFunc(call *ast.CallExpr) *types.Func {
	fun := ast.Unparen(call.Fun)
	switch f := fun.(type) {
	case *ast.IndexExpr:
		fun = f.X
	case *ast.IndexListExpr:
		fun = f.X
	}
	var id *ast.Ident
	switch f := fun.(type) {
	case *ast.Ident:
		id = f
	case *ast.SelectorExpr:
		id = f.Sel
	}
	fn, ok := p.info.Uses[id].(*types.Func)
	if !ok {
		return nil
	}
	return fn.Origin()
}

func (p nameFinder) isClientConstructor(call *ast.CallExpr) bool {
	sig, ok := p.info.TypeOf(call.Fun).(*types.Signature)
	return ok && namesAClient(sig)
}

func namesAClient(sig *types.Signature) bool {
	params := sig.Params()
	if params.Len() < 2 {
		return false
	}
	name, ok := params.At(0).Type().(*types.Basic)
	if !ok || name.Kind() != types.String {
		return false
	}
	policy, ok := types.Unalias(params.At(1).Type()).(*types.Named)
	return ok && policy.Obj().Name() == policyType && policy.Obj().Pkg() != nil && strings.HasSuffix(policy.Obj().Pkg().Path(), egressPackage)
}

func (p nameFinder) forwardsOwnName(arg ast.Expr, enclosing []ast.Node) bool {
	id, ok := ast.Unparen(arg).(*ast.Ident)
	if !ok {
		return false
	}
	param := p.info.Uses[id]
	for _, n := range enclosing {
		sig := p.signatureOf(n)
		if sig == nil || !namesAClient(sig) {
			continue
		}
		if sig.Params().At(0) == param {
			return true
		}
	}
	return false
}

func (p nameFinder) signatureOf(n ast.Node) *types.Signature {
	switch f := n.(type) {
	case *ast.FuncDecl:
		if fn, ok := p.info.Defs[f.Name].(*types.Func); ok {
			sig, _ := fn.Type().(*types.Signature)
			return sig
		}
	case *ast.FuncLit:
		sig, _ := p.info.TypeOf(f).(*types.Signature)
		return sig
	}
	return nil
}
