import { asPlaylistId, asTrackId } from '@shared/catalog';
import { asStringArray } from '@shared/apiClient';
import { installFetch, parseJson } from '@testing/typedDoubles';
import type { PlaylistResponse } from '@shared/catalog';
import { apiClientPlaylistsPort } from '@testing/apiClientPorts';
import { signInTestUser } from '@testing/signInTestUser';
import { playlistResponseFactory, trackResponseFactory } from '@testing/factories';
import { ApiError } from '@shared/failure';

import { createMemoryPlaylistsPort } from '@testing/fakes/library/inMemoryPlaylistsPort';
import type { PlaylistsPort } from '@features/library';
const { __http, fakeFetch } = require('@testing/doubles/fetch.js');

const URL_ORIGIN_PATTERN = /^[a-z]+:\/\/[^/]+/;
const TWO_TRACKS_ADDED = 2;
const NO_CONTENT_STATUS = 204;
const NOT_FOUND_STATUS = 404;
const PLAYLISTS_PATH = '/v1/playlists';
const PLAYLIST_PATH_PATTERN = /^\/v1\/playlists\/([^/]+)$/;
const TRACKS_PATH_PATTERN = /^\/v1\/playlists\/([^/]+)\/tracks(\/batch)?$/;

const t1 = asTrackId('t1');
const t2 = asTrackId('t2');

interface FakeRow {
  summary: PlaylistResponse;
  trackIds: string[];
}

function bodyOf(init: RequestInit | undefined): Record<string, unknown> {
  return parseJson<Record<string, unknown>>(String(init?.body ?? '{}'));
}

function wireTrack(id: string): Record<string, unknown> {
  const track = trackResponseFactory.build({
    id: asTrackId(id),
    title: id,
    artist: 'Artist',
    album: null,
    duration_seconds: null,
    added_at: '2026-01-01T00:00:00Z',
    artwork_url: null,
    year: null,
    genre: null,
    track_number: null,
    album_artist: null,
    isrc: null,
    acquisition_status: 'ready',
    failure_reason: null,
  });
  return { ...track };
}

function serveFakeServer(): PlaylistsPort {
  const rows = new Map<string, FakeRow>();
  let nextId = 1;
  function reply(method: string, path: string, response: object) {
    return __http.replyOnce(`${method} ${path}`, response);
  }
  function missing(method: string, path: string) {
    return reply(method, path, { status: NOT_FOUND_STATUS, json: { detail: 'not found' } });
  }
  function recount(row: FakeRow) {
    row.summary = { ...row.summary, track_count: row.trackIds.length };
  }

  installFetch((url: string, init?: RequestInit) => {
    const [path = '', query = ''] = String(url).replace(URL_ORIGIN_PATTERN, '').split('?');
    const method = String(init?.method ?? 'GET').toUpperCase();
    const one = PLAYLIST_PATH_PATTERN.exec(path)?.[1];
    const tracksOf = TRACKS_PATH_PATTERN.exec(path);
    const row = rows.get(one ?? tracksOf?.[1] ?? '');

    if (path === PLAYLISTS_PATH && method === 'GET') {
      const params = new URLSearchParams(query);
      const limit = params.has('limit') ? Number(params.get('limit')) : rows.size;
      const offset = Number(params.get('offset') ?? 0);
      const all = [...rows.values()].map((r) => r.summary);
      reply('GET', path, { json: { items: all.slice(offset, offset + limit), total: all.length } });
    } else if (path === PLAYLISTS_PATH && method === 'POST') {
      const id = `p${nextId++}`;
      const now = '2026-01-01T00:00:00Z';
      const summary: PlaylistResponse = playlistResponseFactory.build({
        id: asPlaylistId(id),
        name: String(bodyOf(init).name),
        track_count: 0,
        preview_artwork_urls: [],
        created_at: now,
        updated_at: now,
      });
      rows.set(id, { summary, trackIds: [] });
      reply('POST', path, { json: summary });
    } else if (one !== undefined && method === 'GET') {
      if (row === undefined) missing(method, path);
      else {
        const tracks = row.trackIds.map(wireTrack);
        reply(method, path, { json: { ...row.summary, total_duration_seconds: 0, tracks } });
      }
    } else if (one !== undefined && method === 'PATCH') {
      if (row === undefined) missing(method, path);
      else {
        row.summary = { ...row.summary, name: String(bodyOf(init).name) };
        reply(method, path, { json: row.summary });
      }
    } else if (one !== undefined && method === 'DELETE') {
      if (row === undefined) missing(method, path);
      else {
        rows.delete(one);
        reply(method, path, { status: NO_CONTENT_STATUS });
      }
    } else if (tracksOf !== null && method === 'POST') {
      if (row === undefined) missing(method, path);
      else {
        const requested = asStringArray(bodyOf(init).track_ids, 'track_ids');
        const fresh = requested.filter((id) => !row.trackIds.includes(id));
        row.trackIds.push(...fresh);
        recount(row);
        reply(method, path, {
          json: { added: fresh.length, skipped: requested.length - fresh.length },
        });
      }
    } else if (tracksOf !== null && method === 'DELETE') {
      if (row === undefined) missing(method, path);
      else {
        const gone = asStringArray(bodyOf(init).track_ids, 'track_ids');
        const before = row.trackIds.length;
        row.trackIds = row.trackIds.filter((id) => !gone.includes(id));
        recount(row);
        reply(method, path, { json: { removed: before - row.trackIds.length } });
      }
    }
    return fakeFetch(url, init);
  });
  return apiClientPlaylistsPort;
}

