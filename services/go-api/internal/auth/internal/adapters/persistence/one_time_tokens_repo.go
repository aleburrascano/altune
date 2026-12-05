package persistence

import (
	"altune/go-api/internal/auth/internal/domain"
	"context"

	"github.com/jackc/pgx/v5"
)

type oneTimeRepo struct{ tx pgx.Tx }

func (r oneTimeRepo) Replace(ctx context.Context, t domain.OneTimeToken) error {
	if _, err := r.tx.Exec(ctx, `DELETE FROM auth.one_time_tokens WHERE user_id = $1::uuid AND token_type = $2::auth.one_time_token_type`,
		string(t.UserID), string(t.Kind)); err != nil {
		return mapErr("clear one-time token", err)
	}
	_, err := r.tx.Exec(ctx, `INSERT INTO auth.one_time_tokens (id, user_id, token_type, token_hash, relates_to)
		VALUES (gen_random_uuid(), $1::uuid, $2::auth.one_time_token_type, $3, lower($4))`,
		string(t.UserID), string(t.Kind), string(t.Hash), string(t.RelatesTo))
	return mapErr("create one-time token", err)
}

func (r oneTimeRepo) ByHash(ctx context.Context, kind domain.OneTimeKind, hash domain.TokenHash) (domain.OneTimeToken, error) {
	var t domain.OneTimeToken
	var user, tokenKind, tokenHash, relates string
	err := r.tx.QueryRow(ctx, `SELECT user_id::text, token_type::text, token_hash, relates_to FROM auth.one_time_tokens
		WHERE token_type = $1::auth.one_time_token_type AND token_hash = $2`, string(kind), string(hash)).Scan(&user, &tokenKind, &tokenHash, &relates)
	if err != nil {
		return domain.OneTimeToken{}, mapErr("find one-time token", err)
	}
	t.UserID, t.Kind, t.Hash, t.RelatesTo = domain.UserID(user), domain.OneTimeKind(tokenKind), domain.TokenHash(tokenHash), domain.Email(relates)
	return t, nil
}

func (r oneTimeRepo) ClearForUser(ctx context.Context, user domain.UserID) error {
	_, err := r.tx.Exec(ctx, `DELETE FROM auth.one_time_tokens WHERE user_id = $1::uuid`, string(user))
	return mapErr("clear one-time tokens", err)
}
