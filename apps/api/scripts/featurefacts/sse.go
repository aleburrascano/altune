package main

import (
	"go/ast"
	"sort"
)

type stream struct {
	Type       string   `json:"type"`
	Payload    string   `json:"payload"`
	Publishers []string `json:"publishers"`
}

func streams(sources []source) []stream {
	defined := definedStreams(inDir(sources, eventsDir))
	publishers := map[string]map[string]bool{}
	for _, s := range sources {
		for _, payload := range publishedPayloads(s) {
			if publishers[payload] == nil {
				publishers[payload] = map[string]bool{}
			}
			publishers[payload][s.dir] = true
		}
	}
	out := make([]stream, 0, len(defined))
	for payload, eventType := range defined {
		out = append(out, stream{Type: eventType, Payload: payload, Publishers: sortedSet(publishers[payload])})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Type < out[j].Type })
	return out
}

func definedStreams(held []source) map[string]string {
	values := eventTypeValues(held)
	defined := map[string]string{}
	for _, s := range held {
		for _, decl := range s.ast.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Name.Name != "EventType" {
				continue
			}
			value, found := returnedConst(fn, values)
			if payload := receiverName(fn); found && payload != "" {
				defined[payload] = value
			}
		}
	}
	return defined
}

func eventTypeValues(held []source) map[string]string {
	values := map[string]string{}
	for _, s := range held {
		ast.Inspect(s.ast, func(n ast.Node) bool {
			if spec, ok := n.(*ast.ValueSpec); ok {
				addEventType(values, spec)
			}
			return true
		})
	}
	return values
}

func addEventType(values map[string]string, spec *ast.ValueSpec) {
	if len(spec.Names) != 1 || len(spec.Values) != 1 {
		return
	}
	kind, ok := spec.Type.(*ast.Ident)
	if !ok || kind.Name != "EventType" {
		return
	}
	if value, ok := stringLiteral(spec.Values[0]); ok {
		values[spec.Names[0].Name] = value
	}
}

func receiverName(fn *ast.FuncDecl) string {
	if len(fn.Recv.List) != 1 {
		return ""
	}
	if kind, ok := fn.Recv.List[0].Type.(*ast.Ident); ok {
		return kind.Name
	}
	return ""
}

func returnedConst(fn *ast.FuncDecl, values map[string]string) (string, bool) {
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return "", false
	}
	ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return "", false
	}
	name, ok := ret.Results[0].(*ast.Ident)
	if !ok {
		return "", false
	}
	value, found := values[name.Name]
	return value, found
}

func publishedPayloads(s source) []string {
	var payloads []string
	ast.Inspect(s.ast, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if payload, ok := publishedPayload(call); ok {
			payloads = append(payloads, payload)
		}
		return true
	})
	return payloads
}

func publishedPayload(call *ast.CallExpr) (string, bool) {
	if c, ok := calleeOf(call); !ok || c.name != "Publish" || len(call.Args) < 3 {
		return "", false
	}
	lit, ok := call.Args[len(call.Args)-1].(*ast.CompositeLit)
	if !ok {
		return "", false
	}
	sel, ok := lit.Type.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return sel.Sel.Name, ok && pkg.Name == "events"
}
