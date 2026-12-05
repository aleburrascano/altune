package persistence

import (
	"altune/go-api/internal/auth/internal/domain"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type sessionRepo struct{ tx pgx.Tx }

func (r sessionRepo) Create(ctx context.Context, s domain.Session) error {
	_, err := r.tx.Exec(ctx, `INSERT INTO auth.sessions (id, user_id, created_at, updated_at, aal, not_after, user_agent, ip)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5::auth.aal_level, $6, nullif($7, ''), nullif($8, '')::inet)`,
		string(s.ID), string(s.UserID), s.CreatedAt, s.UpdatedAt, string(s.AAL), s.NotAfter, s.UserAgent, s.IP)
	return mapErr("create session", err)
}

func (r sessionRepo) ByID(ctx context.Context, id domain.SessionID) (domain.Session, error) {
	var s domain.Session
	var sid, user, aal, ua, ip string
	err := r.tx.QueryRow(ctx, `SELECT id::text, user_id::text, coalesce(aal::text, 'aal1'), not_after,
		refreshed_at AT TIME ZONE 'UTC', coalesce(user_agent, ''), coalesce(host(ip), ''), coalesce(created_at, now()), coalesce(updated_at, now())
		FROM auth.sessions WHERE id = $1::uuid`, string(id)).
		Scan(&sid, &user, &aal, &s.NotAfter, &s.RefreshedAt, &ua, &ip, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return domain.Session{}, mapErr("load session", err)
	}
	s.ID, s.UserID, s.AAL, s.UserAgent, s.IP = domain.SessionID(sid), domain.UserID(user), domain.AssuranceLevel(aal), ua, ip
	return s, nil
}

func (r sessionRepo) Touch(ctx context.Context, id domain.SessionID, at time.Time, userAgent, ip string) error {
	_, err := r.tx.Exec(ctx, `UPDATE auth.sessions SET refreshed_at = $2::timestamptz AT TIME ZONE 'UTC', updated_at = $2,
		user_agent = nullif($3, ''), ip = nullif($4, '')::inet WHERE id = $1::uuid`, string(id), at, userAgent, ip)
	return mapErr("touch session", err)
}

func (r sessionRepo) Delete(ctx context.Context, id domain.SessionID) error {
	_, err := r.tx.Exec(ctx, `DELETE FROM auth.sessions WHERE id = $1::uuid`, string(id))
	return mapErr("delete session", err)
}

func (r sessionRepo) DeleteForUser(ctx context.Context, user domain.UserID) error {
	_, err := r.tx.Exec(ctx, `DELETE FROM auth.sessions WHERE user_id = $1::uuid`, string(user))
	return mapErr("delete sessions", err)
}

func (r sessionRepo) DeleteOthers(ctx context.Context, user domain.UserID, keep domain.SessionID) error {
	_, err := r.tx.Exec(ctx, `DELETE FROM auth.sessions WHERE user_id = $1::uuid AND id <> $2::uuid`, string(user), string(keep))
	return mapErr("delete other sessions", err)
}

func (r sessionRepo) AddClaim(ctx context.Context, id domain.SessionID, method domain.Method, at time.Time) error {
	_, err := r.tx.Exec(ctx, `INSERT INTO auth.mfa_amr_claims (id, session_id, created_at, updated_at, authentication_method)
		VALUES (gen_random_uuid(), $1::uuid, $2, $2, $3)
		ON CONFLICT ON CONSTRAINT mfa_amr_claims_session_id_authentication_method_pkey DO UPDATE SET updated_at = $2`,
		string(id), at, string(method))
	return mapErr("add method claim", err)
}

func (r sessionRepo) Claims(ctx context.Context, id domain.SessionID) ([]domain.MethodClaim, error) {
	rows, err := r.tx.Query(ctx, `SELECT authentication_method, updated_at FROM auth.mfa_amr_claims WHERE session_id = $1::uuid`, string(id))
	if err != nil {
		return nil, mapErr("list method claims", err)
	}
	defer rows.Close()
	var out []domain.MethodClaim
	for rows.Next() {
		var method string
		var at time.Time
		if err := rows.Scan(&method, &at); err != nil {
			return nil, mapErr("scan method claim", err)
		}
		out = append(out, domain.MethodClaim{Method: domain.Method(method), UpdatedAt: at})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list method claims: %w", err)
	}
	return out, nil
}
