package service

import (
	"altune/go-api/internal/auth/internal/domain"
	"altune/go-api/internal/auth/internal/ports"
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func (s *Service) hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("auth: hash password: %w", err)
	}
	return string(hash), nil
}

type VerifyInput struct {
	Type       string
	Token      string
	TokenHash  string
	Email      string
	RedirectTo string
}

const linkInvalid = "Email link is invalid or has expired"

func kindsFor(verifyType string) ([]domain.OneTimeKind, error) {
	switch verifyType {
	case typeSignup:
		return []domain.OneTimeKind{domain.OneTimeConfirmation}, nil
	case typeRecovery:
		return []domain.OneTimeKind{domain.OneTimeRecovery}, nil
	case typeEmail:
		return []domain.OneTimeKind{domain.OneTimeConfirmation, domain.OneTimeRecovery}, nil
	}
	return nil, rejectValidation("Unsupported verification type")
}

func (s *Service) consume(ctx context.Context, tx ports.Tx, hash domain.TokenHash, verifyType string) (domain.User, domain.OneTimeKind, error) {
	kinds, err := kindsFor(verifyType)
	if err != nil {
		return domain.User{}, "", err
	}
	token, err := findOneTime(ctx, tx, kinds, hash)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, "", domain.Reject(domain.KindOTPExpired, linkInvalid)
	}
	if err != nil {
		return domain.User{}, "", fmt.Errorf("find one-time token: %w", err)
	}
	user, err := s.loadUser(ctx, tx, token.UserID)
	if err != nil {
		return domain.User{}, "", err
	}
	if user.Banned(s.Now()) {
		return domain.User{}, "", domain.Reject(domain.KindBanned, "User is banned")
	}
	sentAt := user.RecoverySentAt
	if token.Kind == domain.OneTimeConfirmation {
		sentAt = user.ConfirmationSentAt
	}
	if sentAt == nil || s.Now().After(sentAt.Add(s.Settings.OTPTTL)) {
		return domain.User{}, "", domain.Reject(domain.KindOTPExpired, linkInvalid)
	}
	if token.Kind == domain.OneTimeConfirmation {
		user, err = s.confirm(ctx, tx, user)
		return user, token.Kind, err
	}
	user, err = s.recovered(ctx, tx, user)
	return user, token.Kind, err
}

func findOneTime(ctx context.Context, tx ports.Tx, kinds []domain.OneTimeKind, hash domain.TokenHash) (domain.OneTimeToken, error) {
	candidates := []domain.TokenHash{hash}
	if !strings.HasPrefix(string(hash), pkcePrefix) {
		candidates = append(candidates, domain.TokenHash(pkcePrefix+string(hash)))
	}
	for _, kind := range kinds {
		for _, candidate := range candidates {
			token, err := tx.OneTimeTokens().ByHash(ctx, kind, candidate)
			if !errors.Is(err, domain.ErrNotFound) {
				return token, err
			}
		}
	}
	return domain.OneTimeToken{}, domain.ErrNotFound
}

func (s *Service) recovered(ctx context.Context, tx ports.Tx, user domain.User) (domain.User, error) {
	user.RecoveryToken = ""
	if err := tx.Users().Save(ctx, user); err != nil {
		return user, fmt.Errorf("clear recovery token: %w", err)
	}
	if err := tx.OneTimeTokens().ClearForUser(ctx, user.ID); err != nil {
		return user, fmt.Errorf("clear one-time tokens: %w", err)
	}
	if user.Confirmed() {
		return user, nil
	}
	user.PasswordHash = ""
	return s.confirm(ctx, tx, user)
}

func (s *Service) VerifyToken(ctx context.Context, in VerifyInput, c Client) (TokenGrant, error) {
	hash, err := s.verifyHash(in)
	if err != nil {
		return TokenGrant{}, err
	}
	var grant TokenGrant
	err = s.Store.Do(ctx, func(tx ports.Tx) error {
		user, _, err := s.consume(ctx, tx, hash, in.Type)
		if err != nil {
			return err
		}
		grant, err = s.issue(ctx, tx, user, domain.MethodOTP, c)
		return err
	})
	if err != nil {
		return TokenGrant{}, wrapStore(err)
	}
	return grant, nil
}

func (s *Service) verifyHash(in VerifyInput) (domain.TokenHash, error) {
	if in.Type == "" {
		return "", rejectValidation("Verify requires a verification type")
	}
	if (in.Token == "") == (in.TokenHash == "") {
		return "", rejectValidation("Verify requires either a token or a token hash")
	}
	if in.TokenHash != "" {
		return hashOnly(in)
	}
	email, err := normalizeEmail(in.Email)
	if err != nil {
		return "", domain.Reject(domain.KindValidation, "Invalid email format")
	}
	return hashOTP(email, in.Token), nil
}

