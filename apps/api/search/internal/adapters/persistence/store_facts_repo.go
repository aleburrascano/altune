package persistence

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
	"altune/api/search/internal/core/find"
	"altune/api/search/internal/core/store"
	"altune/api/search/internal/ports"
	"altune/api/shared/database"
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var _ ports.StoreFacts = (*PostgresStoreFacts)(nil)

var storedISRC = regexp.MustCompile(`^[A-Z]{2}[A-Z0-9]{3}\d{7}$`)

type PostgresStoreFacts struct {
	pool *pgxpool.Pool
}

func NewPostgresStoreFacts(pool *pgxpool.Pool) *PostgresStoreFacts {
	return &PostgresStoreFacts{pool: pool}
}

var outcomeTexts = map[store.Outcome]string{store.OutcomeLinked: "linked", store.OutcomeNone: "none", store.OutcomeAmbiguous: "ambiguous"}

func outcomeOf(text string) store.Outcome {
	for outcome, t := range outcomeTexts {
		if t == text {
			return outcome
		}
	}
	return 0
}

func idTexts(ids []core.MusicBrainzID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = string(id)
	}
	return out
}

func nullableYear(year int) *int {
	if year <= 0 {
		return nil
	}
	return &year
}

func nullableRating(r store.Rating) *float64 {
	if !r.Known {
		return nil
	}
	return &r.Value
}

func nullableText(text string) *string {
	if text == "" {
		return nil
	}
	return &text
}

func execIn(ctx context.Context, tx pgx.Tx, sql string, args ...any) error {
	if _, err := tx.Exec(ctx, sql, args...); err != nil {
		return fmt.Errorf("run a store write: %w", err)
	}
	return nil
}

const recallSQL = `
	SELECT l.kind, l.youtube_id, l.outcome, l.rule_version, l.linked_at,
		COALESCE(m.musicbrainz_id::text, ''),
		COALESCE(r.first_release_year, g.first_release_year, 0),
		COALESCE(g.release_type, ''),
		COALESCE(g.live, false),
		COALESCE(c.url, ''),
		COALESCE(i.isrcs, '{}'),
		COALESCE(w.names, '{}')
	FROM unnest($1::text[], $2::text[]) AS k(kind, youtube_id)
	JOIN search_youtube_links l ON l.kind = k.kind AND l.youtube_id = k.youtube_id
	LEFT JOIN search_youtube_link_members m ON m.kind = l.kind AND m.youtube_id = l.youtube_id
	LEFT JOIN musicbrainz_recordings r ON l.kind = 'track' AND r.musicbrainz_id = m.musicbrainz_id
	LEFT JOIN musicbrainz_release_groups g ON l.kind = 'album' AND g.musicbrainz_id = m.musicbrainz_id
	LEFT JOIN coverart_covers c ON l.kind = 'album' AND c.release_group_id = m.musicbrainz_id
	LEFT JOIN LATERAL (
		SELECT array_agg(isrc ORDER BY isrc) AS isrcs FROM musicbrainz_isrcs WHERE l.kind = 'track' AND recording_id = m.musicbrainz_id
	) i ON true
	LEFT JOIN LATERAL (
		SELECT array_agg(DISTINCT name ORDER BY name) AS names FROM musicbrainz_composers WHERE l.kind = 'track' AND recording_id = m.musicbrainz_id
	) w ON true
	ORDER BY l.kind, l.youtube_id, m.musicbrainz_id`

type recallRow struct {
	key     store.Key
	outcome store.Outcome
	link    store.StoredLink
	member  store.Member
}

func scanRecallRow(rows pgx.Rows) (recallRow, error) {
	var kind, id, outcome, member, release, cover string
	var version, year int
	var live bool
	var at time.Time
	var isrcs, composers []string
	if err := rows.Scan(&kind, &id, &outcome, &version, &at, &member, &year, &release, &live, &cover, &isrcs, &composers); err != nil {
		return recallRow{}, fmt.Errorf("scan stored facts: %w", err)
	}
	k, err := storeKindOf(kind)
	if err != nil {
		return recallRow{}, err
	}
	return recallRow{
		key:     store.Key{Kind: k, YouTube: core.ProviderExternalID(id)},
		outcome: outcomeOf(outcome),
		link:    store.StoredLink{Version: version, At: at},
		member:  store.Member{MusicBrainz: core.MusicBrainzID(member), Year: year, Release: core.ParseRecordType(release), Live: live, Cover: cover, ISRCs: isrcs, Composers: composers},
	}, nil
}

