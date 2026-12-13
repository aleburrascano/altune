import {
  createHttpLibraryPort,
  createHttpPlaylistsPort,
} from '@features/library/adapters/http/libraryHttp';
import { createApiClient } from '@shared/apiClient';
import { ApiError, ContractError } from '@shared/failure';
import {
  albumGroupFactory,
  artistGroupFactory,
  listFeaturingResponseFactory,
  listTracksResponseFactory,
  playlistDetailFactory,
  playlistResponseFactory,
  trackDtoFactory,
  trackStatusFactory,
} from '@testing/factories';
import type { ScriptedReply } from '@testing/scriptedFetch';
import { acceptedReply, emptyReply, jsonReply, scriptedFetch } from '@testing/scriptedFetch';
import { describe, expect, it } from 'vitest';

const STATUS_OK = 200;
const STATUS_CREATED = 201;
const STATUS_NOT_FOUND = 404;
const STATUS_CONFLICT = 409;
const STATUS_INVALID = 400;
const TRACK_NUMBER = 7;
const TWO_REMOVED = 2;
const BASE = 'https://api.example.com';
const PAGE_SIZE = 50;
const SECOND_PAGE = 50;
const TOTAL = 120;
const TRACK_COUNT = 7;
const YEAR = 2001;

function wired(replies: readonly ScriptedReply[]) {
  const script = scriptedFetch(replies);
  const client = createApiClient(
    { baseUrl: BASE },
    {
      fetch: script.fetch,
      accessToken: () => Promise.resolve('tok'),
      newCorrelationId: () => 'corr-1',
    },
  );
  return {
    script,
    library: createHttpLibraryPort(client),
    playlists: createHttpPlaylistsPort(client),
  };
}

describe('the library port reading the details of a song', () => {
  it('reads the date added, album artist, genre, featured artists and why a download failed', async () => {
    const body = listTracksResponseFactory.build({
      items: [
        trackDtoFactory.build({
          id: 't-1',
          added_at: '2026-03-05T12:00:00Z',
          album_artist: 'Various Artists',
          genre: 'Dance',
          acquisition_status: 'failed',
          failure_message: 'No matching audio was found.',
          failure_reason: 'audio missing',
          featured_artists: [{ name: 'Guest Star', mbid: 'm-1', deezer_id: 42 }, { name: 'Solo' }],
        }),
        trackDtoFactory.build({ id: 't-2' }),
      ],
      total: 2,
    });
    const { library } = wired([jsonReply(STATUS_OK, body)]);

    const page = await library.tracks({
      scope: { by: 'all' },
      q: '',
      sort: null,
      offset: 0,
      limit: PAGE_SIZE,
    });

    expect(page.items[0]).toMatchObject({
      addedAt: '2026-03-05T12:00:00Z',
      albumArtist: 'Various Artists',
      genre: 'Dance',
      failureMessage: 'No matching audio was found.',
      failureReason: 'audio missing',
      featuredArtists: [
        { name: 'Guest Star', mbid: null, deezerId: null },
        { name: 'Solo', mbid: null, deezerId: null },
      ],
    });
    expect(page.items[1]).toMatchObject({
      albumArtist: null,
      genre: null,
      failureMessage: null,
      featuredArtists: [],
    });
  });

  it('reads the file facts of a song from its status', async () => {
    const { script, library } = wired([
      jsonReply(
        STATUS_OK,
        trackStatusFactory.build({
          server_facts: {
            completed_at: '2026-03-06T08:00:00Z',
            elapsed_ms: 9000,
            measured_seconds: 214.6,
            target_seconds: 215,
            source_codec: 'opus',
            source_kbps: 160,
            stored_bytes: 4_250_000,
          },
        }),
      ),
    ]);

    const facts = await library.facts('t-1');

    expect(script.requests[0]?.url).toBe(`${BASE}/v1/tracks/t-1/status`);
    expect(facts).toEqual({
      completedAt: '2026-03-06T08:00:00Z',
      measuredSeconds: 214.6,
      targetSeconds: 215,
      codec: 'opus',
      kbps: 160,
      storedBytes: 4_250_000,
    });
  });

  it('says there are no facts when the server sent none', async () => {
    const { library } = wired([jsonReply(STATUS_OK, { id: 't-1', acquisition_status: 'pending' })]);

    expect(await library.facts('t-1')).toBeNull();
  });

  it('refuses a status whose facts are not the documented shape', async () => {
    const { library } = wired([
      jsonReply(STATUS_OK, { id: 't-1', acquisition_status: 'ready', server_facts: {} }),
    ]);

    await expect(library.facts('t-1')).rejects.toBeInstanceOf(ContractError);
  });

  it('reads the total of the featuring list the server counted', async () => {
    const { library } = wired([
      jsonReply(STATUS_OK, listFeaturingResponseFactory.build({ items: [], total: TOTAL })),
    ]);

    const page = await library.featuring({ name: 'Guest Star', mbid: null, deezerId: null });

    expect(page.total).toBe(TOTAL);
  });
});