function abortedSignal(): AbortSignal {
  const controller = new AbortController();
  controller.abort();
  return controller.signal;
}

beforeEach(async () => {
  __http.reset();
  await signInTestUser();
});

afterEach(() => {
  global.fetch = fakeFetch;
});

describe.each<[string, () => PlaylistsPort]>([
  ['createMemoryPlaylistsPort', createMemoryPlaylistsPort],
  ['apiClient over HTTP', serveFakeServer],
])('%s satisfies the PlaylistsPort contract', (_name, freshPort) => {
  it('lists no playlists and a total of 0 for an empty store', async () => {
    const page = await freshPort().getPlaylists();

    expect(page.items).toEqual([]);
    expect(page.total).toBe(0);
  });

  it('lists a created playlist with a track_count of 0', async () => {
    const port = freshPort();

    await port.createPlaylist({ name: 'a' }, 'create-key');

    const page = await port.getPlaylists();
    expect(page.items).toHaveLength(1);
    expect(page.items[0]).toMatchObject({ name: 'a', track_count: 0 });
  });

  it('adds new tracks and refuses a track already in the playlist', async () => {
    const port = freshPort();
    const { id } = await port.createPlaylist({ name: 'a' }, 'create-key');

    const first = await port.addTracksToPlaylist(id, { track_ids: [t1, t2] });
    const again = await port.addTracksToPlaylist(id, { track_ids: [t1] });

    expect(first.added).toBe(TWO_TRACKS_ADDED);
    expect(again.added).toBe(0);
    expect((await port.getPlaylists()).items[0]?.track_count).toBe(TWO_TRACKS_ADDED);
  });

  it('reads back the tracks a playlist holds by its id', async () => {
    const port = freshPort();
    const { id } = await port.createPlaylist({ name: 'a' }, 'create-key');
    await port.addTracksToPlaylist(id, { track_ids: [t1, t2] });

    const detail = await port.getPlaylist(id);

    expect(detail.tracks.map((track) => track.id)).toEqual([t1, t2]);
  });

  it('rejects reading a playlist that does not exist with a 404 ApiError', async () => {
    const port = freshPort();
    const { id } = await port.createPlaylist({ name: 'a' }, 'create-key');
    await port.deletePlaylist(id);

    const read = port.getPlaylist(id);

    await expect(read).rejects.toBeInstanceOf(ApiError);
    await expect(read).rejects.toMatchObject({ status: NOT_FOUND_STATUS });
  });

  it('lowers track_count by 1 when a track is removed', async () => {
    const port = freshPort();
    const { id } = await port.createPlaylist({ name: 'a' }, 'create-key');
    await port.addTracksToPlaylist(id, { track_ids: [t1, t2] });

    await port.removeTracksFromPlaylist(id, { track_ids: [t1] });

    expect((await port.getPlaylists()).items[0]?.track_count).toBe(1);
  });

  it('lists the new name after a rename', async () => {
    const port = freshPort();
    const { id } = await port.createPlaylist({ name: 'a' }, 'create-key');

    await port.renamePlaylist(id, 'b');

    expect((await port.getPlaylists()).items[0]?.name).toBe('b');
  });

  it('drops a deleted playlist and rejects a second delete with a 404 ApiError', async () => {
    const port = freshPort();
    const { id } = await port.createPlaylist({ name: 'a' }, 'create-key');

    await port.deletePlaylist(id);

    expect((await port.getPlaylists()).items).toEqual([]);
    const second = port.deletePlaylist(id);
    await expect(second).rejects.toBeInstanceOf(ApiError);
    await expect(second).rejects.toMatchObject({ status: NOT_FOUND_STATUS });
  });

  it('serves one playlist when limit is 1 over 2 playlists', async () => {
    const port = freshPort();
    await port.createPlaylist({ name: 'a' }, 'create-key');
    await port.createPlaylist({ name: 'b' }, 'create-key');

    const page = await port.getPlaylists({ limit: 1 });

    expect(page.items).toHaveLength(1);
  });

  it('rejects getPlaylists with an AbortError when the signal is already aborted', async () => {
    const fetching = freshPort().getPlaylists({}, abortedSignal());

    await expect(fetching).rejects.toMatchObject({ name: 'AbortError' });
  });
});