func (r *PostgresStoreFacts) Recall(ctx context.Context, keys []store.Key) (map[store.Key]store.Recalled, error) {
	kinds, ids := make([]string, len(keys)), make([]string, len(keys))
	for i, key := range keys {
		kinds[i], ids[i] = storeKindText(key.Kind), string(key.YouTube)
	}
	if len(keys) == 0 {
		return map[store.Key]store.Recalled{}, nil
	}
	rows, err := r.pool.Query(ctx, recallSQL, kinds, ids)
	if err != nil {
		return nil, fmt.Errorf("recall stored facts: %w", err)
	}
	defer rows.Close()
	found := map[store.Key]*recalledRow{}
	for rows.Next() {
		scanned, err := scanRecallRow(rows)
		if err != nil {
			return nil, err
		}
		row, ok := found[scanned.key]
		if !ok {
			row = &recalledRow{outcome: scanned.outcome, link: scanned.link}
			found[scanned.key] = row
		}
		if scanned.member.MusicBrainz != "" {
			row.members = append(row.members, scanned.member)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read stored facts: %w", err)
	}
	return recalledOf(found), nil
}

type recalledRow struct {
	outcome store.Outcome
	link    store.StoredLink
	members []store.Member
}

func recalledOf(found map[store.Key]*recalledRow) map[store.Key]store.Recalled {
	recalled := map[store.Key]store.Recalled{}
	for key, row := range found {
		ids := make([]core.MusicBrainzID, len(row.members))
		for i, m := range row.members {
			ids[i] = m.MusicBrainz
		}
		link, err := store.NewLink(row.outcome, ids)
		if err != nil {
			continue
		}
		row.link.Link = link
		recalled[key] = store.Recalled{Link: row.link, Members: row.members}
	}
	return recalled
}

const artistFactsSQL = `
	SELECT l.outcome, l.rule_version, l.linked_at, COALESCE(m.ids, '{}'),
		COALESCE(a.area, ''), a.rating::float8, COALESCE(a.rating_votes, 0), COALESCE(t.genres, '{}')
	FROM search_youtube_links l
	LEFT JOIN LATERAL (
		SELECT array_agg(musicbrainz_id::text ORDER BY musicbrainz_id) AS ids FROM search_youtube_link_members
		WHERE kind = l.kind AND youtube_id = l.youtube_id
	) m ON true
	LEFT JOIN musicbrainz_artists a ON cardinality(m.ids) = 1 AND a.musicbrainz_id = m.ids[1]::uuid
	LEFT JOIN LATERAL (
		SELECT array_agg(name ORDER BY votes DESC, name) AS genres FROM musicbrainz_artist_tags WHERE artist_id = a.musicbrainz_id AND genre
	) t ON true
	WHERE l.kind = 'artist' AND l.youtube_id = $1`

func (r *PostgresStoreFacts) ArtistFacts(ctx context.Context, channel core.ProviderExternalID) (store.ArtistFacts, error) {
	var outcome string
	var facts store.ArtistFacts
	var members []string
	var rating *float64
	err := r.pool.QueryRow(ctx, artistFactsSQL, string(channel)).Scan(
		&outcome, &facts.Link.Version, &facts.Link.At, &members, &facts.Area, &rating, &facts.Rating.Votes, &facts.Genres)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.ArtistFacts{}, nil
	}
	if err != nil {
		return store.ArtistFacts{}, fmt.Errorf("read the stored artist of a channel: %w", err)
	}
	ids := make([]core.MusicBrainzID, len(members))
	for i, m := range members {
		ids[i] = core.MusicBrainzID(m)
	}
	link, err := store.NewLink(outcomeOf(outcome), ids)
	if err != nil {
		return store.ArtistFacts{}, fmt.Errorf("read the stored artist of a channel: %w", err)
	}
	facts.Link.Link, facts.Found = link, true
	if len(ids) == 1 {
		facts.MusicBrainz = ids[0]
	}
	if rating != nil {
		facts.Rating.Value, facts.Rating.Known = *rating, true
	}
	return facts, nil
}

