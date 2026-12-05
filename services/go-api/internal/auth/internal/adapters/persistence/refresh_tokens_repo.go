package persistence

import (
	"altune/go-api/internal/auth/internal/domain"
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type refreshTokenRepo struct{ tx pgx.Tx }

const tokenColumns = `id, token, user_id, coalesce(session_id::text, ''), coalesce(parent, ''), coalesce(revoked, false),
	coalesce(created_at, now()), coalesce(updated_at, now())`

func scanToken(row pgx.Row) (domain.RefreshToken, error) {
	var t domain.RefreshToken
	var seq int64
	var token, user, session, parent string
	err := row.Scan(&seq, &token, &user, &session, &parent, &t.Revoked, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return domain.RefreshToken{}, mapErr("scan refresh token", err)
	}
	t.ID = domain.TokenSeq(seq)
	t.Token, t.UserID, t.SessionID, t.Parent = domain.Token(token), domain.UserID(user), domain.SessionID(session), domain.Token(parent)
	return t, nil
}

func (r refreshTokenRepo) Create(ctx context.Context, t domain.RefreshToken) error {
	_, err := r.tx.Exec(ctx, `INSERT INTO auth.refresh_tokens (instance_id, token, user_id, revoked, created_at, updated_at, parent, session_id)
		VALUES ($1::uuid, $2, $3, false, $4, $5, nullif($6, ''), $7::uuid)`,
		noInstance, string(t.Token), string(t.UserID), t.CreatedAt, t.UpdatedAt, string(t.Parent), string(t.SessionID))
	return mapErr("create refresh token", err)
}

func (r refreshTokenRepo) Lock(ctx context.Context, token domain.Token) (domain.RefreshToken, error) {
	return scanToken(r.tx.QueryRow(ctx, `SELECT `+tokenColumns+` FROM auth.refresh_tokens WHERE token = $1 FOR UPDATE`, string(token)))
}

func (r refreshTokenRepo) Active(ctx context.Context, session domain.SessionID) (domain.RefreshToken, error) {
	return scanToken(r.tx.QueryRow(ctx, `SELECT `+tokenColumns+` FROM auth.refresh_tokens
		WHERE session_id = $1::uuid AND revoked IS NOT TRUE ORDER BY id DESC LIMIT 1`, string(session)))
}

func (r refreshTokenRepo) Revoke(ctx context.Context, id domain.TokenSeq, at time.Time) error {
	_, err := r.tx.Exec(ctx, `UPDATE auth.refresh_tokens SET revoked = true, updated_at = $2 WHERE id = $1`, int64(id), at)
	return mapErr("revoke refresh token", err)
}

func (r refreshTokenRepo) RevokeSession(ctx context.Context, session domain.SessionID) error {
	_, err := r.tx.Exec(ctx, `UPDATE auth.refresh_tokens SET revoked = true WHERE session_id = $1::uuid AND revoked IS NOT TRUE`,
		string(session))
	return mapErr("revoke session tokens", err)
}
