package persistence

import (
	"altune/go-api/internal/auth/internal/domain"
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

const noInstance = "00000000-0000-0000-0000-000000000000"

const userColumns = `id::text, coalesce(aud, ''), coalesce(role, ''), coalesce(email, ''), coalesce(encrypted_password, ''),
	email_confirmed_at, coalesce(confirmation_token, ''), confirmation_sent_at, coalesce(recovery_token, ''), recovery_sent_at,
	last_sign_in_at, banned_until, coalesce(raw_app_meta_data, '{}'::jsonb), coalesce(raw_user_meta_data, '{}'::jsonb),
	is_anonymous, is_sso_user, coalesce(created_at, now()), coalesce(updated_at, now())`

type userRepo struct{ tx pgx.Tx }

func scanUser(row pgx.Row) (domain.User, error) {
	var u domain.User
	var id, aud, role, email, confirmation, recovery string
	var appMeta, userMeta []byte
	err := row.Scan(&id, &aud, &role, &email, &u.PasswordHash, &u.EmailConfirmedAt, &confirmation, &u.ConfirmationSentAt,
		&recovery, &u.RecoverySentAt, &u.LastSignInAt, &u.BannedUntil, &appMeta, &userMeta, &u.IsAnonymous, &u.IsSSO,
		&u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return domain.User{}, mapErr("scan user", err)
	}
	u.ID, u.Aud, u.Role, u.Email = domain.UserID(id), domain.Audience(aud), domain.Role(role), domain.Email(email)
	u.ConfirmationToken, u.RecoveryToken = domain.TokenHash(confirmation), domain.TokenHash(recovery)
	if u.AppMeta, err = decodeMetadata(appMeta); err != nil {
		return domain.User{}, err
	}
	if u.UserMeta, err = decodeMetadata(userMeta); err != nil {
		return domain.User{}, err
	}
	return u, nil
}

func (r userRepo) ByEmail(ctx context.Context, aud domain.Audience, email domain.Email) (domain.User, error) {
	return scanUser(r.tx.QueryRow(ctx, `SELECT `+userColumns+` FROM auth.users
		WHERE instance_id = $1 AND lower(email) = $2 AND aud = $3 AND is_sso_user = false LIMIT 1`, noInstance, string(email), string(aud)))
}

func (r userRepo) ByID(ctx context.Context, id domain.UserID) (domain.User, error) {
	return scanUser(r.tx.QueryRow(ctx, `SELECT `+userColumns+` FROM auth.users WHERE id = $1::uuid`, string(id)))
}

func (r userRepo) ByEmailIdentity(ctx context.Context, aud domain.Audience, email domain.Email) (domain.User, error) {
	user, err := scanUser(r.tx.QueryRow(ctx, `SELECT `+userColumns+` FROM auth.users u
		WHERE u.aud = $2 AND u.is_sso_user = false AND u.id IN (SELECT user_id FROM auth.identities WHERE email = $1) LIMIT 1`, string(email), string(aud)))
	if err == nil {
		return user, nil
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return user, err
	}
	return r.ByEmail(ctx, aud, email)
}

func (r userRepo) Create(ctx context.Context, u domain.User) error {
	appMeta, err := encodeMetadata(u.AppMeta)
	if err != nil {
		return err
	}
	userMeta, err := encodeMetadata(u.UserMeta)
	if err != nil {
		return err
	}
	_, err = r.tx.Exec(ctx, `INSERT INTO auth.users
		(instance_id, id, aud, role, email, encrypted_password, email_confirmed_at, confirmation_token, confirmation_sent_at,
		 recovery_token, recovery_sent_at, email_change_token_new, email_change, raw_app_meta_data, raw_user_meta_data,
		 is_anonymous, is_sso_user, created_at, updated_at)
		VALUES ($1, $2::uuid, $3, $4, $5, $6, $7, $8, $9, $10, $11, '', '', $12::jsonb, $13::jsonb, $14, $15, $16, $16)`,
		noInstance, string(u.ID), string(u.Aud), string(u.Role), string(u.Email), u.PasswordHash, u.EmailConfirmedAt,
		string(u.ConfirmationToken), u.ConfirmationSentAt, string(u.RecoveryToken), u.RecoverySentAt, appMeta, userMeta,
		u.IsAnonymous, u.IsSSO, u.CreatedAt)
	return mapErr("create user", err)
}

func (r userRepo) Save(ctx context.Context, u domain.User) error {
	appMeta, err := encodeMetadata(u.AppMeta)
	if err != nil {
		return err
	}
	userMeta, err := encodeMetadata(u.UserMeta)
	if err != nil {
		return err
	}
	tag, err := r.tx.Exec(ctx, `UPDATE auth.users SET encrypted_password = $2, email_confirmed_at = $3, confirmation_token = $4,
		confirmation_sent_at = $5, recovery_token = $6, recovery_sent_at = $7, last_sign_in_at = $8,
		raw_app_meta_data = $9::jsonb, raw_user_meta_data = $10::jsonb, role = $11, updated_at = now() WHERE id = $1::uuid`,
		string(u.ID), u.PasswordHash, u.EmailConfirmedAt, string(u.ConfirmationToken), u.ConfirmationSentAt,
		string(u.RecoveryToken), u.RecoverySentAt, u.LastSignInAt, appMeta, userMeta, string(u.Role))
	if err != nil {
		return mapErr("save user", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r userRepo) HasVerifiedFactor(ctx context.Context, id domain.UserID) (bool, error) {
	var found bool
	err := r.tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM auth.mfa_factors WHERE user_id = $1::uuid AND status = 'verified')`, string(id)).Scan(&found)
	return found, mapErr("check factors", err)
}
