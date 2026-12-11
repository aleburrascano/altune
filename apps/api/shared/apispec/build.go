package apispec

import (
	"altune/api/shared/apierror"
	"altune/api/shared/httpserver"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/swaggest/jsonschema-go"
)

const (
	v1Prefix       = "/v1/"
	observePrefix  = "/observe/"
	authPrefix     = "/auth/v1/"
	openAPIVersion = "3.1.0"
	infoTitle      = "altune go-api"
	infoVersion    = "v1"
	jsonMedia      = "application/json"
	problemMedia   = "application/problem+json"
	minStatus      = 200
	maxStatus      = 599
)

var statusesWithABody = []int{http.StatusOK, http.StatusCreated, http.StatusPartialContent}

var writeMethods = []string{http.MethodPost, http.MethodPut, http.MethodPatch}

var pathParam = regexp.MustCompile(`\{([^}/:]+)(?::[^}]*)?\}`)

type document struct {
	OpenAPI    string                                `json:"openapi"`
	Info       info                                  `json:"info"`
	Paths      map[string]map[string]operationObject `json:"paths"`
	Components components                            `json:"components"`
}

type info struct {
	Title   string `json:"title"`
	Version string `json:"version"`
}

type components struct {
	Schemas         map[string]jsonschema.Schema `json:"schemas"`
	SecuritySchemes map[string]securityScheme    `json:"securitySchemes"`
}

type operationObject struct {
	Parameters  []parameter               `json:"parameters,omitempty"`
	RequestBody *requestBody              `json:"requestBody,omitempty"`
	Responses   map[string]responseObject `json:"responses"`
	Security    []map[string][]string     `json:"security"`
	RateLimit   string                    `json:"x-rate-limit"`
	Idempotency WriteKind                 `json:"x-idempotency,omitempty"`
}

type parameter struct {
	Name     string            `json:"name"`
	In       string            `json:"in"`
	Required bool              `json:"required"`
	Schema   jsonschema.Schema `json:"schema"`
}

type requestBody struct {
	Required bool                 `json:"required"`
	Content  map[string]mediaType `json:"content"`
}

type responseObject struct {
	Description string               `json:"description"`
	Content     map[string]mediaType `json:"content,omitempty"`
}

type mediaType struct {
	Schema jsonschema.Schema `json:"schema"`
}

type route struct {
	path string
	op   operation
}

func Build(router chi.Routes, authCodes ...apierror.Code) ([]byte, error) {
	routes, err := collect(router)
	if err != nil {
		return nil, err
	}
	for i := range routes {
		routes[i].op.codes = slices.Clone(routes[i].op.codes)
		if appendsAuthCodes(routes[i].path, routes[i].op) {
			routes[i].op.codes = append(routes[i].op.codes, authCodes...)
		}
		if !declaresStatus(routes[i].op, http.StatusServiceUnavailable) {
			routes[i].op.codes = append(routes[i].op.codes, apierror.CodeServiceUnavailable)
		}
	}
	g := newGenerator()
	if err := g.prepare(typesOf(routes)); err != nil {
		return nil, err
	}
	if err := g.problem(); err != nil {
		return nil, err
	}
	doc := document{
		OpenAPI: openAPIVersion,
		Info:    info{Title: infoTitle, Version: infoVersion},
		Paths:   map[string]map[string]operationObject{},
	}
	var errs []error
	for _, rt := range routes {
		obj, err := buildOperation(g, rt)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s %s: %w", rt.op.method, rt.path, err))
			continue
		}
		if doc.Paths[rt.path] == nil {
			doc.Paths[rt.path] = map[string]operationObject{}
		}
		doc.Paths[rt.path][strings.ToLower(rt.op.method)] = obj
	}
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	doc.Components.Schemas = g.schemas
	doc.Components.SecuritySchemes = bearerSchemes()
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal the document: %w", err)
	}
	return append(out, '\n'), nil
}