const albumFactsSQL = `
	SELECT l.outcome, l.rule_version, l.linked_at, COALESCE(m.ids, '{}'),
		COALESCE(g.release_type, ''), COALESCE(g.live, false), COALESCE(g.first_release_year, 0),
		g.rating::float8, COALESCE(g.rating_votes, 0), COALESCE(g.label, ''), COALESCE(t.genres, '{}'),
		COALESCE(c.url, ''), COALESCE(a.copyright, '')
	FROM search_youtube_links l
	LEFT JOIN LATERAL (
		SELECT array_agg(musicbrainz_id::text ORDER BY musicbrainz_id) AS ids FROM search_youtube_link_members
		WHERE kind = l.kind AND youtube_id = l.youtube_id
	) m ON true
	LEFT JOIN musicbrainz_release_groups g ON cardinality(m.ids) = 1 AND g.musicbrainz_id = m.ids[1]::uuid
	LEFT JOIN LATERAL (
		SELECT array_agg(name ORDER BY votes DESC, name) AS genres FROM musicbrainz_release_group_tags WHERE release_group_id = g.musicbrainz_id AND genre
	) t ON true
	LEFT JOIN coverart_covers c ON cardinality(m.ids) = 1 AND c.release_group_id = m.ids[1]::uuid
	LEFT JOIN apple_copyrights a ON a.barcode = g.barcode
	WHERE l.kind = 'album' AND l.youtube_id = $1`

func (r *PostgresStoreFacts) AlbumFacts(ctx context.Context, id core.ProviderExternalID) (store.AlbumFacts, error) {
	var outcome, release string
	var facts store.AlbumFacts
	var members []string
	var rating *float64
	err := r.pool.QueryRow(ctx, albumFactsSQL, string(id)).Scan(
		&outcome, &facts.Link.Version, &facts.Link.At, &members, &release, &facts.Live, &facts.Year,
		&rating, &facts.Rating.Votes, &facts.Label, &facts.Genres, &facts.Cover, &facts.Copyright)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.AlbumFacts{}, nil
	}
	if err != nil {
		return store.AlbumFacts{}, fmt.Errorf("read the stored facts of an album: %w", err)
	}
	ids := make([]core.MusicBrainzID, len(members))
	for i, m := range members {
		ids[i] = core.MusicBrainzID(m)
	}
	link, err := store.NewLink(outcomeOf(outcome), ids)
	if err != nil {
		return store.AlbumFacts{}, fmt.Errorf("read the stored facts of an album: %w", err)
	}
	facts.Link.Link, facts.Found, facts.Release = link, true, core.ParseRecordType(release)
	if len(ids) == 1 {
		facts.MusicBrainz = ids[0]
	}
	if rating != nil {
		facts.Rating.Value, facts.Rating.Known = *rating, true
	}
	return facts, nil
}

const storedLinkSQL = `
	SELECT l.outcome, l.rule_version, l.linked_at, COALESCE(array_agg(m.musicbrainz_id::text ORDER BY m.musicbrainz_id) FILTER (WHERE m.musicbrainz_id IS NOT NULL), '{}')
	FROM search_youtube_links l
	LEFT JOIN search_youtube_link_members m ON m.kind = l.kind AND m.youtube_id = l.youtube_id
	WHERE l.kind = $1 AND l.youtube_id = $2
	GROUP BY l.outcome, l.rule_version, l.linked_at`

const storedDetailsSQL = `
	SELECT x.id::text, x.fetched_at FROM (
		SELECT musicbrainz_id AS id, fetched_at FROM musicbrainz_recordings WHERE $1 = 'track' AND musicbrainz_id = ANY($2::uuid[])
		UNION ALL SELECT musicbrainz_id, fetched_at FROM musicbrainz_release_groups WHERE $1 = 'album' AND musicbrainz_id = ANY($2::uuid[])
		UNION ALL SELECT musicbrainz_id, fetched_at FROM musicbrainz_artists WHERE $1 = 'artist' AND musicbrainz_id = ANY($2::uuid[])
	) x`

const storedListensSQL = `SELECT musicbrainz_id::text, fetched_at FROM listenbrainz_counts WHERE musicbrainz_id = ANY($1::uuid[])`

const storedAlbumSQL = `
	SELECT g.releases_fetched_at, COALESCE(g.barcode, ''), c.fetched_at, a.fetched_at
	FROM (SELECT $1::uuid AS id) wanted
	LEFT JOIN musicbrainz_release_groups g ON g.musicbrainz_id = wanted.id
	LEFT JOIN coverart_covers c ON c.release_group_id = wanted.id
	LEFT JOIN apple_copyrights a ON a.barcode = g.barcode`

