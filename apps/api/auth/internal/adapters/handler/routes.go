package handler

import (
	"altune/api/auth/internal/domain"
	"altune/api/auth/internal/ports"
	"altune/api/auth/internal/service"
	"altune/api/shared/apispec"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/requestuser"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
)

const (
	maxBodyBytes  = 64 << 10
	jwksCacheSecs = "public, max-age=600"
	corsMaxAge    = "86400"
)

type Limits struct {
	SignIn httpserver.RateLimit
	SignUp httpserver.RateLimit
	Reset  httpserver.RateLimit
	Verify httpserver.RateLimit
}

type Handler struct {
	svc     *service.Service
	cookies sessionCookies
	signIn  ports.Limiter
	signUp  ports.Limiter
	reset   ports.Limiter
	verify  ports.Limiter
}

var errServiceRequired = errors.New("auth: the handler needs a service and a clock")

func New(svc *service.Service, limits Limits, now clock.Func) (*Handler, error) {
	if svc == nil || now == nil {
		return nil, errServiceRequired
	}
	return &Handler{
		svc:     svc,
		cookies: sessionCookies{inactivity: svc.Settings.SessionInactivity},
		signIn:  httpserver.MustNewUserRateLimiter(limits.SignIn, now),
		signUp:  httpserver.MustNewUserRateLimiter(limits.SignUp, now),
		reset:   httpserver.MustNewUserRateLimiter(limits.Reset, now),
		verify:  httpserver.MustNewUserRateLimiter(limits.Verify, now),
	}, nil
}

func SpecRoutes() http.Handler {
	return (&Handler{}).Routes()
}

func failures(statuses ...int) []apispec.Option {
	options := make([]apispec.Option, len(statuses))
	for i, status := range statuses {
		options[i] = apispec.Returns[errorBody](status)
	}
	return options
}

const (
	rateSignIn        = "sign-in"
	rateSignUp        = "sign-up"
	ratePasswordReset = "password-reset"
	rateVerify        = "verify"
)

type contract struct {
	level apispec.AuthLevel
	rate  string
	write apispec.WriteKind
}

func declared(c contract, failed []apispec.Option, options ...apispec.Option) []apispec.Option {
	always := []apispec.Option{
		apispec.Auth(c.level), apispec.Rate(c.rate), apispec.Write(c.write),
		apispec.Returns[errorBody](http.StatusServiceUnavailable),
	}
	return append(append(always, options...), failed...)
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(cors)
	apispec.Post(r, "/token", h.token, declared(contract{apispec.AuthPublic, rateSignIn, apispec.WriteOnce},
		failures(http.StatusBadRequest, http.StatusTooManyRequests),
		apispec.Query[tokenQuery](), apispec.Body[tokenRequest](), apispec.Returns[tokenBody](http.StatusOK))...)
	apispec.Post(r, "/signup", h.signUpHandler, declared(contract{apispec.AuthPublic, rateSignUp, apispec.WriteOnce},
		failures(http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusTooManyRequests),
		apispec.Query[redirectQuery](), apispec.Body[signUpRequest](), apispec.Returns[signUpResponse](http.StatusOK))...)
	apispec.Post(r, "/recover", h.recoverHandler, declared(contract{apispec.AuthPublic, ratePasswordReset, apispec.WriteOnce},
		failures(http.StatusBadRequest, http.StatusTooManyRequests),
		apispec.Query[redirectQuery](), apispec.Body[recoverRequest](), apispec.Returns[emptyBody](http.StatusOK))...)
	apispec.Get(r, "/user", h.getUser, declared(contract{level: apispec.AuthUser, rate: apispec.RateNone},
		failures(http.StatusUnauthorized, http.StatusForbidden),
		apispec.Returns[userBody](http.StatusOK))...)
	apispec.Put(r, "/user", h.putUser, declared(contract{apispec.AuthUser, apispec.RateNone, apispec.WriteNatural},
		failures(http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusUnprocessableEntity),
		apispec.Body[updateUserRequest](), apispec.Returns[userBody](http.StatusOK))...)
	apispec.Post(r, "/logout", h.logout, declared(contract{apispec.AuthUser, apispec.RateNone, apispec.WriteNatural},
		failures(http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden),
		apispec.Query[logoutQuery](), apispec.NoBody(), apispec.Status(http.StatusNoContent))...)
	apispec.Get(r, "/authorize", h.authorize, declared(contract{level: apispec.AuthPublic, rate: apispec.RateNone},
		failures(http.StatusBadRequest),
		apispec.Query[authorizeQuery](), apispec.Status(http.StatusFound))...)
	apispec.Get(r, "/callback", h.callback, declared(contract{level: apispec.AuthPublic, rate: apispec.RateNone},
		failures(http.StatusBadRequest),
		apispec.Query[callbackQuery](), apispec.Status(http.StatusFound))...)
	apispec.Get(r, "/verify", h.verifyLink, declared(contract{level: apispec.AuthPublic, rate: rateVerify},
		failures(http.StatusBadRequest, http.StatusTooManyRequests),
		apispec.Query[verifyLinkQuery](), apispec.Status(http.StatusSeeOther))...)
	apispec.Post(r, "/verify", h.verifyPost, declared(contract{apispec.AuthPublic, rateVerify, apispec.WriteOnce},
		failures(http.StatusBadRequest, http.StatusForbidden, http.StatusTooManyRequests),
		apispec.Body[verifyRequest](), apispec.Returns[tokenBody](http.StatusOK))...)
	apispec.Get(r, "/.well-known/jwks.json", h.jwks, declared(contract{level: apispec.AuthPublic, rate: apispec.RateNone},
		failures(http.StatusInternalServerError),
		apispec.Returns[jwksBody](http.StatusOK))...)
	return r
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if w.Header().Get("Access-Control-Allow-Origin") != "" {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Add("Vary", "Access-Control-Request-Headers")
		if r.Method != http.MethodOptions {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, OPTIONS")
		if requested := r.Header.Get("Access-Control-Request-Headers"); requested != "" {
			w.Header().Set("Access-Control-Allow-Headers", requested)
		}
		w.Header().Set("Access-Control-Max-Age", corsMaxAge)
		w.WriteHeader(http.StatusNoContent)
	})
}