func declaresStatus(op operation, status int) bool {
	return slices.ContainsFunc(op.responses, func(r response) bool { return r.status == status })
}

func collect(router chi.Routes) ([]route, error) {
	var routes []route
	var missing []string
	seen := map[string]bool{}
	err := chi.Walk(router, func(method, pattern string, h http.Handler, _ ...func(http.Handler) http.Handler) error {
		path := normalizePath(pattern)
		if !documented(path) {
			return nil
		}
		key := method + " " + path
		reg, ok := endpoint(h).(*registered)
		switch {
		case !ok:
			missing = append(missing, key)
		case seen[key]:
			return fmt.Errorf("%s is registered twice", key)
		default:
			seen[key] = true
			routes = append(routes, route{path: path, op: reg.op})
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk the router: %w", err)
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return nil, fmt.Errorf("these /v1, /observe and /auth/v1 routes are not registered through apispec: %s", strings.Join(missing, ", "))
	}
	return routes, nil
}

func documented(path string) bool {
	return strings.HasPrefix(path, v1Prefix) || strings.HasPrefix(path, observePrefix) || strings.HasPrefix(path, authPrefix)
}

func endpoint(h http.Handler) http.Handler {
	for {
		chain, ok := h.(*chi.ChainHandler)
		if !ok {
			return h
		}
		h = chain.Endpoint
	}
}

func normalizePath(pattern string) string {
	path := strings.TrimSuffix(strings.ReplaceAll(pattern, "/*/", "/"), "/*")
	if len(path) > 1 {
		path = strings.TrimSuffix(path, "/")
	}
	return pathParam.ReplaceAllString(path, "{$1}")
}

func typesOf(routes []route) []typed {
	var items []typed
	for _, rt := range routes {
		if rt.op.body != nil {
			items = append(items, typed{typ: rt.op.body, mode: bodyMode})
		}
		if rt.op.query != nil {
			items = append(items, typed{typ: rt.op.query, mode: queryMode})
		}
		if rt.op.events != nil {
			items = append(items, typed{typ: rt.op.events, mode: jsonMode})
		}
		for _, resp := range rt.op.responses {
			if resp.typ != nil {
				items = append(items, typed{typ: resp.typ, mode: jsonMode})
			}
		}
	}
	return items
}

func buildOperation(g *generator, rt route) (operationObject, error) {
	op := rt.op
	obj := operationObject{
		Responses:   map[string]responseObject{},
		Security:    securityFor(op.auth),
		RateLimit:   op.rate,
		Idempotency: op.write,
	}
	if err := checkContract(op); err != nil {
		return obj, err
	}
	for _, match := range pathParam.FindAllStringSubmatch(rt.path, -1) {
		var s jsonschema.Schema
		s.AddType(jsonschema.String)
		obj.Parameters = append(obj.Parameters, parameter{Name: match[1], In: "path", Required: true, Schema: s})
	}
	params, err := queryParameters(g, op.query)
	if err != nil {
		return obj, err
	}
	obj.Parameters = append(obj.Parameters, params...)
	if op.idempotencyMax > 0 {
		var s jsonschema.Schema
		s.AddType(jsonschema.String)
		s.WithMinLength(1).WithMaxLength(op.idempotencyMax)
		obj.Parameters = append(obj.Parameters, parameter{Name: httpserver.IdempotencyKeyHeader, In: "header", Schema: s})
	}
	if op.body == nil && !op.noBody && slices.Contains(writeMethods, op.method) {
		return obj, errors.New("declares no request body, so add Body or NoBody")
	}
	if err := addRequestBody(g, &obj, op.body); err != nil {
		return obj, err
	}
	if err := addResponses(g, &obj, op); err != nil {
		return obj, err
	}
	err = addErrors(&obj, op)
	return obj, err
}

func addRequestBody(g *generator, obj *operationObject, t reflect.Type) error {
	if t == nil {
		return nil
	}
	s, err := g.schema(t, bodyMode)
	if err != nil {
		return err
	}
	obj.RequestBody = &requestBody{Required: true, Content: map[string]mediaType{jsonMedia: {Schema: s}}}
	return nil
}

func queryParameters(g *generator, t reflect.Type) ([]parameter, error) {
	if t == nil {
		return nil, nil
	}
	s, err := g.schema(t, queryMode)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(s.Properties))
	for name := range s.Properties {
		names = append(names, name)
	}
	sort.Strings(names)
	params := make([]parameter, 0, len(names))
	for _, name := range names {
		prop := s.Properties[name]
		if prop.TypeObject == nil {
			return nil, fmt.Errorf("query parameter %s has no schema", name)
		}
		params = append(params, parameter{Name: name, In: "query", Required: slices.Contains(s.Required, name), Schema: *prop.TypeObject})
	}
	return params, nil
}

func addResponses(g *generator, obj *operationObject, op operation) error {
	responses := op.responses
	if op.media != "" && !slices.ContainsFunc(responses, func(r response) bool { return r.status == http.StatusOK }) {
		responses = append([]response{{status: http.StatusOK}}, responses...)
	}
	if len(responses) == 0 {
		return errors.New("declares no response, so add Returns or Status")
	}
	for _, resp := range responses {
		key := strconv.Itoa(resp.status)
		if resp.status < minStatus || resp.status > maxStatus {
			return fmt.Errorf("status %d is not a response status", resp.status)
		}
		if _, dup := obj.Responses[key]; dup {
			return fmt.Errorf("status %d is declared twice", resp.status)
		}
		out, err := responseObjectFor(g, op, resp)
		if err != nil {
			return err
		}
		obj.Responses[key] = out
	}
	return nil
}

func responseObjectFor(g *generator, op operation, resp response) (responseObject, error) {
	out := responseObject{Description: http.StatusText(resp.status)}
	switch {
	case resp.typ != nil:
		s, err := g.schema(resp.typ, jsonMode)
		if err != nil {
			return out, err
		}
		out.Content = map[string]mediaType{jsonMedia: {Schema: s}}
	case op.media != "" && resp.status == http.StatusOK && op.events != nil:
		s, err := g.schema(op.events, jsonMode)
		if err != nil {
			return out, err
		}
		out.Content = map[string]mediaType{op.media: {Schema: s}}
	case op.media != "" && (resp.status == http.StatusOK || resp.status == http.StatusPartialContent):
		var s jsonschema.Schema
		s.AddType(jsonschema.String)
		s.WithFormat("binary")
		out.Content = map[string]mediaType{op.media: {Schema: s}}
	case slices.Contains(statusesWithABody, resp.status):
		return out, fmt.Errorf("status %d has no schema, so add Returns", resp.status)
	}
	return out, nil
}

func addErrors(obj *operationObject, op operation) error {
	byStatus := map[int][]string{}
	for _, code := range op.codes {
		if code.String() == "" {
			return errors.New("the error list holds a zero code")
		}
		status := httpserver.StatusForCode(code)
		for _, name := range code.Spellings() {
			if !slices.Contains(byStatus[status], name) {
				byStatus[status] = append(byStatus[status], name)
			}
		}
	}
	for status, names := range byStatus {
		key := strconv.Itoa(status)
		if _, dup := obj.Responses[key]; dup {
			return fmt.Errorf("status %d is both a success and an error response", status)
		}
		var narrowed jsonschema.Schema
		narrowed.AddType(jsonschema.Object)
		narrowed.Properties = map[string]jsonschema.SchemaOrBool{"code": codeSchema(names)}
		problem := refTo(problemName)
		var s jsonschema.Schema
		s.AllOf = []jsonschema.SchemaOrBool{problem.ToSchemaOrBool(), narrowed.ToSchemaOrBool()}
		obj.Responses[key] = responseObject{
			Description: http.StatusText(status),
			Content:     map[string]mediaType{problemMedia: {Schema: s}},
		}
	}
	return nil
}