func (r *PostgresStoreFacts) Stored(ctx context.Context, key store.Key) (store.Stored, error) {
	kind := storeKindText(key.Kind)
	var outcome string
	var stored store.Stored
	var members []string
	err := r.pool.QueryRow(ctx, storedLinkSQL, kind, string(key.YouTube)).Scan(&outcome, &stored.Link.Version, &stored.Link.At, &members)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Stored{}, nil
	}
	if err != nil {
		return store.Stored{}, fmt.Errorf("read a stored link: %w", err)
	}
	ids := make([]core.MusicBrainzID, len(members))
	for i, m := range members {
		ids[i] = core.MusicBrainzID(m)
	}
	link, err := store.NewLink(outcomeOf(outcome), ids)
	if err != nil {
		return store.Stored{}, fmt.Errorf("read a stored link: %w", err)
	}
	stored.Link.Link, stored.HasLink = link, true
	if stored.Details, err = r.fetchedTimes(ctx, storedDetailsSQL, kind, members); err != nil {
		return store.Stored{}, err
	}
	if stored.Listens, err = r.fetchedTimes(ctx, storedListensSQL, members); err != nil {
		return store.Stored{}, err
	}
	if key.Kind != find.KindAlbum || len(members) == 0 {
		return stored, nil
	}
	var releasesAt, coverAt, copyrightAt *time.Time
	var barcode string
	if err := r.pool.QueryRow(ctx, storedAlbumSQL, members[0]).Scan(&releasesAt, &barcode, &coverAt, &copyrightAt); err != nil {
		return store.Stored{}, fmt.Errorf("read a stored album: %w", err)
	}
	stored.Barcode = store.Barcode(barcode)
	stored.Releases, stored.Cover, stored.Copyright = fetchedOf(releasesAt), fetchedOf(coverAt), fetchedOf(copyrightAt)
	return stored, nil
}

func fetchedOf(at *time.Time) store.Fetched {
	if at == nil {
		return store.Fetched{}
	}
	return store.FetchedAt(*at)
}

func (r *PostgresStoreFacts) fetchedTimes(ctx context.Context, sql string, args ...any) (map[core.MusicBrainzID]store.Fetched, error) {
	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("read stored fetch times: %w", err)
	}
	defer rows.Close()
	out := map[core.MusicBrainzID]store.Fetched{}
	for rows.Next() {
		var id string
		var at time.Time
		if err := rows.Scan(&id, &at); err != nil {
			return nil, fmt.Errorf("scan stored fetch times: %w", err)
		}
		out[core.MusicBrainzID(id)] = store.FetchedAt(at)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("read stored fetch times: %w", err)
	}
	return out, nil
}

const (
	saveLinkSQL = `
		INSERT INTO search_youtube_links (kind, youtube_id, outcome, rule_version, linked_at) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (kind, youtube_id) DO UPDATE SET outcome = EXCLUDED.outcome, rule_version = EXCLUDED.rule_version, linked_at = EXCLUDED.linked_at`
	dropLinkMembersSQL = `DELETE FROM search_youtube_link_members WHERE kind = $1 AND youtube_id = $2`
	addLinkMembersSQL  = `
		INSERT INTO search_youtube_link_members (kind, youtube_id, musicbrainz_id)
		SELECT $1, $2, id FROM unnest($3::uuid[]) AS id ON CONFLICT DO NOTHING`
)

func (r *PostgresStoreFacts) SaveLink(ctx context.Context, key store.Key, link store.Link, now time.Time) error {
	kind, id := storeKindText(key.Kind), string(key.YouTube)
	err := database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := execIn(ctx, tx, saveLinkSQL, kind, id, outcomeTexts[link.Outcome()], store.RuleVersion, now); err != nil {
			return err
		}
		if err := execIn(ctx, tx, dropLinkMembersSQL, kind, id); err != nil {
			return err
		}
		return execIn(ctx, tx, addLinkMembersSQL, kind, id, idTexts(link.Members()))
	})
	if err != nil {
		return fmt.Errorf("save a store link: %w", err)
	}
	return nil
}

