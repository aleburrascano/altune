package apispec

import (
	"altune/api/shared/apierror"
	"altune/api/shared/httpserver"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/swaggest/jsonschema-go"
)

const (
	componentsPrefix = "#/components/schemas/"
	problemName      = "Problem"
	codeKindsName    = "ErrorCodeKinds"
)

type typed struct {
	typ  reflect.Type
	mode tagMode
}

type generator struct {
	reflector jsonschema.Reflector
	strs      map[typeKey]bool
	enums     map[typeKey][]any
	schemas   map[string]jsonschema.Schema
	encoded   map[string][]byte
	owners    map[string]reflect.Type
	clashes   []error
}

func newGenerator() *generator {
	return &generator{
		strs:    map[typeKey]bool{},
		encoded: map[string][]byte{},
		schemas: map[string]jsonschema.Schema{},
		owners:  map[string]reflect.Type{},
	}
}

func (g *generator) prepare(items []typed) error {
	var errs []error
	for _, item := range items {
		c := newChecker(item.mode, g.strs)
		c.check(item.typ, describe(item.typ))
		if item.mode == queryMode && item.typ.Kind() != reflect.Struct {
			c.fail("%s: a query type is a struct", describe(item.typ))
		}
		errs = append(errs, c.err())
	}
	if err := errors.Join(errs...); err != nil {
		return err
	}
	enums, err := loadEnums(g.strs)
	if err != nil {
		return err
	}
	g.enums = enums
	return nil
}

func (g *generator) schema(t reflect.Type, mode tagMode) (jsonschema.Schema, error) {
	opts := []func(*jsonschema.ReflectContext){
		jsonschema.DefinitionsPrefix(componentsPrefix),
		jsonschema.CollectDefinitions(g.collect),
		jsonschema.InterceptDefName(g.defName),
		jsonschema.InterceptSchema(g.enumHook),
		jsonschema.InterceptNullability(dropFalseNullability(mode)),
		func(rc *jsonschema.ReflectContext) { rc.EnvelopNullability = true },
	}
	switch mode {
	case queryMode:
		opts = append(opts, jsonschema.PropertyNameTag("query"), jsonschema.InlineRefs, jsonschema.InterceptProp(queryProp))
	case bodyMode:
		opts = append(opts, jsonschema.RootRef, jsonschema.InterceptProp(bodyProp))
	case jsonMode:
		opts = append(opts, jsonschema.RootRef, jsonschema.InterceptProp(responseProp))
	}
	s, err := g.reflector.Reflect(reflect.New(t).Elem().Interface(), opts...)
	if err != nil {
		return s, fmt.Errorf("schema of %s: %w", describe(t), err)
	}
	clashes := g.clashes
	g.clashes = nil
	return s, errors.Join(clashes...)
}

func (g *generator) defName(t reflect.Type, def string) string {
	name := schemaName(t, def)
	if prev, taken := g.owners[name]; taken && prev != t {
		g.clashes = append(g.clashes, fmt.Errorf("types %s and %s would share the schema name %s", describe(prev), describe(t), name))
		return name
	}
	g.owners[name] = t
	return name
}

func schemaName(t reflect.Type, def string) string {
	if strings.Contains(t.Name(), "[") {
		return def
	}
	return strings.ToUpper(t.Name()[:1]) + t.Name()[1:]
}

func tagUnion(s *jsonschema.Schema, t reflect.Type) error {
	u := unionOf(t)
	mapping := map[string]string{}
	for _, m := range unionMembers(u) {
		value, err := memberTag(m, u.UnionTag())
		if err != nil {
			return err
		}
		mapping[value] = componentsPrefix + schemaName(m, "")
	}
	s.Type = nil
	s.Properties = nil
	s.WithExtraPropertiesItem("discriminator", map[string]any{"propertyName": u.UnionTag(), "mapping": mapping})
	return nil
}

func (g *generator) enumHook(p jsonschema.InterceptSchemaParams) (bool, error) {
	if !p.Processed || !p.Value.IsValid() {
		return false, nil
	}
	t := p.Value.Type()
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() == reflect.Struct && implements(t, typeOfUnion) && len(p.Schema.OneOf) > 0 {
		return false, tagUnion(p.Schema, t)
	}
	if values, ok := g.enums[typeKey{pkg: t.PkgPath(), name: t.Name()}]; ok && t.Kind() == reflect.String {
		p.Schema.Enum = slices.Clone(values)
	}
	return false, nil
}