func hashOnly(in VerifyInput) (domain.TokenHash, error) {
	if in.Email != "" || in.RedirectTo != "" {
		return "", rejectValidation("Only the token_hash and type should be provided")
	}
	return domain.TokenHash(in.TokenHash), nil
}

type VerifyRedirect struct {
	URL string
}

func (s *Service) VerifyLink(ctx context.Context, in VerifyInput, c Client) (VerifyRedirect, error) {
	target := s.RedirectTarget(in.RedirectTo)
	if in.Type == "" || in.Token == "" {
		return VerifyRedirect{}, rejectValidation("Verify requires a token and a verification type")
	}
	flow := flowImplicit
	if strings.HasPrefix(in.Token, pkcePrefix) {
		flow = flowPKCE
	}
	var redirect string
	err := s.Store.Do(ctx, func(tx ports.Tx) error {
		user, kind, err := s.consume(ctx, tx, domain.TokenHash(in.Token), in.Type)
		if err != nil {
			return err
		}
		redirect, err = s.linkOutcome(ctx, tx, linkOutcome{user: user, kind: kind, flow: flow, target: target, verifyType: in.Type}, c)
		return err
	})
	if err == nil {
		return VerifyRedirect{URL: redirect}, nil
	}
	var rejection *domain.RejectionError
	if errors.As(err, &rejection) {
		return VerifyRedirect{URL: errorRedirect(target, rejection, flow)}, nil
	}
	return VerifyRedirect{}, wrapStore(err)
}

type linkFlow int

const (
	flowImplicit linkFlow = iota
	flowPKCE
)

type linkOutcome struct {
	user       domain.User
	kind       domain.OneTimeKind
	flow       linkFlow
	target     string
	verifyType string
}

func (s *Service) linkOutcome(ctx context.Context, tx ports.Tx, o linkOutcome, c Client) (string, error) {
	if o.flow == flowPKCE {
		return s.pkceOutcome(ctx, tx, o)
	}
	grant, err := s.issue(ctx, tx, o.user, domain.MethodOTP, c)
	if err != nil {
		return "", err
	}
	return fragmentURL(o.target, grantParams(grant, o.verifyType)), nil
}

func (s *Service) pkceOutcome(ctx context.Context, tx ports.Tx, o linkOutcome) (string, error) {
	flowKind := domain.FlowRecovery
	if o.kind == domain.OneTimeConfirmation {
		flowKind = domain.FlowSignup
	}
	flow, err := tx.Flows().LatestForUser(ctx, o.user.ID, flowKind)
	if errors.Is(err, domain.ErrNotFound) {
		return "", domain.Reject(domain.KindFlowNotFound, "No associated flow state found.")
	}
	if err != nil {
		return "", fmt.Errorf("find flow state: %w", err)
	}
	issued := s.Now().UTC()
	flow.AuthCodeIssuedAt = &issued
	if err := tx.Flows().Save(ctx, flow); err != nil {
		return "", fmt.Errorf("record auth code: %w", err)
	}
	return codeURL(o.target, flow.AuthCode), nil
}

func grantParams(g TokenGrant, verifyType string) url.Values {
	q := url.Values{}
	q.Set("type", verifyType)
	q.Set("access_token", g.AccessToken)
	q.Set("token_type", "bearer")
	q.Set("expires_in", fmt.Sprint(g.ExpiresIn))
	q.Set("expires_at", fmt.Sprint(g.ExpiresAt.Unix()))
	q.Set("refresh_token", string(g.RefreshToken))
	return q
}

const markerParam = "sb"

func fragmentURL(target string, q url.Values) string {
	q.Set(markerParam, "")
	u, err := url.Parse(target)
	if err != nil {
		return target
	}
	u.Fragment = q.Encode()
	return u.String()
}

func codeURL(target string, code domain.AuthCode) string {
	u, err := url.Parse(target)
	if err != nil {
		return target
	}
	q := u.Query()
	q.Set("code", string(code))
	u.RawQuery = q.Encode()
	return u.String()
}

var oauthErrorNames = map[domain.Kind]string{
	domain.KindBanned:         "access_denied",
	domain.KindSignupDisabled: "access_denied",
	domain.KindOTPExpired:     "access_denied",
	domain.KindUnexpected:     "server_error",
}

func errorRedirect(target string, r *domain.RejectionError, flow linkFlow) string {
	u, err := url.Parse(target)
	if err != nil {
		return target
	}
	name, ok := oauthErrorNames[r.Kind]
	if !ok {
		name = "invalid_request"
	}
	frag := url.Values{}
	frag.Set("error", name)
	frag.Set("error_code", string(r.Kind))
	frag.Set("error_description", r.Message)
	if flow == flowPKCE {
		q := u.Query()
		q.Set("error", name)
		q.Set("error_code", string(r.Kind))
		q.Set("error_description", r.Message)
		u.RawQuery = q.Encode()
	}
	frag.Set(markerParam, "")
	u.Fragment = frag.Encode()
	return u.String()
}
