package signing

import (
	"altune/go-api/internal/auth/internal/domain"
	"crypto"
	"crypto/ecdsa"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/lestrrat-go/jwx/v2/jwk"
)

type Settings struct {
	Keys   string
	Secret string
	Issuer string
}

type keyPair struct {
	id     string
	public crypto.PublicKey
	method jwt.SigningMethod
	jwk    jwk.Key
}

type Signer struct {
	signingKey crypto.PrivateKey
	signingID  string
	method     jwt.SigningMethod
	verifyKeys map[string]keyPair
	secret     []byte
	issuer     string
}

var errNoKey = errors.New("auth: set AUTH_JWT_KEYS with a private signing key, or AUTH_JWT_SECRET")

func New(s Settings) (*Signer, error) {
	signer := &Signer{verifyKeys: map[string]keyPair{}, secret: []byte(s.Secret), issuer: s.Issuer}
	if err := signer.loadKeys(s.Keys); err != nil {
		return nil, err
	}
	if err := signer.fallBackToSecret(); err != nil {
		return nil, err
	}
	return signer, nil
}

func (s *Signer) fallBackToSecret() error {
	if s.signingKey != nil {
		return nil
	}
	if len(s.secret) == 0 {
		return errNoKey
	}
	s.signingKey, s.method = s.secret, jwt.SigningMethodHS256
	return nil
}

func (s *Signer) loadKeys(raw string) error {
	if raw == "" {
		return nil
	}
	var entries []json.RawMessage
	if err := json.Unmarshal([]byte(raw), &entries); err != nil {
		return fmt.Errorf("auth: AUTH_JWT_KEYS must be a JSON array of keys: %w", err)
	}
	for i, entry := range entries {
		key, err := jwk.ParseKey(entry)
		if err != nil {
			return fmt.Errorf("auth: AUTH_JWT_KEYS entry %d: %w", i, err)
		}
		if err := s.addKey(key); err != nil {
			return fmt.Errorf("auth: AUTH_JWT_KEYS entry %d: %w", i, err)
		}
	}
	return nil
}

func (s *Signer) addKey(key jwk.Key) error {
	var raw any
	if err := key.Raw(&raw); err != nil {
		return fmt.Errorf("read key: %w", err)
	}
	pair := keyPair{id: key.KeyID(), jwk: key}
	switch k := raw.(type) {
	case *ecdsa.PrivateKey:
		pair.public, pair.method = &k.PublicKey, jwt.SigningMethodES256
		s.useForSigning(pair, k)
	case *rsa.PrivateKey:
		pair.public, pair.method = &k.PublicKey, jwt.SigningMethodRS256
		s.useForSigning(pair, k)
	case *ecdsa.PublicKey:
		pair.public, pair.method = k, jwt.SigningMethodES256
	case *rsa.PublicKey:
		pair.public, pair.method = k, jwt.SigningMethodRS256
	default:
		return fmt.Errorf("unsupported key type %T", raw)
	}
	s.verifyKeys[pair.id] = pair
	return nil
}

func (s *Signer) useForSigning(pair keyPair, private crypto.PrivateKey) {
	if s.signingKey != nil {
		return
	}
	s.signingKey, s.signingID, s.method = private, pair.id, pair.method
}

type audience string

func (a *audience) UnmarshalJSON(b []byte) error {
	var one string
	if json.Unmarshal(b, &one) == nil {
		*a = audience(one)
		return nil
	}
	var many []string
	if err := json.Unmarshal(b, &many); err != nil {
		return fmt.Errorf("aud: %w", err)
	}
	if len(many) > 0 {
		*a = audience(many[0])
	}
	return nil
}

type methodEntry struct {
	Method    string `json:"method"`
	Timestamp int64  `json:"timestamp"`
}

type wireClaims struct {
	Issuer    string          `json:"iss"`
	Subject   string          `json:"sub"`
	Audience  audience        `json:"aud"`
	Expires   int64           `json:"exp"`
	IssuedAt  int64           `json:"iat"`
	Email     string          `json:"email"`
	Phone     string          `json:"phone"`
	AppMeta   json.RawMessage `json:"app_metadata"`
	UserMeta  json.RawMessage `json:"user_metadata"`
	Role      string          `json:"role"`
	AAL       string          `json:"aal,omitempty"`
	Methods   []methodEntry   `json:"amr,omitempty"`
	SessionID string          `json:"session_id,omitempty"`
	Anonymous bool            `json:"is_anonymous"`
}

func (c wireClaims) GetExpirationTime() (*jwt.NumericDate, error) {
	return jwt.NewNumericDate(time.Unix(c.Expires, 0)), nil
}

func (c wireClaims) GetIssuedAt() (*jwt.NumericDate, error) {
	return jwt.NewNumericDate(time.Unix(c.IssuedAt, 0)), nil
}

