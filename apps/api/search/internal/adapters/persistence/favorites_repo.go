package persistence

import (
	"altune/api/search/internal/core"
	favoritecore "altune/api/search/internal/core/favorite"
	"altune/api/search/internal/ports"
	"altune/api/shared/ids"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	_ ports.FavoritesRepository   = (*PostgresFavoritesRepository)(nil)
	_ ports.DeletedUserDataEraser = (*PostgresFavoritesRepository)(nil)
)

type PostgresFavoritesRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresFavoritesRepository(pool *pgxpool.Pool) *PostgresFavoritesRepository {
	return &PostgresFavoritesRepository{pool: pool}
}

func (r *PostgresFavoritesRepository) Add(ctx context.Context, userId ids.UserId, fav favoritecore.Favorite) (favoritecore.Favorite, error) {
	rows, err := r.pool.Query(ctx, addFavoriteBelowCapSQL,
		userId.UUID(), fav.Kind.String(), fav.Key, fav.Title, fav.Subtitle, fav.ImageURL, fav.Provider.String(), string(fav.ExternalID), ports.MaxFavoritesPerUser,
	)
	if err != nil {
		return favoritecore.Favorite{}, fmt.Errorf("insert favorite: %w", err)
	}
	stored, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[storedFavorite])
	if errors.Is(err, pgx.ErrNoRows) {
		return favoritecore.Favorite{}, fmt.Errorf("insert favorite: %w", favoritecore.ErrFavoritesFull)
	}
	if err != nil {
		return favoritecore.Favorite{}, fmt.Errorf("insert favorite: %w", err)
	}
	added, ok := stored.favorite()
	if !ok {
		return favoritecore.Favorite{}, fmt.Errorf("insert favorite: stored kind %q does not parse", stored.Kind)
	}
	return added, nil
}

const addFavoriteBelowCapSQL = `
	INSERT INTO search_favorites (user_id, kind, entity_key, title, subtitle, image_url, provider, external_id)
	SELECT $1::uuid, $2::text, $3::text, $4::text, $5::text, $6::text, NULLIF($7::text, ''), NULLIF($8::text, '')
	WHERE (SELECT count(*) FROM search_favorites WHERE user_id = $1::uuid) < $9::int
	   OR EXISTS (
		SELECT 1 FROM search_favorites
		WHERE user_id = $1::uuid AND kind = $2::text AND entity_key = $3::text)
	ON CONFLICT (user_id, kind, entity_key) DO UPDATE
	SET title = EXCLUDED.title, subtitle = EXCLUDED.subtitle, image_url = EXCLUDED.image_url,
	    provider = COALESCE(EXCLUDED.provider, search_favorites.provider),
	    external_id = COALESCE(EXCLUDED.external_id, search_favorites.external_id)
	RETURNING kind, entity_key, title, subtitle, image_url, provider, external_id, created_at`

func (r *PostgresFavoritesRepository) Remove(ctx context.Context, userId ids.UserId, kind core.ResultKind, key string) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM search_favorites WHERE user_id = $1 AND kind = $2 AND entity_key = $3`,
		userId.UUID(), kind.String(), key,
	)
	if err != nil {
		return fmt.Errorf("delete favorite: %w", err)
	}
	return nil
}

const eraseFavoritesOfDeletedIdentitiesSQL = `
	DELETE FROM search_favorites f
	WHERE EXISTS (SELECT 1 FROM auth_user_ids)
	  AND f.user_id <> $1
	  AND NOT EXISTS (SELECT 1 FROM auth_user_ids u WHERE u.id = f.user_id)`

func (r *PostgresFavoritesRepository) EraseRowsOfDeletedIdentities(ctx context.Context) (int64, error) {
	return eraseRowsOfDeletedIdentities(ctx, r.pool,
		"erase favorites of deleted identities", eraseFavoritesOfDeletedIdentitiesSQL)
}

func (r *PostgresFavoritesRepository) ListForUser(ctx context.Context, userId ids.UserId) ([]favoritecore.Favorite, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT kind, entity_key, title, subtitle, image_url, provider, external_id, created_at
		FROM search_favorites WHERE user_id = $1 ORDER BY created_at DESC LIMIT $2`,
		userId.UUID(), ports.MaxFavoritesPerUser,
	)
	if err != nil {
		return nil, fmt.Errorf("query favorites: %w", err)
	}
	stored, err := pgx.CollectRows(rows, pgx.RowToStructByName[storedFavorite])
	if err != nil {
		return nil, fmt.Errorf("scan favorites: %w", err)
	}
	favorites := []favoritecore.Favorite{}
	for _, f := range stored {
		if favorite, known := f.favorite(); known {
			favorites = append(favorites, favorite)
		}
	}
	return favorites, nil
}

type storedFavorite struct {
	Kind       string
	EntityKey  string
	Title      string
	Subtitle   string
	ImageURL   string
	Provider   *string
	ExternalID *string
	CreatedAt  time.Time
}

func (f storedFavorite) favorite() (favoritecore.Favorite, bool) {
	kind, err := core.ParseResultKind(f.Kind)
	if err != nil {
		return favoritecore.Favorite{}, false
	}
	fav := favoritecore.Favorite{
		Kind:      kind,
		Key:       f.EntityKey,
		Title:     f.Title,
		Subtitle:  f.Subtitle,
		ImageURL:  f.ImageURL,
		CreatedAt: f.CreatedAt,
	}
	if f.Provider != nil && f.ExternalID != nil {
		fav.Provider, fav.ExternalID = core.Provider(*f.Provider), core.ProviderExternalID(*f.ExternalID)
	}
	return fav.WithKnownSource(), true
}