func dropFalseNullability(mode tagMode) jsonschema.InterceptNullabilityFunc {
	return func(p jsonschema.InterceptNullabilityParams) {
		if !p.NullAdded {
			return
		}
		if mode == queryMode || (p.Type.Kind() == reflect.Slice && p.Type != typeOfBytes) {
			p.Schema.RemoveType(jsonschema.Null)
		}
	}
}

const maxWordsExtension = "x-max-words"

func queryProp(p jsonschema.InterceptPropParams) error {
	if !p.Processed {
		return nil
	}
	words, tagged := p.Field.Tag.Lookup("maxWords")
	if !tagged {
		return nil
	}
	limit, err := strconv.Atoi(words)
	if err != nil {
		return fmt.Errorf("query parameter %s: maxWords %q is not a number", p.Name, words)
	}
	p.PropertySchema.WithExtraPropertiesItem(maxWordsExtension, limit)
	return nil
}

func bodyProp(p jsonschema.InterceptPropParams) error {
	if p.Processed {
		dropSiblingTypes(p.PropertySchema)
	}
	return nil
}

func responseProp(p jsonschema.InterceptPropParams) error {
	if p.Processed {
		dropSiblingTypes(p.PropertySchema)
		return nil
	}
	_, options, _ := strings.Cut(p.Field.Tag.Get("json"), ",")
	if strings.Contains(options, "omit") || slices.Contains(p.ParentSchema.Required, p.Name) {
		return nil
	}
	p.ParentSchema.Required = append(p.ParentSchema.Required, p.Name)
	return nil
}

func (g *generator) collect(name string, s jsonschema.Schema) {
	encoded, err := json.Marshal(s)
	if err != nil {
		g.clashes = append(g.clashes, fmt.Errorf("encode schema %s: %w", name, err))
		return
	}
	if prev, seen := g.encoded[name]; seen && !bytes.Equal(prev, encoded) {
		g.clashes = append(g.clashes, fmt.Errorf("schema %s is described two ways: a type used as both a request body and a response needs one shape", name))
	}
	g.encoded[name] = encoded
	g.schemas[name] = s
}

func dropSiblingTypes(s *jsonschema.Schema) {
	if len(s.AnyOf) == 0 {
		return
	}
	s.Type = nil
	for _, option := range s.AnyOf {
		if option.TypeObject != nil && option.TypeObject.Ref != nil {
			option.TypeObject.Type = nil
		}
	}
}

func (g *generator) problem() error {
	if _, err := g.schema(reflect.TypeFor[httpserver.Problem](), jsonMode); err != nil {
		return err
	}
	s := g.schemas[problemName]
	if _, ok := s.Properties["code"]; !ok {
		return fmt.Errorf("the %s schema has no code property", problemName)
	}
	catalog := apierror.Catalog()
	var names []string
	for _, c := range catalog {
		names = append(names, c.Spellings()...)
	}
	s.Properties["code"] = codeSchema(names)
	g.schemas[problemName] = s
	g.schemas[codeKindsName] = codeKindsSchema(catalog)
	return nil
}

func codeKindsSchema(catalog []apierror.Code) jsonschema.Schema {
	var s jsonschema.Schema
	s.AddType(jsonschema.Object)
	s.Properties = map[string]jsonschema.SchemaOrBool{}
	for _, c := range catalog {
		var kind jsonschema.Schema
		kind.AddType(jsonschema.String)
		value := any(c.Kind().String())
		kind.Const = &value
		for _, name := range c.Spellings() {
			s.Properties[name] = kind.ToSchemaOrBool()
			s.Required = append(s.Required, name)
		}
	}
	return s
}

func codeSchema(names []string) jsonschema.SchemaOrBool {
	var s jsonschema.Schema
	s.AddType(jsonschema.String)
	for _, name := range names {
		s.Enum = append(s.Enum, name)
	}
	return s.ToSchemaOrBool()
}

func Extends(component string, extra jsonschema.Schema) jsonschema.Schema {
	base := refTo(component)
	var s jsonschema.Schema
	s.AllOf = []jsonschema.SchemaOrBool{base.ToSchemaOrBool(), extra.ToSchemaOrBool()}
	return s
}

func refTo(name string) jsonschema.Schema {
	ref := componentsPrefix + name
	return jsonschema.Schema{Ref: &ref}
}