func decode[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var out T
	body := http.MaxBytesReader(w, r.Body, maxBodyBytes)
	var raw json.RawMessage
	if err := json.NewDecoder(body).Decode(&raw); err != nil {
		return out, decodeFailure(err)
	}
	if string(raw) == "null" {
		return out, badJSON()
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, decodeFailure(err)
	}
	return out, nil
}

func decodeFailure(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return rejectBody("Request body is too large")
	}
	return badJSON()
}

func clientOf(r *http.Request) service.Client {
	return service.Client{UserAgent: r.UserAgent(), IP: requestuser.ClientKey(r)}
}

func bearer(r *http.Request) string {
	header := r.Header.Get("Authorization")
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

func (h *Handler) allow(w http.ResponseWriter, limiter ports.Limiter, kind domain.Kind, keys ...string) bool {
	for _, key := range keys {
		if ok, wait := limiter.Allow(key); !ok {
			writeRateLimited(w, kind, wait)
			return false
		}
	}
	return true
}

func verifyKeys(r *http.Request, email string) []string {
	if strings.TrimSpace(email) == "" {
		return []string{ipKey(r)}
	}
	return []string{ipKey(r), accountKey(email)}
}

func ipKey(r *http.Request) string { return "ip:" + requestuser.ClientKey(r) }

func accountKey(email string) string { return "acct:" + strings.ToLower(strings.TrimSpace(email)) }

func credentialKey(r *http.Request, grant, secret string) string {
	if secret == "" {
		return ipKey(r)
	}
	sum := sha256.Sum256([]byte(secret))
	return grant + ":" + hex.EncodeToString(sum[:8])
}

func (h *Handler) token(w http.ResponseWriter, r *http.Request) {
	switch GrantTypeName(httpserver.QueryString(r, "grant_type")) {
	case GrantTypeNamePassword:
		h.passwordGrant(w, r)
	case GrantTypeNameRefreshToken:
		h.refreshGrant(w, r)
	case GrantTypeNamePKCE:
		h.codeGrant(w, r)
	default:
		writeError(w, r, domain.Reject(domain.KindInvalidCredentials, "unsupported_grant_type"))
	}
}

func (h *Handler) passwordGrant(w http.ResponseWriter, r *http.Request) {
	in, err := decode[tokenRequest](w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if !h.allow(w, h.signIn, domain.KindRateLimited, ipKey(r), accountKey(in.Email)) {
		return
	}
	grant, err := h.svc.Credentials.SignInPassword(r.Context(), in.Email, in.Password, clientOf(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.cookies.writeGrant(w, r, grant)
}

func (h *Handler) refreshGrant(w http.ResponseWriter, r *http.Request) {
	in, err := decode[tokenRequest](w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	token, err := refreshTokenOf(r, in.RefreshToken)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if !h.allow(w, h.signIn, domain.KindRateLimited, credentialKey(r, "refresh", token)) {
		return
	}
	grant, err := h.svc.Sessions.Refresh(r.Context(), token, clientOf(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.cookies.writeGrant(w, r, grant)
}

func (h *Handler) codeGrant(w http.ResponseWriter, r *http.Request) {
	in, err := decode[tokenRequest](w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if !h.allow(w, h.signIn, domain.KindRateLimited, credentialKey(r, "code", in.AuthCode)) {
		return
	}
	grant, err := h.svc.OAuth.ExchangeCode(r.Context(), in.AuthCode, in.CodeVerifier, clientOf(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.cookies.writeGrant(w, r, grant)
}

func (h *Handler) signUpHandler(w http.ResponseWriter, r *http.Request) {
	in, err := decode[signUpRequest](w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if !h.allow(w, h.signUp, domain.KindRateLimited, ipKey(r), accountKey(in.Email)) {
		return
	}
	challenge, err := service.ParseChallenge(in.CodeChallenge, in.CodeChallengeMethod)
	if err != nil {
		writeError(w, r, err)
		return
	}
	result, err := h.svc.SignUps.SignUp(r.Context(), service.SignUpInput{
		Email: in.Email, Password: in.Password, Data: domain.Metadata(in.Data), Challenge: challenge, RedirectTo: httpserver.QueryString(r, "redirect_to"),
	}, clientOf(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	if result.Grant != nil {
		h.cookies.writeGrant(w, r, *result.Grant)
		return
	}
	writeJSON(w, http.StatusOK, toUserBody(result.User))
}

func (h *Handler) recoverHandler(w http.ResponseWriter, r *http.Request) {
	in, err := decode[recoverRequest](w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if !h.allow(w, h.reset, domain.KindEmailRateLimited, ipKey(r), accountKey(in.Email)) {
		return
	}
	challenge, err := service.ParseChallenge(in.CodeChallenge, in.CodeChallengeMethod)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := h.svc.Recovery.Recover(r.Context(), in.Email, challenge, httpserver.QueryString(r, "redirect_to")); err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte("{}\n"))
}

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request) {
	caller, err := h.svc.Account.Authenticate(r.Context(), bearer(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserBody(caller.User))
}

func (h *Handler) putUser(w http.ResponseWriter, r *http.Request) {
	caller, err := h.svc.Account.Authenticate(r.Context(), bearer(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	in, err := decode[updateUserRequest](w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	user, err := h.svc.Account.UpdateUser(r.Context(), caller, service.UpdateInput{Email: in.Email, Password: in.Password, Data: domain.Metadata(in.Data)})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserBody(user))
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	scope, err := service.ParseScope(httpserver.QueryString(r, "scope"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := clearRefreshCookieFor(w, r, scope); err != nil {
		writeError(w, r, err)
		return
	}
	caller, err := h.svc.Account.Authenticate(r.Context(), bearer(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := h.svc.Account.Logout(r.Context(), caller, scope); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) authorize(w http.ResponseWriter, r *http.Request) {
	challenge, err := service.ParseChallenge(httpserver.QueryString(r, "code_challenge"), httpserver.QueryString(r, "code_challenge_method"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	target, err := h.svc.OAuth.Authorize(r.Context(), httpserver.QueryString(r, "provider"), challenge, httpserver.QueryString(r, "redirect_to"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (h *Handler) callback(w http.ResponseWriter, r *http.Request) {
	target, err := h.svc.OAuth.Callback(r.Context(), service.CallbackInput{
		State:            httpserver.QueryString(r, "state"),
		Code:             httpserver.QueryString(r, "code"),
		ProviderError:    httpserver.QueryString(r, "error"),
		ProviderErrorMsg: httpserver.QueryString(r, "error_description"),
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (h *Handler) verifyLink(w http.ResponseWriter, r *http.Request) {
	if !h.allow(w, h.verify, domain.KindRateLimited, ipKey(r)) {
		return
	}
	result, err := h.svc.Verification.VerifyLink(r.Context(), service.VerifyInput{
		Type:       httpserver.QueryString(r, "type"),
		Token:      httpserver.QueryString(r, "token"),
		RedirectTo: httpserver.QueryString(r, "redirect_to"),
	}, clientOf(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	http.Redirect(w, r, result.URL, http.StatusSeeOther)
}

func (h *Handler) verifyPost(w http.ResponseWriter, r *http.Request) {
	in, err := decode[verifyRequest](w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if !h.allow(w, h.verify, domain.KindRateLimited, verifyKeys(r, in.Email)...) {
		return
	}
	grant, err := h.svc.Verification.VerifyToken(r.Context(), service.VerifyInput{
		Type: string(in.Type), Token: in.Token, TokenHash: in.TokenHash, Email: in.Email, RedirectTo: in.RedirectTo,
	}, clientOf(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.cookies.writeGrant(w, r, grant)
}

func (h *Handler) jwks(w http.ResponseWriter, r *http.Request) {
	raw, err := h.svc.PublicKeys()
	if err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", jwksCacheSecs)
	_, _ = w.Write(raw)
}