const (
	addTagsFrom = ` (SELECT $1::uuid, name, genre, votes FROM unnest($2::text[], $3::bool[], $4::bigint[]) AS t(name, genre, votes))`

	dropRecordingTagsSQL = `DELETE FROM musicbrainz_recording_tags WHERE recording_id = $1`
	addRecordingTagsSQL  = `INSERT INTO musicbrainz_recording_tags (recording_id, name, genre, votes)` + addTagsFrom +
		` ON CONFLICT (recording_id, name) DO UPDATE SET genre = EXCLUDED.genre, votes = EXCLUDED.votes`
	dropReleaseGroupTagsSQL = `DELETE FROM musicbrainz_release_group_tags WHERE release_group_id = $1`
	addReleaseGroupTagsSQL  = `INSERT INTO musicbrainz_release_group_tags (release_group_id, name, genre, votes)` + addTagsFrom +
		` ON CONFLICT (release_group_id, name) DO UPDATE SET genre = EXCLUDED.genre, votes = EXCLUDED.votes`
	dropArtistTagsSQL = `DELETE FROM musicbrainz_artist_tags WHERE artist_id = $1`
	addArtistTagsSQL  = `INSERT INTO musicbrainz_artist_tags (artist_id, name, genre, votes)` + addTagsFrom +
		` ON CONFLICT (artist_id, name) DO UPDATE SET genre = EXCLUDED.genre, votes = EXCLUDED.votes`

	addCreditsFrom = ` SELECT $1::uuid, ord - 1, artist_id, name FROM unnest($2::uuid[], $3::text[]) WITH ORDINALITY AS c(artist_id, name, ord)`

	dropRecordingCreditsSQL    = `DELETE FROM musicbrainz_recording_credits WHERE recording_id = $1`
	addRecordingCreditsSQL     = `INSERT INTO musicbrainz_recording_credits (recording_id, position, artist_id, name)` + addCreditsFrom
	dropReleaseGroupCreditsSQL = `DELETE FROM musicbrainz_release_group_credits WHERE release_group_id = $1`
	addReleaseGroupCreditsSQL  = `INSERT INTO musicbrainz_release_group_credits (release_group_id, position, artist_id, name)` + addCreditsFrom
)

func replaceTags(ctx context.Context, tx pgx.Tx, drop, add string, entity core.MusicBrainzID, tags []store.Tag) error {
	names, genres, votes := make([]string, 0, len(tags)), make([]bool, 0, len(tags)), make([]int64, 0, len(tags))
	for _, t := range tags {
		if t.Name == "" {
			continue
		}
		names, genres, votes = append(names, t.Name), append(genres, t.Genre), append(votes, int64(max(t.Votes, 0)))
	}
	if err := execIn(ctx, tx, drop, string(entity)); err != nil {
		return err
	}
	return execIn(ctx, tx, add, string(entity), names, genres, votes)
}

func replaceCredits(ctx context.Context, tx pgx.Tx, drop, add string, entity core.MusicBrainzID, credits []store.Credit) error {
	artists, names := make([]string, 0, len(credits)), make([]string, 0, len(credits))
	for _, c := range credits {
		artists, names = append(artists, string(c.Artist)), append(names, c.Name)
	}
	if err := execIn(ctx, tx, drop, string(entity)); err != nil {
		return err
	}
	return execIn(ctx, tx, add, string(entity), artists, names)
}

const saveArtistSQL = `
	INSERT INTO musicbrainz_artists (musicbrainz_id, name, area, rating, rating_votes, fetched_at) VALUES ($1, $2, $3, $4, $5, $6)
	ON CONFLICT (musicbrainz_id) DO UPDATE SET name = EXCLUDED.name, area = EXCLUDED.area, rating = EXCLUDED.rating,
		rating_votes = EXCLUDED.rating_votes, fetched_at = EXCLUDED.fetched_at`

func (r *PostgresStoreFacts) SaveArtist(ctx context.Context, artist store.Artist, now time.Time) error {
	err := database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := execIn(ctx, tx, saveArtistSQL, string(artist.MusicBrainz), artist.Name, artist.Area, nullableRating(artist.Rating), artist.Rating.Votes, now); err != nil {
			return err
		}
		return replaceTags(ctx, tx, dropArtistTagsSQL, addArtistTagsSQL, artist.MusicBrainz, artist.Tags)
	})
	if err != nil {
		return fmt.Errorf("save a MusicBrainz artist: %w", err)
	}
	return nil
}