func (c wireClaims) GetNotBefore() (*jwt.NumericDate, error) {
	return jwt.NewNumericDate(time.Unix(0, 0)), nil
}

func (c wireClaims) GetIssuer() (string, error) { return c.Issuer, nil }

func (c wireClaims) GetSubject() (string, error) { return c.Subject, nil }

func (c wireClaims) GetAudience() (jwt.ClaimStrings, error) {
	return jwt.ClaimStrings{string(c.Audience)}, nil
}

func object(m domain.Metadata) json.RawMessage {
	if m == nil {
		return json.RawMessage("{}")
	}
	encoded, err := json.Marshal(m)
	if err != nil {
		return json.RawMessage("{}")
	}
	return encoded
}

func (s *Signer) Sign(c domain.AccessClaims) (string, error) {
	methods := make([]methodEntry, 0, len(c.Methods))
	for _, m := range c.Methods {
		methods = append(methods, methodEntry{Method: string(m.Method), Timestamp: m.UpdatedAt.Unix()})
	}
	sort.SliceStable(methods, func(i, j int) bool { return methods[i].Timestamp > methods[j].Timestamp })
	token := jwt.NewWithClaims(s.method, wireClaims{
		Issuer: c.Issuer, Subject: string(c.Subject), Audience: audience(c.Audience),
		Expires: c.ExpiresAt.Unix(), IssuedAt: c.IssuedAt.Unix(), Email: string(c.Email), Phone: c.Phone,
		AppMeta: object(c.AppMeta), UserMeta: object(c.UserMeta), Role: string(c.Role), AAL: string(c.AAL),
		Methods: methods, SessionID: string(c.SessionID), Anonymous: c.Anonymous,
	})
	token.Header["typ"] = "JWT"
	if s.signingID != "" {
		token.Header["kid"] = s.signingID
	}
	signed, err := token.SignedString(s.signingKey)
	if err != nil {
		return "", fmt.Errorf("auth: sign: %w", err)
	}
	return signed, nil
}

func (s *Signer) keyFor(token *jwt.Token) (any, error) {
	kid, _ := token.Header["kid"].(string)
	if pair, found := s.verifyKeys[kid]; found && token.Method.Alg() == pair.method.Alg() {
		return pair.public, nil
	}
	if token.Method.Alg() == jwt.SigningMethodHS256.Alg() && len(s.secret) > 0 {
		return s.secret, nil
	}
	return nil, errors.New("unrecognized key id")
}

func (s *Signer) Verify(raw string, now time.Time) (domain.AccessClaims, error) {
	var claims wireClaims
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{"ES256", "RS256", "HS256"}),
		jwt.WithTimeFunc(func() time.Time { return now }),
		jwt.WithExpirationRequired(), jwt.WithIssuer(s.issuer),
	)
	if _, err := parser.ParseWithClaims(raw, &claims, s.keyFor); err != nil {
		return domain.AccessClaims{}, fmt.Errorf("token is not valid: %w", err)
	}
	var app, user domain.Metadata
	_ = json.Unmarshal(claims.AppMeta, &app)
	_ = json.Unmarshal(claims.UserMeta, &user)
	return domain.AccessClaims{
		Subject: domain.UserID(claims.Subject), Audience: domain.Audience(claims.Audience), Issuer: claims.Issuer,
		IssuedAt: time.Unix(claims.IssuedAt, 0), ExpiresAt: time.Unix(claims.Expires, 0), Email: domain.Email(claims.Email),
		Phone: claims.Phone, AppMeta: app, UserMeta: user, Role: domain.Role(claims.Role), AAL: domain.AssuranceLevel(claims.AAL),
		SessionID: domain.SessionID(claims.SessionID), Anonymous: claims.Anonymous,
	}, nil
}

func (s *Signer) PublicKeys() ([]byte, error) {
	set := jwk.NewSet()
	ids := make([]string, 0, len(s.verifyKeys))
	for id := range s.verifyKeys {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		public, err := jwk.PublicKeyOf(s.verifyKeys[id].jwk)
		if err != nil {
			return nil, fmt.Errorf("auth: public key: %w", err)
		}
		if err := public.Set(jwk.AlgorithmKey, s.verifyKeys[id].method.Alg()); err != nil {
			return nil, fmt.Errorf("auth: key algorithm: %w", err)
		}
		if err := public.Set(jwk.KeyUsageKey, "sig"); err != nil {
			return nil, fmt.Errorf("auth: key usage: %w", err)
		}
		if err := public.Set(jwk.KeyOpsKey, jwk.KeyOperationList{jwk.KeyOpVerify}); err != nil {
			return nil, fmt.Errorf("auth: key operations: %w", err)
		}
		if err := set.AddKey(public); err != nil {
			return nil, fmt.Errorf("auth: add key: %w", err)
		}
	}
	encoded, err := json.Marshal(set)
	if err != nil {
		return nil, fmt.Errorf("auth: encode keys: %w", err)
	}
	return encoded, nil
}
