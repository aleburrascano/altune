package persistence

import (
	"altune/go-api/internal/auth/internal/domain"
	"context"

	"github.com/jackc/pgx/v5"
)

type flowRepo struct{ tx pgx.Tx }

const flowColumns = `id::text, coalesce(user_id::text, ''), coalesce(auth_code, ''), coalesce(code_challenge, ''), provider_type,
	authentication_method, coalesce(provider_access_token, ''), coalesce(provider_refresh_token, ''), coalesce(referrer, ''),
	auth_code_issued_at, coalesce(created_at, now())`

func scanFlow(row pgx.Row) (domain.FlowState, error) {
	var f domain.FlowState
	var id, user, code, kind string
	err := row.Scan(&id, &user, &code, &f.CodeChallenge, &f.Provider, &kind, &f.ProviderToken, &f.ProviderRefresh, &f.Referrer,
		&f.AuthCodeIssuedAt, &f.CreatedAt)
	if err != nil {
		return domain.FlowState{}, mapErr("scan flow state", err)
	}
	f.ID, f.UserID, f.AuthCode, f.Kind = domain.FlowID(id), domain.UserID(user), domain.AuthCode(code), domain.FlowKind(kind)
	return f, nil
}

func (r flowRepo) Create(ctx context.Context, f domain.FlowState) error {
	_, err := r.tx.Exec(ctx, `INSERT INTO auth.flow_state (id, user_id, auth_code, code_challenge_method, code_challenge, provider_type,
		authentication_method, referrer, created_at, updated_at)
		VALUES ($1::uuid, nullif($2, '')::uuid, nullif($3, ''), 's256', nullif($4, ''), $5, $6, nullif($7, ''), $8, $8)`,
		string(f.ID), string(f.UserID), string(f.AuthCode), f.CodeChallenge, f.Provider, string(f.Kind), f.Referrer, f.CreatedAt)
	return mapErr("create flow state", err)
}

func (r flowRepo) ByID(ctx context.Context, id domain.FlowID) (domain.FlowState, error) {
	return scanFlow(r.tx.QueryRow(ctx, `SELECT `+flowColumns+` FROM auth.flow_state WHERE id = $1::uuid FOR UPDATE`, string(id)))
}

func (r flowRepo) ByAuthCode(ctx context.Context, code domain.AuthCode) (domain.FlowState, error) {
	return scanFlow(r.tx.QueryRow(ctx, `SELECT `+flowColumns+` FROM auth.flow_state WHERE auth_code = $1 FOR UPDATE`, string(code)))
}

func (r flowRepo) LatestForUser(ctx context.Context, user domain.UserID, kind domain.FlowKind) (domain.FlowState, error) {
	return scanFlow(r.tx.QueryRow(ctx, `SELECT `+flowColumns+` FROM auth.flow_state
		WHERE user_id = $1::uuid AND authentication_method = $2 ORDER BY created_at DESC LIMIT 1`, string(user), string(kind)))
}

func (r flowRepo) Save(ctx context.Context, f domain.FlowState) error {
	_, err := r.tx.Exec(ctx, `UPDATE auth.flow_state SET user_id = nullif($2, '')::uuid, provider_access_token = nullif($3, ''),
		provider_refresh_token = nullif($4, ''), auth_code_issued_at = $5, updated_at = now() WHERE id = $1::uuid`,
		string(f.ID), string(f.UserID), f.ProviderToken, f.ProviderRefresh, f.AuthCodeIssuedAt)
	return mapErr("save flow state", err)
}

func (r flowRepo) Delete(ctx context.Context, id domain.FlowID) error {
	_, err := r.tx.Exec(ctx, `DELETE FROM auth.flow_state WHERE id = $1::uuid`, string(id))
	return mapErr("delete flow state", err)
}
