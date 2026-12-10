import { asPlaylistId, asTrackId } from '@shared/catalog';
import {
  playlistDetailResponseFactory,
  playlistResponseFactory,
  trackResponseFactory,
} from '@testing/factories';
import {
  findById,
  findByKey,
  toAlbumTile,
  toArtistTile,
  toPlaylistHero,
  toPlaylistTile,
  toTrackRow,
  trackIdsOf,
} from '@features/library/core/library/rows';

const TRACK_ID = asTrackId('t-1');
const SECONDS = 212;

describe('toTrackRow', () => {
  it('copies what a row shows into camelCase fields', () => {
    const row = toTrackRow(
      trackResponseFactory.build({
        id: TRACK_ID,
        title: 'Aerodynamic',
        artist: 'Daft Punk',
        album: 'Discovery',
        artwork_url: 'https://img/a.jpg',
        duration_seconds: SECONDS,
        acquisition_status: 'ready',
        failure_reason: null,
        failure_message: null,
        featured_artists: [],
      }),
    );

    expect(row).toEqual({
      id: TRACK_ID,
      title: 'Aerodynamic',
      artist: 'Daft Punk',
      artistLine: 'Daft Punk',
      album: 'Discovery',
      artworkUrl: 'https://img/a.jpg',
      durationSeconds: SECONDS,
      status: 'ready',
      failureMessage: null,
    });
  });

  it('appends the featured artists to the artist line only', () => {
    const row = toTrackRow(
      trackResponseFactory.build({
        artist: 'Daft Punk',
        featured_artists: [{ name: 'Pharrell', mbid: null, deezer_id: null }],
      }),
    );

    expect(row.artist).toBe('Daft Punk');
    expect(row.artistLine).toBe('Daft Punk, Pharrell');
  });

  it('carries the failure message of a failed track', () => {
    const row = toTrackRow(
      trackResponseFactory.build({
        acquisition_status: 'failed',
        failure_reason: 'no_source',
        failure_message: 'No source found',
      }),
    );

    expect(row.status).toBe('failed');
    expect(row.failureMessage).toBe('No source found');
  });
});

describe('toPlaylistTile and toPlaylistHero', () => {
  it('maps a playlist to a tile', () => {
    const id = asPlaylistId('p-1');
    const tile = toPlaylistTile(
      playlistResponseFactory.build({
        id,
        name: 'Road Trip',
        track_count: 12,
        preview_artwork_urls: ['a', 'b'],
      }),
    );

    expect(tile).toEqual({
      id,
      name: 'Road Trip',
      trackCount: 12,
      previewArtworkUrls: ['a', 'b'],
    });
  });

  it('maps a playlist detail to the hero data', () => {
    const hero = toPlaylistHero(
      playlistDetailResponseFactory.build({
        name: 'Late Night',
        track_count: 3,
        preview_artwork_urls: [],
        total_duration_seconds: SECONDS,
      }),
    );

    expect(hero).toEqual({
      name: 'Late Night',
      trackCount: 3,
      previewArtworkUrls: [],
      totalDurationSeconds: SECONDS,
    });
  });
});

describe('toAlbumTile and toArtistTile', () => {
  it('maps an album group', () => {
    const tile = toAlbumTile({
      key: 'al-1',
      identity_key: 'discovery|daft punk',
      album: 'Discovery',
      artist: 'Daft Punk',
      artwork_url: null,
      year: 2001,
      track_count: 14,
      most_recent_added_at: '2026-01-01T00:00:00Z',
    });

    expect(tile).toEqual({
      key: 'al-1',
      album: 'Discovery',
      artist: 'Daft Punk',
      artworkUrl: null,
      year: 2001,
    });
  });

  it('maps an artist group', () => {
    const tile = toArtistTile({
      key: 'ar-1',
      identity_key: 'daft punk',
      artist: 'Daft Punk',
      artwork_url: 'https://img/d.jpg',
      track_count: 14,
      most_recent_added_at: '2026-01-01T00:00:00Z',
    });

    expect(tile).toEqual({ key: 'ar-1', artist: 'Daft Punk', artworkUrl: 'https://img/d.jpg' });
  });
});

describe('lookups', () => {
  it('finds an item by id and answers undefined for an unknown id', () => {
    const items = [{ id: 'a' }, { id: 'b' }];

    expect(findById(items, 'b')).toBe(items[1]);
    expect(findById(items, 'z')).toBeUndefined();
  });

  it('finds an item by key and answers undefined for an unknown key', () => {
    const items = [{ key: 'a' }, { key: 'b' }];

    expect(findByKey(items, 'a')).toBe(items[0]);
    expect(findByKey(items, 'z')).toBeUndefined();
  });

  it('lists the id of a track and nothing for no track', () => {
    expect(trackIdsOf({ id: TRACK_ID })).toEqual([TRACK_ID]);
    expect(trackIdsOf(null)).toEqual([]);
  });
});