const saveReleaseGroupSQL = `
	INSERT INTO musicbrainz_release_groups (musicbrainz_id, title, release_type, live, first_release_year, rating, rating_votes, fetched_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	ON CONFLICT (musicbrainz_id) DO UPDATE SET title = EXCLUDED.title, release_type = EXCLUDED.release_type, live = EXCLUDED.live,
		first_release_year = EXCLUDED.first_release_year, rating = EXCLUDED.rating, rating_votes = EXCLUDED.rating_votes,
		fetched_at = EXCLUDED.fetched_at`

func (r *PostgresStoreFacts) SaveReleaseGroup(ctx context.Context, group store.ReleaseGroup, now time.Time) error {
	err := database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := execIn(ctx, tx, saveReleaseGroupSQL, string(group.MusicBrainz), group.Title, string(group.Release), group.Live, nullableYear(group.Year), nullableRating(group.Rating), group.Rating.Votes, now); err != nil {
			return err
		}
		if err := replaceTags(ctx, tx, dropReleaseGroupTagsSQL, addReleaseGroupTagsSQL, group.MusicBrainz, group.Tags); err != nil {
			return err
		}
		return replaceCredits(ctx, tx, dropReleaseGroupCreditsSQL, addReleaseGroupCreditsSQL, group.MusicBrainz, group.Credits)
	})
	if err != nil {
		return fmt.Errorf("save a MusicBrainz release group: %w", err)
	}
	return nil
}

const saveReleasesSQL = `UPDATE musicbrainz_release_groups SET label = $2, barcode = $3, releases_fetched_at = $4 WHERE musicbrainz_id = $1`

func (r *PostgresStoreFacts) SaveReleases(ctx context.Context, releaseGroup core.MusicBrainzID, releases store.Releases, now time.Time) error {
	if _, err := r.pool.Exec(ctx, saveReleasesSQL, string(releaseGroup), nullableText(releases.Label), nullableText(string(releases.Barcode)), now); err != nil {
		return fmt.Errorf("save the releases of a MusicBrainz release group: %w", err)
	}
	return nil
}

const (
	saveRecordingSQL = `
		INSERT INTO musicbrainz_recordings (musicbrainz_id, title, length_ms, first_release_year, rating, rating_votes, fetched_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (musicbrainz_id) DO UPDATE SET title = EXCLUDED.title, length_ms = EXCLUDED.length_ms,
			first_release_year = EXCLUDED.first_release_year, rating = EXCLUDED.rating, rating_votes = EXCLUDED.rating_votes,
			fetched_at = EXCLUDED.fetched_at`
	dropISRCsSQL = `DELETE FROM musicbrainz_isrcs WHERE recording_id = $1`
	addISRCsSQL  = `
		INSERT INTO musicbrainz_isrcs (recording_id, isrc) SELECT $1, isrc FROM unnest($2::text[]) AS isrc ON CONFLICT DO NOTHING`
	dropComposersSQL = `DELETE FROM musicbrainz_composers WHERE recording_id = $1`
	addComposersSQL  = `
		INSERT INTO musicbrainz_composers (recording_id, work_id, artist_id, name)
		SELECT $1, work_id, artist_id, name FROM unnest($2::uuid[], $3::uuid[], $4::text[]) AS c(work_id, artist_id, name)
		ON CONFLICT DO NOTHING`
)