describe('the library port over HTTP', () => {
  it('asks for tracks with the search and the sort the server should apply, and reads the page', async () => {
    const body = listTracksResponseFactory.build({
      items: [
        trackDtoFactory.build({ id: 't-1', artwork_url: 'https://img.example.com/a.jpg' }),
        trackDtoFactory.build({ id: 't-2', artwork_url: 'javascript:alert(1)' }),
      ],
      total: TOTAL,
      has_more: true,
    });
    const { script, library } = wired([jsonReply(STATUS_OK, body)]);

    const page = await library.tracks({
      scope: { by: 'all' },
      q: 'first light',
      sort: 'az',
      offset: SECOND_PAGE,
      limit: PAGE_SIZE,
    });

    expect(script.requests[0]?.url).toBe(
      `${BASE}/v1/tracks?q=first+light&sort=az&limit=50&offset=50`,
    );
    expect(page).toMatchObject({ total: TOTAL, hasMore: true });
    expect(page.items[0]).toMatchObject({
      id: 't-1',
      album: 'Dawn',
      artworkUrl: 'https://img.example.com/a.jpg',
      durationSeconds: 215,
      status: 'ready',
    });
    expect(page.items[1]?.artworkUrl).toBeNull();
  });

  it.each([
    [{ by: 'album', identityKey: 'alb 1' } as const, 'album_key=alb+1'],
    [{ by: 'artist', identityKey: 'art/1' } as const, 'artist_key=art%2F1'],
  ])(
    'filters the tracks of %j by its identity key and sends no sort when it has none',
    async (scope, expected) => {
      const { script, library } = wired([jsonReply(STATUS_OK, listTracksResponseFactory.build())]);

      await library.tracks({ scope, q: '', sort: null, offset: 0, limit: PAGE_SIZE });

      expect(script.requests[0]?.url).toBe(`${BASE}/v1/tracks?limit=50&${expected}`);
    },
  );

  it('reads an acquisition status it does not know as unknown', async () => {
    const body = {
      ...listTracksResponseFactory.build(),
      items: [{ ...trackDtoFactory.build(), acquisition_status: 'quarantined' }],
    };
    const { library } = wired([jsonReply(STATUS_OK, body)]);

    const page = await library.tracks({
      scope: { by: 'all' },
      q: '',
      sort: 'recent',
      offset: 0,
      limit: 1,
    });

    expect(page.items[0]?.status).toBe('unknown');
  });

  it('turns a reply that lacks a field into a contract error naming it', async () => {
    const { library } = wired([jsonReply(STATUS_OK, { items: [], total: 0, has_more: false })]);

    await expect(
      library.tracks({ scope: { by: 'all' }, q: '', sort: 'recent', offset: 0, limit: 1 }),
    ).rejects.toThrow(ContractError);
  });

  it('lists albums and artists from their own endpoints', async () => {
    const { script, library } = wired([
      jsonReply(STATUS_OK, {
        items: [albumGroupFactory.build({ year: YEAR, track_count: TRACK_COUNT })],
        total: 1,
      }),
      jsonReply(STATUS_OK, { items: [artistGroupFactory.build()], total: 1 }),
    ]);
    const request = { q: '', sort: 'year', offset: 0, limit: PAGE_SIZE } as const;

    const albums = await library.albums(request);
    const artists = await library.artists({ ...request, sort: 'az' });

    expect(script.requests.map((sent) => sent.url)).toEqual([
      `${BASE}/v1/library/albums?sort=year&limit=50`,
      `${BASE}/v1/library/artists?sort=az&limit=50`,
    ]);
    expect(albums.items[0]).toMatchObject({
      identityKey: 'album-identity-1',
      album: 'Dawn',
      year: YEAR,
      trackCount: TRACK_COUNT,
    });
    expect(artists.items[0]).toMatchObject({
      identityKey: 'artist-identity-1',
      artist: 'Ada Artist',
    });
  });

  it('deletes a track and retries a download by its encoded id', async () => {
    const { script, library } = wired([emptyReply(), acceptedReply()]);

    await library.deleteTrack('t/1');
    await library.retryDownload('t/1');

    expect(script.requests.map((sent) => `${sent.method ?? ''} ${sent.url}`)).toEqual([
      `DELETE ${BASE}/v1/tracks/t%2F1`,
      `POST ${BASE}/v1/tracks/t%2F1/retry`,
    ]);
  });

  it('asks for the tracks featuring an artist by every key the link had, and reads the items', async () => {
    const { script, library } = wired([
      jsonReply(
        STATUS_OK,
        listFeaturingResponseFactory.build({
          items: [trackDtoFactory.build({ id: 'f-1', title: 'Duet' })],
          total: 1,
        }),
      ),
      jsonReply(STATUS_OK, listFeaturingResponseFactory.build()),
    ]);

    const tracks = await library.featuring({ name: 'Guest Star', mbid: 'm-1', deezerId: 42 });
    await library.featuring({ name: null, mbid: null, deezerId: 7 });

    expect(tracks.items.map((track) => track.title)).toEqual(['Duet']);
    expect(tracks.total).toBe(1);
    expect(script.requests.map((sent) => sent.url)).toEqual([
      `${BASE}/v1/tracks/featuring?name=Guest+Star&mbid=m-1&deezer_id=42`,
      `${BASE}/v1/tracks/featuring?deezer_id=7`,
    ]);
  });

  it('rejects a featuring reply without items as a contract failure', async () => {
    const { library } = wired([jsonReply(STATUS_OK, { total: 0 })]);

    await expect(
      library.featuring({ name: 'A', mbid: null, deezerId: null }),
    ).rejects.toBeInstanceOf(ContractError);
  });

  it('lets a missing track on delete come back as the server error', async () => {
    const { library } = wired([jsonReply(STATUS_NOT_FOUND, { code: 'library.track_not_found' })]);

    await expect(library.deleteTrack('gone')).rejects.toBeInstanceOf(ApiError);
  });
});

