package main

import (
	"errors"
	"fmt"
	"go/ast"
)

var clientConstructors = map[string]bool{
	"NewClient": true, "MustNewClient": true, "NewCappedClient": true, "MustNewCappedClient": true, "newClient": true,
}

var clientPackages = map[string]bool{"outbound": true, "egress": true}

func namedCalls(sources []source) (clients, caches []string, err error) {
	clientSet := map[string]bool{}
	cacheSet := map[string]bool{}
	var errs []error
	for _, s := range sources {
		ast.Inspect(s.ast, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			c, ok := calleeOf(call)
			if !ok {
				return true
			}
			switch {
			case c.qualifier == "expiringcache" && c.name == "New":
				errs = addName(errs, cacheSet, s, call, "cache")
			case clientConstructors[c.name] && (isLiteral(call.Args[0]) || clientPackages[c.qualifier]):
				errs = addName(errs, clientSet, s, call, "outbound client")
			}
			return true
		})
	}
	if len(errs) > 0 {
		return nil, nil, errors.Join(errs...)
	}
	return sortedSet(clientSet), sortedSet(cacheSet), nil
}

func isLiteral(expr ast.Expr) bool {
	_, ok := stringLiteral(expr)
	return ok
}

func addName(errs []error, set map[string]bool, s source, call *ast.CallExpr, kind string) []error {
	name, ok := stringLiteral(call.Args[0])
	if !ok || name == "" {
		return append(errs, fmt.Errorf("%s: the name of a %s is a non-empty string literal, so the facts can read it", s.where(call.Pos()), kind))
	}
	set[name] = true
	return errs
}
