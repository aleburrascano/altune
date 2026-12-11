package apispec

import (
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

type AuthLevel string

const (
	AuthPublic   AuthLevel = "public"
	AuthUser     AuthLevel = "user"
	AuthOperator AuthLevel = "operator"
)

type WriteKind string

const (
	WriteKey     WriteKind = "key"
	WriteNatural WriteKind = "natural"
	WriteOnce    WriteKind = "once"
	WriteNoop    WriteKind = "no-effect"
)

const (
	RateNone = "none"

	bearerScheme    = "bearerAuth"
	bearerFormat    = "JWT"
	operatorRole    = "operator"
	securitySchemeT = "http"
)

var rateClass = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

type securityScheme struct {
	Type         string `json:"type"`
	Scheme       string `json:"scheme"`
	BearerFormat string `json:"bearerFormat"`
}

func bearerSchemes() map[string]securityScheme {
	return map[string]securityScheme{bearerScheme: {Type: securitySchemeT, Scheme: "bearer", BearerFormat: bearerFormat}}
}

func Auth(level AuthLevel) Option {
	return func(o *operation) { o.auth = level }
}

func Rate(class string) Option {
	return func(o *operation) { o.rate = class }
}

func Write(kind WriteKind) Option {
	return func(o *operation) { o.write = kind }
}

func securityFor(level AuthLevel) []map[string][]string {
	switch level {
	case AuthUser:
		return []map[string][]string{{bearerScheme: {}}}
	case AuthOperator:
		return []map[string][]string{{bearerScheme: {operatorRole}}}
	case AuthPublic:
		return []map[string][]string{}
	}
	return []map[string][]string{}
}

func appendsAuthCodes(path string, op operation) bool {
	return op.auth != AuthPublic && !strings.HasPrefix(path, authPrefix)
}

func checkContract(op operation) error {
	var errs []error
	switch op.auth {
	case AuthPublic, AuthUser, AuthOperator:
	case "":
		errs = append(errs, errors.New("declares no Auth, so add Auth(AuthPublic), Auth(AuthUser) or Auth(AuthOperator)"))
	default:
		errs = append(errs, fmt.Errorf("declares the unknown auth level %q", op.auth))
	}
	switch {
	case op.rate == "":
		errs = append(errs, errors.New("declares no Rate, so add Rate with the name of its limit, or Rate(RateNone)"))
	case !rateClass.MatchString(op.rate):
		errs = append(errs, fmt.Errorf("declares the rate class %q, which is not lower-case words joined by hyphens", op.rate))
	}
	return errors.Join(append(errs, checkWrite(op))...)
}

func checkWrite(op operation) error {
	isWrite := op.method != http.MethodGet
	switch {
	case !isWrite && op.write != "":
		return fmt.Errorf("is a read but declares Write(%s)", op.write)
	case !isWrite:
		return nil
	case op.write == "":
		return errors.New("is a write and declares no Write, so add Write(WriteKey), Write(WriteNatural), Write(WriteOnce) or Write(WriteNoop)")
	case op.write != WriteKey && op.write != WriteNatural && op.write != WriteOnce && op.write != WriteNoop:
		return fmt.Errorf("declares the unknown write kind %q", op.write)
	case op.write == WriteKey && op.idempotencyMax == 0:
		return errors.New("declares Write(WriteKey) but no IdempotencyKey, so the key is never read")
	case op.write != WriteKey && op.idempotencyMax > 0:
		return fmt.Errorf("declares IdempotencyKey but Write(%s), so say WriteKey", op.write)
	}
	return nil
}