describe('the playlists port over HTTP', () => {
  it('lists playlists in the order the server was asked for', async () => {
    const { script, playlists } = wired([
      jsonReply(STATUS_OK, {
        items: [
          playlistResponseFactory.build({
            preview_artwork_urls: ['https://img.example.com/1.jpg'],
          }),
        ],
        total: 1,
      }),
    ]);

    const page = await playlists.list({
      q: '',
      sort: 'az',
      offset: SECOND_PAGE,
      limit: PAGE_SIZE,
    });

    expect(script.requests[0]?.url).toBe(`${BASE}/v1/playlists?sort=az&limit=50&offset=50`);
    expect(page.items[0]).toEqual({
      id: 'playlist-1',
      name: 'Morning',
      trackCount: 2,
      artworkUrls: ['https://img.example.com/1.jpg'],
      createdAt: '2026-01-01T00:00:00Z',
      updatedAt: '2026-01-01T00:00:00Z',
    });
  });

  it('sends the search text as q, and none when it is blank', async () => {
    const { script, playlists } = wired([
      jsonReply(STATUS_OK, { items: [], total: 0 }),
      jsonReply(STATUS_OK, { items: [], total: 0 }),
    ]);

    await playlists.list({ q: 'morning', sort: 'recent', offset: 0, limit: PAGE_SIZE });
    await playlists.list({ q: '', sort: 'recent', offset: 0, limit: PAGE_SIZE });

    expect(script.requests[0]?.url).toBe(`${BASE}/v1/playlists?q=morning&sort=recent&limit=50`);
    expect(script.requests[1]?.url).toBe(`${BASE}/v1/playlists?sort=recent&limit=50`);
  });

  it('reads a playlist with its tracks and length', async () => {
    const { script, playlists } = wired([
      jsonReply(STATUS_OK, playlistDetailFactory.build({ tracks: [trackDtoFactory.build()] })),
    ]);

    const detail = await playlists.detail('p/1');

    expect(script.requests[0]?.url).toBe(`${BASE}/v1/playlists/p%2F1`);
    expect(detail.totalDurationSeconds).toBe(playlistDetailFactory.build().total_duration_seconds);
    expect(detail.tracks[0]).toMatchObject({ id: 'track-1', title: 'First Light' });
  });

  it('creates with an idempotency key, renames by PATCH and deletes', async () => {
    const { script, playlists } = wired([
      jsonReply(STATUS_CREATED, playlistResponseFactory.build({ name: 'Road trip' })),
      jsonReply(STATUS_OK, playlistResponseFactory.build({ name: 'Night' })),
      emptyReply(),
    ]);

    const created = await playlists.create('Road trip', 'key-9');
    const renamed = await playlists.rename('p-1', 'Night');
    await playlists.remove('p-1');

    expect(created.name).toBe('Road trip');
    expect(renamed.name).toBe('Night');
    expect(script.requests[0]).toMatchObject({
      method: 'POST',
      url: `${BASE}/v1/playlists`,
      body: { name: 'Road trip' },
    });
    expect(script.requests[0]?.headers['idempotency-key']).toBe('key-9');
    expect(script.requests[1]).toMatchObject({
      method: 'PATCH',
      url: `${BASE}/v1/playlists/p-1`,
      body: { name: 'Night' },
    });
    expect(script.requests[2]).toMatchObject({ method: 'DELETE', url: `${BASE}/v1/playlists/p-1` });
  });

  it('adds and removes tracks as one batch each', async () => {
    const { script, playlists } = wired([
      jsonReply(STATUS_OK, { added: 2, skipped: 1 }),
      jsonReply(STATUS_OK, { removed: 2 }),
    ]);

    const outcome = await playlists.addTracks('p-1', ['t-1', 't-2', 't-3']);
    const removed = await playlists.removeTracks('p-1', ['t-1', 't-2']);

    expect(outcome).toEqual({ added: 2, skipped: 1 });
    expect(removed).toBe(TWO_REMOVED);
    expect(script.requests[0]).toMatchObject({
      method: 'POST',
      url: `${BASE}/v1/playlists/p-1/tracks/batch`,
      body: { track_ids: ['t-1', 't-2', 't-3'] },
    });
    expect(script.requests[1]).toMatchObject({
      method: 'DELETE',
      url: `${BASE}/v1/playlists/p-1/tracks`,
      body: { track_ids: ['t-1', 't-2'] },
    });
  });
});

