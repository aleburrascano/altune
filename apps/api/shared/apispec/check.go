package apispec

import (
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/swaggest/jsonschema-go"
)

type tagMode int

const (
	jsonMode tagMode = iota
	bodyMode
	queryMode
)

var (
	jsonTagKeys  = []string{"json", "const", "default", "minimum", "maximum", "format"}
	bodyTagKeys  = []string{"json", "required", "default", "minimum", "maximum", "minLength", "format"}
	queryTagKeys = []string{"query", "required", "default", "minimum", "maximum", "maxLength", "maxWords", "format", "description"}
	jsonOptions  = []string{"omitempty", "omitzero"}

	typeOfTime     = reflect.TypeFor[time.Time]()
	typeOfUUID     = reflect.TypeFor[uuid.UUID]()
	typeOfBytes    = reflect.TypeFor[[]byte]()
	typeOfJSON     = reflect.TypeFor[json.Marshaler]()
	typeOfText     = reflect.TypeFor[encoding.TextMarshaler]()
	typeOfTextBack = reflect.TypeFor[encoding.TextUnmarshaler]()
	typeOfExposer  = reflect.TypeFor[jsonschema.Exposer]()
	typeOfRaw      = reflect.TypeFor[jsonschema.RawExposer]()
	typeOfUnion    = reflect.TypeFor[Union]()
)

type typeKey struct {
	pkg  string
	name string
}

type checker struct {
	mode    tagMode
	seen    map[reflect.Type]bool
	strings map[typeKey]bool
	errs    []error
}

func newChecker(mode tagMode, strs map[typeKey]bool) *checker {
	return &checker{mode: mode, seen: map[reflect.Type]bool{}, strings: strs}
}

func describe(t reflect.Type) string {
	if t.Name() != "" && t.PkgPath() != "" {
		return t.PkgPath() + "." + t.Name()
	}
	return t.String()
}

func implements(t, iface reflect.Type) bool {
	return t.Implements(iface) || reflect.PointerTo(t).Implements(iface)
}

func (c *checker) fail(format string, args ...any) {
	c.errs = append(c.errs, fmt.Errorf(format, args...))
}

func (c *checker) check(t reflect.Type, where string) {
	if c.seen[t] {
		return
	}
	c.seen[t] = true
	switch {
	case implements(t, typeOfUnion):
		c.checkUnion(t, where)
		return
	case implements(t, typeOfExposer), implements(t, typeOfRaw):
		return
	case t == typeOfTime, t == typeOfUUID, t == typeOfBytes, t == reflect.PointerTo(typeOfTime):
		return
	case implements(t, typeOfJSON):
		c.fail("%s: type %s has a custom MarshalJSON and no JSONSchema method, so give it an explicit schema", where, describe(t))
		return
	case implements(t, typeOfText):
		if !implements(t, typeOfTextBack) {
			c.fail("%s: type %s has a MarshalText and no UnmarshalText, so its schema cannot be derived", where, describe(t))
		}
		return
	}
	c.checkKind(t, where)
}

func (c *checker) checkUnion(t reflect.Type, where string) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	u := unionOf(t)
	members := unionMembers(u)
	if len(members) < minUnionMembers {
		c.fail("%s: union %s lists %d members, and a union needs at least %d", where, describe(t), len(members), minUnionMembers)
	}
	seen := map[string]reflect.Type{}
	for _, m := range members {
		c.check(m, where)
		value, err := memberTag(m, u.UnionTag())
		if err != nil {
			c.fail("%s: union %s: %w", where, describe(t), err)
			continue
		}
		if prev, dup := seen[value]; dup {
			c.fail("%s: union %s: members %s and %s share the tag value %q", where, describe(t), describe(prev), describe(m), value)
		}
		seen[value] = m
	}
}

func unionOf(t reflect.Type) Union {
	return reflect.New(t).Interface().(Union)
}

func unionMembers(u Union) []reflect.Type {
	var out []reflect.Type
	for _, m := range u.JSONSchemaOneOf() {
		t := reflect.TypeOf(m)
		for t != nil && t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		out = append(out, t)
	}
	return out
}