func (r *PostgresStoreFacts) SaveRecording(ctx context.Context, recording store.Recording, now time.Time) error {
	id := string(recording.MusicBrainz)
	isrcs := slices.DeleteFunc(slices.Clone(recording.ISRCs), func(isrc string) bool { return !storedISRC.MatchString(isrc) })
	works, artists, names := make([]string, 0, len(recording.Composers)), make([]string, 0, len(recording.Composers)), make([]string, 0, len(recording.Composers))
	for _, c := range recording.Composers {
		works, artists, names = append(works, string(c.Work)), append(artists, string(c.Artist)), append(names, c.Name)
	}
	var length *int64
	if millis := millisOf(recording.Length); millis > 0 {
		length = &millis
	}
	err := database.InTx(ctx, r.pool, func(tx pgx.Tx) error {
		if err := execIn(ctx, tx, saveRecordingSQL, id, recording.Title, length, nullableYear(recording.Year), nullableRating(recording.Rating), recording.Rating.Votes, now); err != nil {
			return err
		}
		if err := execIn(ctx, tx, dropISRCsSQL, id); err != nil {
			return err
		}
		if err := execIn(ctx, tx, addISRCsSQL, id, isrcs); err != nil {
			return err
		}
		if err := execIn(ctx, tx, dropComposersSQL, id); err != nil {
			return err
		}
		if err := execIn(ctx, tx, addComposersSQL, id, works, artists, names); err != nil {
			return err
		}
		if err := replaceTags(ctx, tx, dropRecordingTagsSQL, addRecordingTagsSQL, recording.MusicBrainz, recording.Tags); err != nil {
			return err
		}
		return replaceCredits(ctx, tx, dropRecordingCreditsSQL, addRecordingCreditsSQL, recording.MusicBrainz, recording.Credits)
	})
	if err != nil {
		return fmt.Errorf("save a MusicBrainz recording: %w", err)
	}
	return nil
}

const saveListensSQL = `
	INSERT INTO listenbrainz_counts (musicbrainz_id, listens, listeners, fetched_at)
	SELECT id, CASE WHEN known THEN listens END, CASE WHEN known THEN listeners END, $5
	FROM unnest($1::uuid[], $2::bigint[], $3::bigint[], $4::bool[]) AS c(id, listens, listeners, known)
	ON CONFLICT (musicbrainz_id) DO UPDATE SET listens = EXCLUDED.listens, listeners = EXCLUDED.listeners, fetched_at = EXCLUDED.fetched_at`

func (r *PostgresStoreFacts) SaveListens(ctx context.Context, counts []store.ListenCount, now time.Time) error {
	ids, listens, listeners, known := make([]string, len(counts)), make([]int64, len(counts)), make([]int64, len(counts)), make([]bool, len(counts))
	for i, c := range counts {
		ids[i], listens[i], listeners[i], known[i] = string(c.MusicBrainz), max(c.Listens, 0), max(c.Listeners, 0), c.Known
	}
	if _, err := r.pool.Exec(ctx, saveListensSQL, ids, listens, listeners, known, now); err != nil {
		return fmt.Errorf("save ListenBrainz counts: %w", err)
	}
	return nil
}

const saveCoverSQL = `
	INSERT INTO coverart_covers (release_group_id, url, fetched_at) VALUES ($1, $2, $3)
	ON CONFLICT (release_group_id) DO UPDATE SET url = EXCLUDED.url, fetched_at = EXCLUDED.fetched_at`

func (r *PostgresStoreFacts) SaveCover(ctx context.Context, releaseGroup core.MusicBrainzID, cover store.Cover, now time.Time) error {
	var url *string
	if cover.Found {
		url = nullableText(cover.URL)
	}
	if _, err := r.pool.Exec(ctx, saveCoverSQL, string(releaseGroup), url, now); err != nil {
		return fmt.Errorf("save a Cover Art Archive cover: %w", err)
	}
	return nil
}

const saveCopyrightSQL = `
	INSERT INTO apple_copyrights (barcode, copyright, fetched_at) VALUES ($1, $2, $3)
	ON CONFLICT (barcode) DO UPDATE SET copyright = EXCLUDED.copyright, fetched_at = EXCLUDED.fetched_at`

func (r *PostgresStoreFacts) SaveCopyright(ctx context.Context, barcode store.Barcode, copyright store.Copyright, now time.Time) error {
	var text *string
	if copyright.Found {
		text = nullableText(copyright.Text)
	}
	if _, err := r.pool.Exec(ctx, saveCopyrightSQL, string(barcode), text, now); err != nil {
		return fmt.Errorf("save an Apple copyright: %w", err)
	}
	return nil
}

func (r *PostgresStoreFacts) Appearances(ctx context.Context, channel core.ProviderExternalID) (artist.Appearances, error) {
	return artist.Appearances{}, nil
}

func (r *PostgresStoreFacts) SaveAppearances(ctx context.Context, channel core.ProviderExternalID, candidates []store.AppearanceCandidate, now time.Time) error {
	return nil
}

func (r *PostgresStoreFacts) SaveAppearanceLink(ctx context.Context, channel core.ProviderExternalID, collection store.AppleCollectionID, link artist.AppearanceLink, now time.Time) error {
	return nil
}
