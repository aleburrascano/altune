package persistence

import (
	"altune/api/auth/internal/core"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

const identityColumns = `id::text, user_id::text, provider, provider_id, identity_data, coalesce(email, ''), last_sign_in_at,
	coalesce(created_at, now()), coalesce(updated_at, now())`

type identityRepo struct{ tx pgx.Tx }

func scanIdentity(row pgx.Row) (core.Identity, error) {
	var i core.Identity
	var id, user, provider, subject, email string
	var identityJSON []byte
	err := row.Scan(&id, &user, &provider, &subject, &identityJSON, &email, &i.LastSignInAt, &i.CreatedAt, &i.UpdatedAt)
	if err != nil {
		return core.Identity{}, mapErr("scan identity", err)
	}
	i.ProviderID = core.ProviderSubject(subject)
	i.ID, i.UserID, i.Provider, i.Email = core.IdentityID(id), core.UserID(user), core.Provider(provider), core.Email(email)
	if i.Data, err = decodeMetadata(identityJSON); err != nil {
		return core.Identity{}, err
	}
	return i, nil
}

func (r identityRepo) ByUser(ctx context.Context, id core.UserID) ([]core.Identity, error) {
	rows, err := r.tx.Query(ctx, `SELECT `+identityColumns+` FROM auth.identities WHERE user_id = $1::uuid ORDER BY created_at`, string(id))
	if err != nil {
		return nil, mapErr("list identities", err)
	}
	defer rows.Close()
	var out []core.Identity
	for rows.Next() {
		identity, err := scanIdentity(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, identity)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list identities: %w", err)
	}
	return out, nil
}

func (r identityRepo) ByProvider(ctx context.Context, provider core.Provider, providerID core.ProviderSubject) (core.Identity, error) {
	return scanIdentity(r.tx.QueryRow(ctx, `SELECT `+identityColumns+` FROM auth.identities WHERE provider = $1 AND provider_id = $2`, string(provider), string(providerID)))
}

func (r identityRepo) Create(ctx context.Context, i core.Identity) error {
	identityJSON, err := encodeMetadata(i.Data)
	if err != nil {
		return err
	}
	_, err = r.tx.Exec(ctx, `INSERT INTO auth.identities (id, user_id, provider, provider_id, identity_data, last_sign_in_at, created_at, updated_at)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5::jsonb, $6, $7, $8)`,
		string(i.ID), string(i.UserID), string(i.Provider), string(i.ProviderID), identityJSON, i.LastSignInAt, i.CreatedAt, i.UpdatedAt)
	return mapErr("create identity", err)
}

func (r identityRepo) Save(ctx context.Context, i core.Identity) error {
	identityJSON, err := encodeMetadata(i.Data)
	if err != nil {
		return err
	}
	tag, err := r.tx.Exec(ctx, `UPDATE auth.identities SET identity_data = $2::jsonb, last_sign_in_at = $3, updated_at = now() WHERE id = $1::uuid`,
		string(i.ID), identityJSON, i.LastSignInAt)
	if err != nil {
		return mapErr("save identity", err)
	}
	if tag.RowsAffected() == 0 {
		return core.ErrNotFound
	}
	return nil
}
