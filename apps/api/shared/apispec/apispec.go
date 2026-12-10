package apispec

import (
	"altune/api/shared/apierror"
	"net/http"
	"reflect"

	"github.com/go-chi/chi/v5"
)

const minUnionMembers = 2

type Union interface {
	UnionTag() string
	JSONSchemaOneOf() []any
}

type Option func(*operation)

type operation struct {
	method         string
	media          string
	body           reflect.Type
	query          reflect.Type
	events         reflect.Type
	responses      []response
	codes          []apierror.Code
	public         bool
	noBody         bool
	idempotencyMax int64
}

type response struct {
	status int
	typ    reflect.Type
}

type registered struct {
	http.Handler
	op operation
}

func Body[T any]() Option {
	return func(o *operation) { o.body = reflect.TypeFor[T]() }
}

func Query[T any]() Option {
	return func(o *operation) { o.query = reflect.TypeFor[T]() }
}

func IdempotencyKey(maxLength int) Option {
	return func(o *operation) { o.idempotencyMax = int64(maxLength) }
}

func Returns[T any](status int) Option {
	return func(o *operation) {
		o.responses = append(o.responses, response{status: status, typ: reflect.TypeFor[T]()})
	}
}

func Events[T Union]() Option {
	return func(o *operation) { o.events = reflect.TypeFor[T]() }
}

func NoBody() Option {
	return func(o *operation) { o.noBody = true }
}

func Frame[T any]() Option {
	return func(o *operation) { o.events = reflect.TypeFor[T]() }
}

func Public() Option {
	return func(o *operation) { o.public = true }
}

func Status(status int) Option {
	return func(o *operation) { o.responses = append(o.responses, response{status: status}) }
}

func Errors(codes ...apierror.Code) Option {
	return func(o *operation) { o.codes = append(o.codes, codes...) }
}

func Get(r chi.Router, pattern string, h http.HandlerFunc, opts ...Option) {
	mount(r, http.MethodGet, pattern, h, "", opts)
}

func Post(r chi.Router, pattern string, h http.HandlerFunc, opts ...Option) {
	mount(r, http.MethodPost, pattern, h, "", opts)
}

func Put(r chi.Router, pattern string, h http.HandlerFunc, opts ...Option) {
	mount(r, http.MethodPut, pattern, h, "", opts)
}

func Patch(r chi.Router, pattern string, h http.HandlerFunc, opts ...Option) {
	mount(r, http.MethodPatch, pattern, h, "", opts)
}

func Delete(r chi.Router, pattern string, h http.HandlerFunc, opts ...Option) {
	mount(r, http.MethodDelete, pattern, h, "", opts)
}

func Stream(r chi.Router, pattern string, h http.HandlerFunc, media string, opts ...Option) {
	mount(r, http.MethodGet, pattern, h, media, opts)
}

func mount(r chi.Router, method, pattern string, h http.Handler, media string, opts []Option) {
	op := operation{method: method, media: media}
	for _, opt := range opts {
		opt(&op)
	}
	r.Method(method, pattern, &registered{Handler: h, op: op})
}
