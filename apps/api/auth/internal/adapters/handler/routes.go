package handler

import (
	"altune/api/auth/internal/domain"
	"altune/api/auth/internal/ports"
	"altune/api/auth/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/httpserver"
	"altune/api/shared/requestuser"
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
	svc    *service.Service
	signIn ports.Limiter
	signUp ports.Limiter
	reset  ports.Limiter
	verify ports.Limiter
}

var errServiceRequired = errors.New("auth: the handler needs a service and a clock")

func New(svc *service.Service, limits Limits, now clock.Func) (*Handler, error) {
	if svc == nil || now == nil {
		return nil, errServiceRequired
	}
	return &Handler{
		svc:    svc,
		signIn: httpserver.MustNewUserRateLimiter(limits.SignIn, now),
		signUp: httpserver.MustNewUserRateLimiter(limits.SignUp, now),
		reset:  httpserver.MustNewUserRateLimiter(limits.Reset, now),
		verify: httpserver.MustNewUserRateLimiter(limits.Verify, now),
	}, nil
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(cors)
	r.Post("/token", h.token)
	r.Post("/signup", h.signUpHandler)
	r.Post("/recover", h.recoverHandler)
	r.Get("/user", h.getUser)
	r.Put("/user", h.putUser)
	r.Post("/logout", h.logout)
	r.Get("/authorize", h.authorize)
	r.Get("/callback", h.callback)
	r.Get("/verify", h.verifyLink)
	r.Post("/verify", h.verifyPost)
	r.Get("/.well-known/jwks.json", h.jwks)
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
	if err := json.NewDecoder(body).Decode(&out); err != nil {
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

func (h *Handler) token(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Query().Get("grant_type") {
	case "password":
		h.passwordGrant(w, r)
	case "refresh_token":
		h.refreshGrant(w, r)
	case "pkce":
		h.codeGrant(w, r)
	default:
		writeError(w, r, domain.Reject(domain.KindInvalidCredentials, "unsupported_grant_type"))
	}
}

func (h *Handler) passwordGrant(w http.ResponseWriter, r *http.Request) {
	in, err := decode[passwordGrantRequest](w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	if !h.allow(w, h.signIn, domain.KindRateLimited, ipKey(r), accountKey(in.Email)) {
		return
	}
	grant, err := h.svc.SignInPassword(r.Context(), in.Email, in.Password, clientOf(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeGrant(w, r, grant)
}

func (h *Handler) refreshGrant(w http.ResponseWriter, r *http.Request) {
	in, err := decode[refreshGrantRequest](w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	token, err := refreshTokenOf(r, in.RefreshToken)
	if err != nil {
		writeError(w, r, err)
		return
	}
	grant, err := h.svc.Refresh(r.Context(), token, clientOf(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeGrant(w, r, grant)
}

func (h *Handler) codeGrant(w http.ResponseWriter, r *http.Request) {
	in, err := decode[codeGrantRequest](w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	grant, err := h.svc.ExchangeCode(r.Context(), in.AuthCode, in.CodeVerifier, clientOf(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeGrant(w, r, grant)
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
	result, err := h.svc.SignUp(r.Context(), service.SignUpInput{
		Email: in.Email, Password: in.Password, Data: in.Data, Challenge: challenge, RedirectTo: r.URL.Query().Get("redirect_to"),
	}, clientOf(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	if result.Grant != nil {
		h.writeGrant(w, r, *result.Grant)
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
	if err := h.svc.Recover(r.Context(), in.Email, challenge, r.URL.Query().Get("redirect_to")); err != nil {
		writeError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte("{}\n"))
}

func (h *Handler) getUser(w http.ResponseWriter, r *http.Request) {
	caller, err := h.svc.Authenticate(r.Context(), bearer(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserBody(caller.User))
}

func (h *Handler) putUser(w http.ResponseWriter, r *http.Request) {
	caller, err := h.svc.Authenticate(r.Context(), bearer(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	in, err := decode[updateUserRequest](w, r)
	if err != nil {
		writeError(w, r, err)
		return
	}
	user, err := h.svc.UpdateUser(r.Context(), caller, service.UpdateInput{Email: in.Email, Password: in.Password, Data: in.Data})
	if err != nil {
		writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserBody(user))
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	scope, err := service.ParseScope(r.URL.Query().Get("scope"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	if wantsCookie(r) && scope != service.ScopeOthers {
		http.SetCookie(w, clearedRefreshCookie())
	}
	caller, err := h.svc.Authenticate(r.Context(), bearer(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	if err := h.svc.Logout(r.Context(), caller, scope); err != nil {
		writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	challenge, err := service.ParseChallenge(q.Get("code_challenge"), q.Get("code_challenge_method"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	target, err := h.svc.Authorize(r.Context(), q.Get("provider"), challenge, q.Get("redirect_to"))
	if err != nil {
		writeError(w, r, err)
		return
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (h *Handler) callback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	target, err := h.svc.Callback(r.Context(), service.CallbackInput{
		State: q.Get("state"), Code: q.Get("code"), ProviderError: q.Get("error"), ProviderErrorMsg: q.Get("error_description"),
	})
	if err != nil {
		writeError(w, r, err)
		return
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (h *Handler) verifyLink(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if !h.allow(w, h.verify, domain.KindRateLimited, ipKey(r)) {
		return
	}
	result, err := h.svc.VerifyLink(r.Context(), service.VerifyInput{
		Type: q.Get("type"), Token: q.Get("token"), RedirectTo: q.Get("redirect_to"),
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
	grant, err := h.svc.VerifyToken(r.Context(), service.VerifyInput{
		Type: in.Type, Token: in.Token, TokenHash: in.TokenHash, Email: in.Email, RedirectTo: in.RedirectTo,
	}, clientOf(r))
	if err != nil {
		writeError(w, r, err)
		return
	}
	h.writeGrant(w, r, grant)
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