func memberTag(t reflect.Type, property string) (string, error) {
	if t == nil || t.Kind() != reflect.Struct {
		return "", errors.New("a member is not a struct")
	}
	for i := range t.NumField() {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name != property {
			continue
		}
		value, ok := f.Tag.Lookup("const")
		if !ok || value == "" {
			return "", fmt.Errorf("member %s has no const tag on its %q field", describe(t), property)
		}
		return value, nil
	}
	return "", fmt.Errorf("member %s has no %q field", describe(t), property)
}

func (c *checker) checkKind(t reflect.Type, where string) {
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Array:
		c.check(t.Elem(), where)
	case reflect.Map:
		if t.Key().Kind() != reflect.String {
			c.fail("%s: map type %s has a non-string key", where, describe(t))
		}
		c.check(t.Elem(), where)
	case reflect.Struct:
		c.checkStruct(t)
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
	case reflect.String:
		if t.PkgPath() != "" {
			c.strings[typeKey{pkg: t.PkgPath(), name: t.Name()}] = true
		}
	case reflect.Invalid, reflect.Uintptr, reflect.Complex64, reflect.Complex128, reflect.Chan,
		reflect.Func, reflect.Interface, reflect.UnsafePointer:
		c.fail("%s: Go kind %s of %s has no schema", where, t.Kind(), describe(t))
	}
}

func (c *checker) checkStruct(t reflect.Type) {
	for i := range t.NumField() {
		f := t.Field(i)
		where := describe(t) + "." + f.Name
		if !f.IsExported() {
			continue
		}
		if c.checkTags(f, where) {
			continue
		}
		c.check(f.Type, where)
		if c.mode == queryMode {
			c.checkQueryField(f, where)
		}
	}
}

func (c *checker) checkTags(f reflect.StructField, where string) bool {
	keys, err := tagKeys(f.Tag)
	if err != nil {
		c.fail("%s: %w", where, err)
		return true
	}
	allowed, nameKey := jsonTagKeys, "json"
	switch c.mode {
	case queryMode:
		allowed, nameKey = queryTagKeys, "query"
	case bodyMode:
		allowed = bodyTagKeys
	case jsonMode:
	}
	for _, key := range keys {
		if !slices.Contains(allowed, key) {
			c.fail("%s: unknown tag %q", where, key)
		}
	}
	value, tagged := f.Tag.Lookup(nameKey)
	name, options, _ := strings.Cut(value, ",")
	if name == "-" && options == "" {
		return true
	}
	if !tagged && (!f.Anonymous || c.mode == queryMode) {
		c.fail("%s: exported field has no %s tag, so its wire name is undefined", where, nameKey)
	}
	if c.mode != queryMode {
		c.checkOptions(options, where)
	}
	return false
}

func (c *checker) checkOptions(options, where string) {
	if options == "" {
		return
	}
	for _, option := range strings.Split(options, ",") {
		if !slices.Contains(jsonOptions, option) {
			c.fail("%s: unknown json option %q", where, option)
		}
	}
}

func (c *checker) checkQueryField(f reflect.StructField, where string) {
	t := f.Type
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice {
		t = t.Elem()
	}
	if t.Kind() == reflect.Struct || t.Kind() == reflect.Map {
		c.fail("%s: a query parameter is a scalar or a list of scalars, not %s", where, describe(f.Type))
	}
}

func (c *checker) err() error { return errors.Join(c.errs...) }

func tagKeys(tag reflect.StructTag) ([]string, error) {
	var keys []string
	rest := string(tag)
	for rest != "" {
		rest = strings.TrimLeft(rest, " ")
		name, after, found := strings.Cut(rest, ":")
		if !found || name == "" || strings.ContainsAny(name, " \"") || !strings.HasPrefix(after, `"`) {
			return nil, fmt.Errorf("malformed struct tag %q", string(tag))
		}
		end := quotedEnd(after)
		if end < 0 {
			return nil, fmt.Errorf("malformed struct tag %q", string(tag))
		}
		keys = append(keys, name)
		rest = after[end:]
	}
	return keys, nil
}

func quotedEnd(s string) int {
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '"':
			if _, err := strconv.Unquote(s[:i+1]); err != nil {
				return -1
			}
			return i + 1
		}
	}
	return -1
}