describe('re-acquiring a track over HTTP', () => {
  it('posts to the reacquire route with the id escaped', async () => {
    const { script, library } = wired([acceptedReply()]);

    await library.reacquire('t/1');

    expect(script.requests[0]).toMatchObject({
      url: `${BASE}/v1/tracks/t%2F1/reacquire`,
      method: 'POST',
    });
  });

  it('rejects with the refusal so the screen can say why', async () => {
    const { library } = wired([jsonReply(STATUS_CONFLICT, { detail: 'busy', code: 'busy' })]);

    await expect(library.reacquire('t-1')).rejects.toBeInstanceOf(ApiError);
  });
});

describe('setting a track number over HTTP', () => {
  it('patches the number of the track', async () => {
    const { script, library } = wired([emptyReply()]);

    await library.setTrackNumber('t-1', TRACK_NUMBER);

    expect(script.requests[0]).toMatchObject({
      url: `${BASE}/v1/tracks/t-1/track-number`,
      method: 'PATCH',
      body: { track_number: TRACK_NUMBER },
    });
  });

  it('rejects when the server finds the number invalid', async () => {
    const { library } = wired([jsonReply(STATUS_INVALID, { detail: 'bad', code: 'bad' })]);

    await expect(library.setTrackNumber('t-1', TRACK_NUMBER)).rejects.toBeInstanceOf(ApiError);
  });

  it('reads the track number of a listed track', async () => {
    const body = listTracksResponseFactory.build({
      items: [trackDtoFactory.build({ id: 'a', track_number: TRACK_NUMBER })],
    });
    const { library } = wired([jsonReply(STATUS_OK, body)]);

    const page = await library.tracks({
      q: '',
      sort: null,
      offset: 0,
      limit: 1,
      scope: { by: 'all' },
    });

    expect(page.items[0]?.trackNumber).toBe(TRACK_NUMBER);
  });
});

describe('reordering a playlist over HTTP', () => {
  it('patches the whole new order in one call', async () => {
    const { script, playlists } = wired([emptyReply()]);

    await playlists.reorder('p/1', ['b', 'a']);

    expect(script.requests[0]).toMatchObject({
      url: `${BASE}/v1/playlists/p%2F1/tracks/reorder`,
      method: 'PATCH',
      body: { track_ids: ['b', 'a'] },
    });
  });

  it('rejects when the server refuses the order', async () => {
    const { playlists } = wired([jsonReply(STATUS_INVALID, { detail: 'bad', code: 'bad' })]);

    await expect(playlists.reorder('p-1', ['a'])).rejects.toBeInstanceOf(ApiError);
  });
});

describe('the group keys of a track over HTTP', () => {
  it('reads the album and artist keys, and none for a legacy track', async () => {
    const { library } = wired([
      jsonReply(STATUS_OK, {
        items: [
          trackDtoFactory.build({ id: 'a' }),
          { ...trackDtoFactory.build({ id: 'b' }), album_identity_key: null },
        ],
        total: 2,
        offset: 0,
        limit: 50,
        has_more: false,
      }),
    ]);

    const page = await library.tracks({
      q: '',
      sort: null,
      offset: 0,
      limit: PAGE_SIZE,
      scope: { by: 'all' },
    });

    expect(page.items[0]).toMatchObject({
      albumKey: 'album-identity-1',
      artistKey: 'artist-identity-1',
    });
    expect(page.items[1]).toMatchObject({ albumKey: null, artistKey: 'artist-identity-1' });
  });
});
