import { parseTrackResponse, parseTrackResponseLenient } from '@shared/apiClient';
import { testApis } from '@testing/test/api';
import { cryptoDouble } from '@testing/fakes/cryptoDouble';
import {
  instanceOrFail,
  parseJson,
  partialOf,
  unvalidatedTrackId,
  without,
} from '@testing/typedDoubles';
import {
  type CreateTrackRequest,
  type FeaturedArtist,
  type TrackResponse,
  asTrackId,
  type TrackId,
} from '@shared/catalog';
import { ContractError, NetworkError, isAbort } from '@shared/failure';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { expectAbortsInFlight } from '@shared/apiClient/__tests__/abortInFlight';
import { signedInWith } from '@shared/apiClient/__tests__/sessionLookup';
import { flushPromises } from '@testing/flushPromises';
import { listTracksResponseFactory, trackResponseFactory } from '@testing/factories';

const { __http } = require('@testing/doubles/fetch.js');
const {
  backfillFeaturedArtists,
  createTrack,
  deleteTrack,
  getAllTracks,
  getTracks,
  listTracksFeaturing,
  reacquireTrack,
  retryAcquisition,
} = testApis.tracks;
const __crypto = cryptoDouble;

const MAX_ALL_TRACKS = 10_000;
const SERVER_PAGE_CAP = 2000;
const UUID_V4_PATTERN = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const BACKFILL_DEADLINE_MS = 90_000;
const BACKFILL_BATCH_SIZE = 10_000;
const TWO_TRACKS = 2;
const THREE_TRACKS = 3;
const TWO_REQUESTS = 2;
const TOTAL_CLAIMED_BY_BROKEN_SERVER = 99;
const HUGE_TOTAL = 1_000_000;
const UUID_V4 = /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;

beforeEach(() => {
  signedInWith();
});

function trackResponse(overrides: Partial<TrackResponse> = {}): TrackResponse {
  const defaults = trackResponseFactory.build({
    id: asTrackId('t1'),
    title: 'Kid A',
    artist: 'Radiohead',
    album: null,
    duration_seconds: null,
    added_at: '2024-01-01T00:00:00Z',
    acquisition_status: 'ready',
    artwork_url: null,
    failure_reason: null,
    year: null,
    genre: null,
    track_number: null,
    album_artist: null,
    isrc: null,
  });
  return partialOf<TrackResponse>({ ...defaults, ...overrides });
}

function baseCreateBody(): CreateTrackRequest {
  return {
    title: 'Kid A',
    artist: 'Radiohead',
    album: null,
    duration_seconds: null,
    artwork_url: null,
    isrc: null,
    year: null,
    genre: null,
    album_artist: null,
    track_number: null,
  };
}

describe('getTracks', () => {
  it('sends q and sort together when the search box and a sort chip are both set', async () => {
    __http.reply('GET /v1/tracks', {
      status: 200,
      json: listTracksResponseFactory.build({ limit: 20 }),
    });

    await getTracks({ limit: 20, offset: 0, q: 'kid a', sort: 'az' });

    const params = new URLSearchParams(__http.last().query);
    expect(params.get('q')).toBe('kid a');
    expect(params.get('sort')).toBe('az');
    expect(params.get('limit')).toBe('20');
    expect(params.get('offset')).toBe('0');
  });

  it('sends only limit and offset when rehydrating a queue with neither q nor sort set', async () => {
    __http.reply('GET /v1/tracks', {
      status: 200,
      json: listTracksResponseFactory.build({ limit: 50 }),
    });

    await getTracks({ limit: 50, offset: 0 });

    const params = new URLSearchParams(__http.last().query);
    expect(params.has('q')).toBe(false);
    expect(params.has('sort')).toBe(false);
    expect(params.get('limit')).toBe('50');
    expect(params.get('offset')).toBe('0');
  });

  it('sends q alone for a title lookup with no sort chip active', async () => {
    __http.reply('GET /v1/tracks', {
      status: 200,
      json: listTracksResponseFactory.build({ limit: 200 }),
    });

    await getTracks({ limit: 200, offset: 0, q: 'Kid A' });

    const params = new URLSearchParams(__http.last().query);
    expect(params.get('q')).toBe('Kid A');
    expect(params.has('sort')).toBe(false);
  });

  it('omits q when it is the empty string, rather than sending an empty search term', async () => {
    __http.reply('GET /v1/tracks', {
      status: 200,
      json: listTracksResponseFactory.build({ limit: 20 }),
    });

    await getTracks({ limit: 20, offset: 0, q: '' });

    const params = new URLSearchParams(__http.last().query);
    expect(params.has('q')).toBe(false);
  });

  it('stringifies a zero limit and offset rather than omitting them', async () => {
    __http.reply('GET /v1/tracks', {
      status: 200,
      json: listTracksResponseFactory.build({ limit: 0 }),
    });

    await getTracks({ limit: 0, offset: 0 });

    const params = new URLSearchParams(__http.last().query);
    expect(params.get('limit')).toBe('0');
    expect(params.get('offset')).toBe('0');
  });

  it('rejects a track missing its identity_key as a ContractError naming the field', async () => {
    const keyless = without(trackResponseFactory.build(), 'identity_key');
    __http.reply('GET /v1/tracks', {
      status: 200,
      json: listTracksResponseFactory.build({
        items: [partialOf<TrackResponse>(keyless)],
        total: 1,
      }),
    });

    await expect(getTracks({ limit: 20, offset: 0 })).rejects.toMatchObject({
      name: 'ContractError',
      message: expect.stringContaining('identity_key'),
    });
  });

  it('rejects a response missing its required items array as a ContractError, not a silent partial', async () => {
    __http.reply('GET /v1/tracks', {
      status: 200,
      json: { total: 0, limit: 20, offset: 0, has_more: false },
    });

    await expect(getTracks({ limit: 20, offset: 0 })).rejects.toBeInstanceOf(ContractError);
  });

  it('rejects a null body as a ContractError rather than handing null to the caller', async () => {
    __http.reply('GET /v1/tracks', { status: 200, json: null });

    await expect(getTracks({ limit: 20, offset: 0 })).rejects.toBeInstanceOf(ContractError);
  });

  it('surfaces a transport failure as NetworkError rather than swallowing it', async () => {
    __http.fail('GET /v1/tracks');

    await expect(getTracks({ limit: 20, offset: 0 })).rejects.toBeInstanceOf(NetworkError);
  });

  it('forwards a caller abort signal so a superseded search stops its in-flight request', async () => {
    __http.hang('GET /v1/tracks');
    const controller = new AbortController();

    const pending = getTracks({ limit: 20, offset: 0, q: 'kid' }, controller.signal);
    while (__http.requests.length === 0) await flushPromises();
    controller.abort();

    await expect(pending).rejects.toThrow();
    expect(__http.last().signal.aborted).toBe(true);
  });
});

describe('createTrack', () => {
  it('POSTs the track with JSON content-type and no optional fields when neither is supplied', async () => {
    __http.reply('POST /v1/tracks', { status: 201, json: trackResponse() });

    await createTrack(baseCreateBody());

    const request = __http.last();
    expect(request.method).toBe('POST');
    expect(request.path).toBe('/v1/tracks');
    expect(request.headers['Content-Type']).toBe('application/json');
    const sent = parseJson<Record<string, unknown>>(request.body);
    expect(sent.featured_artists).toBeUndefined();
    expect(sent.source_url).toBeUndefined();
    expect(sent.title).toBe('Kid A');
    expect(sent.artist).toBe('Radiohead');
  });

  it('mints and sends an Idempotency-Key header so the server can collapse retries', async () => {
    __http.reply('POST /v1/tracks', { status: 201, json: trackResponse() });

    await createTrack(baseCreateBody());

    const key = __http.last().headers['Idempotency-Key'];
    expect(key).toMatch(UUID_V4_PATTERN);
  });

  it('mints a fresh v4 key for every create', async () => {
    __http.reply('POST /v1/tracks', { status: 201, json: trackResponse() });

    await createTrack(baseCreateBody());
    const first = __http.last().headers['Idempotency-Key'];
    await createTrack(baseCreateBody());
    const second = __http.last().headers['Idempotency-Key'];

    expect(first).not.toBe(second);
    expect(first).toMatch(UUID_V4);
  });

  it('forwards a caller-supplied idempotency key unchanged', async () => {
    __http.reply('POST /v1/tracks', { status: 201, json: trackResponse() });

    await createTrack(baseCreateBody(), 'stable-save-key-1');

    expect(__http.last().headers['Idempotency-Key']).toBe('stable-save-key-1');
  });

  it('serializes featured_artists and source_url when the caller supplies them', async () => {
    __http.reply('POST /v1/tracks', { status: 201, json: trackResponse() });
    const featured: FeaturedArtist[] = [{ name: 'Thom Yorke', mbid: 'mbid-1', deezer_id: 0 }];

    await createTrack({
      ...baseCreateBody(),
      featured_artists: featured,
      source_url: 'https://example.com/track',
    });

    const sent = parseJson<Record<string, unknown>>(__http.last().body);
    expect(sent.featured_artists).toEqual(featured);
    expect(sent.source_url).toBe('https://example.com/track');
  });

  it('resolves with the server track on success', async () => {
    __http.reply('POST /v1/tracks', {
      status: 201,
      json: trackResponse({ id: asTrackId('t1'), title: 'Kid A', acquisition_status: 'pending' }),
    });

    await expect(createTrack(baseCreateBody())).resolves.toMatchObject({
      id: 't1',
      acquisition_status: 'pending',
    });
  });
});

describe('deleteTrack', () => {
  it('DELETEs the exact track path and resolves void on 204', async () => {
    __http.reply('DELETE /v1/tracks/t1', { status: 204 });

    await expect(deleteTrack(asTrackId('t1'))).resolves.toBeUndefined();
    expect(__http.last().method).toBe('DELETE');
    expect(__http.last().path).toBe('/v1/tracks/t1');
  });
});

describe('track id path safety', () => {
  const endpoints = [
    ['deleteTrack', (id: TrackId) => deleteTrack(id)],
    ['retryAcquisition', (id: TrackId) => retryAcquisition(id)],
    ['reacquireTrack', (id: TrackId) => reacquireTrack(id)],
  ] as const;

  describe.each(endpoints)('%s', (_name, call) => {
    it.each(['t1/track-number', '..', '%2e%2e', 't1?x=1', 't1#frag', ''])(
      'refuses the id %p without sending a request',
      async (id) => {
        __http.replyAll({ status: 204 });

        await expect(call(unvalidatedTrackId(id))).rejects.toBeInstanceOf(ContractError);

        expect(__http.requests).toHaveLength(0);
      },
    );
  });
});

describe('retryAcquisition and reacquireTrack are distinct endpoints', () => {
  it('retryAcquisition POSTs to /retry', async () => {
    __http.reply('POST /v1/tracks/t1/retry', { status: 204 });

    await retryAcquisition(asTrackId('t1'));

    expect(__http.last().method).toBe('POST');
    expect(__http.last().path).toBe('/v1/tracks/t1/retry');
  });

  it('reacquireTrack POSTs to /reacquire, a different path from retry', async () => {
    __http.reply('POST /v1/tracks/t1/reacquire', { status: 204 });

    await reacquireTrack(asTrackId('t1'));

    expect(__http.last().method).toBe('POST');
    expect(__http.last().path).toBe('/v1/tracks/t1/reacquire');
  });

  it('retryAcquisition never touches the reacquire path', async () => {
    __http.reply('POST /v1/tracks/t1/retry', { status: 204 });

    await retryAcquisition(asTrackId('t1'));

    expect(__http.countFor('POST /v1/tracks/t1/reacquire')).toBe(0);
  });
});

describe('listTracksFeaturing', () => {
  it('sends mbid alone when only mbid is known', async () => {
    __http.reply('GET /v1/tracks/featuring', {
      status: 200,
      json: listTracksResponseFactory.build({ limit: 0 }),
    });

    await listTracksFeaturing({ name: '', mbid: 'mbid-1', deezer_id: null });

    const params = new URLSearchParams(__http.last().query);
    expect(params.get('mbid')).toBe('mbid-1');
    expect(params.has('deezer_id')).toBe(false);
    expect(params.has('name')).toBe(false);
  });

  it('sends deezer_id 0 because 0 is a valid id and the guard checks != null, not truthiness', async () => {
    __http.reply('GET /v1/tracks/featuring', {
      status: 200,
      json: listTracksResponseFactory.build({ limit: 0 }),
    });

    await listTracksFeaturing({ name: '', mbid: null, deezer_id: 0 });

    const params = new URLSearchParams(__http.last().query);
    expect(params.get('deezer_id')).toBe('0');
  });

  it('sends name alone when neither identifier is known', async () => {
    __http.reply('GET /v1/tracks/featuring', {
      status: 200,
      json: listTracksResponseFactory.build({ limit: 0 }),
    });

    await listTracksFeaturing({ name: 'Thom Yorke', mbid: null, deezer_id: null });

    const params = new URLSearchParams(__http.last().query);
    expect(params.get('name')).toBe('Thom Yorke');
    expect(params.has('mbid')).toBe(false);
    expect(params.has('deezer_id')).toBe(false);
  });

  it('omits name when it is the empty string, distinct from a real deezer_id of 0', async () => {
    __http.reply('GET /v1/tracks/featuring', {
      status: 200,
      json: listTracksResponseFactory.build({ limit: 0 }),
    });

    await listTracksFeaturing({ name: '', mbid: null, deezer_id: null });

    expect(__http.last().query).toBe('');
  });

  it('sends all three identity params together when all are known', async () => {
    __http.reply('GET /v1/tracks/featuring', {
      status: 200,
      json: listTracksResponseFactory.build({ limit: 0 }),
    });

    await listTracksFeaturing({ name: 'Thom Yorke', mbid: 'mbid-1', deezer_id: 42 });

    const params = new URLSearchParams(__http.last().query);
    expect(params.get('mbid')).toBe('mbid-1');
    expect(params.get('deezer_id')).toBe('42');
    expect(params.get('name')).toBe('Thom Yorke');
  });
});

describe('backfillFeaturedArtists', () => {
  it('POSTs the backfill endpoint and resolves the scanned/updated counts', async () => {
    __http.reply('POST /v1/tracks/featured-backfill', {
      status: 200,
      json: { scanned: 120, updated: 8, truncated: false, next_offset: 120 },
    });

    await expect(backfillFeaturedArtists()).resolves.toEqual({
      scanned: 120,
      updated: 8,
      truncated: false,
      nextOffset: 120,
    });
    expect(__http.last().method).toBe('POST');
    expect(__http.last().path).toBe('/v1/tracks/featured-backfill');
  });

  it.each([
    ['updated exceeds scanned', { scanned: 3, updated: 12 }],
    ['missing fields', {}],
    ['null fields', { scanned: null, updated: null }],
    ['non-numeric fields', { scanned: '40', updated: '3' }],
    ['fractional count', { scanned: 4.5, updated: 1 }],
    ['negative count', { scanned: 5, updated: -1 }],
    ['non-object body', ['a', 'b']],
  ])('rejects an off-contract body (%s) with a ContractError', async (_label, json) => {
    __http.reply('POST /v1/tracks/featured-backfill', { status: 200, json });

    await expect(backfillFeaturedArtists()).rejects.toBeInstanceOf(ContractError);
  });

  it('accepts a zero-count run', async () => {
    __http.reply('POST /v1/tracks/featured-backfill', {
      status: 200,
      json: { scanned: 0, updated: 0, truncated: false, next_offset: 0 },
    });

    await expect(backfillFeaturedArtists()).resolves.toEqual({
      scanned: 0,
      updated: 0,
      truncated: false,
      nextOffset: 0,
    });
  });
});

describe('backfillFeaturedArtists timeout', () => {
  it('is not aborted at 89_999 ms and rejects with a timeout NetworkError at 90_000 ms', async () => {
    jest.useFakeTimers();
    try {
      __http.hang('POST /v1/tracks/featured-backfill');

      const outcome = backfillFeaturedArtists().then(
        () => 'resolved',
        (error: unknown) => error,
      );
      await jest.advanceTimersByTimeAsync(BACKFILL_DEADLINE_MS - 1);
      expect(__http.last().signal.aborted).toBe(false);

      await jest.advanceTimersByTimeAsync(1);
      const error = await outcome;

      expect(error).toBeInstanceOf(NetworkError);
      expect(instanceOrFail(error, NetworkError).failure).toBe('timeout');
      expect(__http.last().signal.aborted).toBe(true);
    } finally {
      jest.useRealTimers();
    }
  });
});

describe('getAllTracks', () => {
  interface PageItem {
    id: string;
  }

  function page(items: readonly PageItem[], offset: number, total: number, hasMore: boolean) {
    return {
      status: 200,
      json: listTracksResponseFactory.build({
        items: items.map((it) => trackResponse({ id: asTrackId(it.id) })),
        total,
        limit: SERVER_PAGE_CAP,
        offset,
        has_more: hasMore,
      }),
    };
  }

  it('returns the single page when the server says there is no more', async () => {
    __http.reply('GET /v1/tracks', page([{ id: 'a' }, { id: 'b' }], 0, TWO_TRACKS, false));

    await expect(getAllTracks({})).resolves.toMatchObject({
      items: [{ id: 'a' }, { id: 'b' }],
      truncated: false,
    });
    expect(__http.countFor('GET /v1/tracks')).toBe(1);
  });

  it('follows has_more and offsets each request by what it has already collected', async () => {
    __http.replyOnce('GET /v1/tracks', page([{ id: 'a' }, { id: 'b' }], 0, THREE_TRACKS, true));
    __http.replyOnce('GET /v1/tracks', page([{ id: 'c' }], TWO_TRACKS, THREE_TRACKS, false));

    const all = await getAllTracks({});

    expect(all.items.map((t) => t.id)).toEqual(['a', 'b', 'c']);
    expect(__http.countFor('GET /v1/tracks')).toBe(TWO_REQUESTS);
    expect(new URLSearchParams(__http.requests[1]?.query).get('offset')).toBe('2');
  });

  it('requests the server cap as the page size, so a whole library is at most a few calls', async () => {
    __http.reply('GET /v1/tracks', page([], 0, 0, false));

    await getAllTracks({});

    expect(new URLSearchParams(__http.last().query).get('limit')).toBe('2000');
  });

  it('stops on an empty page even when the server still claims has_more, rather than looping forever', async () => {
    __http.reply('GET /v1/tracks', page([], 0, TOTAL_CLAIMED_BY_BROKEN_SERVER, true));

    await expect(getAllTracks({})).resolves.toEqual({ items: [], truncated: false });
    expect(__http.countFor('GET /v1/tracks')).toBe(1);
  });

  it('stops at MAX_ALL_TRACKS and warns, rather than paging an endless has_more forever', async () => {
    const fullPage = Array.from({ length: SERVER_PAGE_CAP }, (_, i) => ({ id: `t${i}` }));
    __http.reply('GET /v1/tracks', page(fullPage, 0, HUGE_TOTAL, true));
    const logs = recordLogs();

    const all = await getAllTracks({});

    expect(all.items).toHaveLength(MAX_ALL_TRACKS);
    expect(__http.countFor('GET /v1/tracks')).toBe(MAX_ALL_TRACKS / SERVER_PAGE_CAP);
    expect(logs.warnings).toContainEqual([expect.stringContaining('[library]'), expect.anything()]);
  });

  it('forwards q and sort to every page, so a filtered collection pages under the same filter', async () => {
    __http.replyOnce('GET /v1/tracks', page([{ id: 'a' }], 0, TWO_TRACKS, true));
    __http.replyOnce('GET /v1/tracks', page([{ id: 'b' }], 1, TWO_TRACKS, false));

    await getAllTracks({ q: 'radiohead', sort: 'az' });

    for (const request of __http.requests) {
      const params = new URLSearchParams(request.query);
      expect(params.get('q')).toBe('radiohead');
      expect(params.get('sort')).toBe('az');
    }
  });
});

describe('wire parsing', () => {
  function fullTrack(): Record<string, unknown> {
    const track = trackResponseFactory.build({
      id: asTrackId('t1'),
      title: 'Kid A',
      artist: 'Radiohead',
      album: null,
      duration_seconds: null,
      added_at: '2024-01-01T00:00:00Z',
      acquisition_status: 'ready',
      artwork_url: null,
      failure_reason: null,
      year: null,
      genre: null,
      track_number: null,
      album_artist: null,
      isrc: null,
    });
    return { ...track };
  }

  describe('parseTrackResponse', () => {
    it('parses a track without the optional failure_message or featured_artists', () => {
      const track = parseTrackResponse(fullTrack());
      expect(track.id).toBe('t1');
      expect(track).not.toHaveProperty('failure_message');
      expect(track).not.toHaveProperty('featured_artists');
    });

    it('parses the optional failure_message and featured_artists when present', () => {
      const track = parseTrackResponse({
        ...fullTrack(),
        acquisition_status: 'failed',
        failure_reason: 'download_failed',
        failure_message: 'download failed',
        featured_artists: [{ name: 'Thom Yorke', mbid: 'mb-1', deezer_id: 9 }],
      });
      expect(track.failure_message).toBe('download failed');
      expect(track.featured_artists).toEqual([{ name: 'Thom Yorke', mbid: 'mb-1', deezer_id: 9 }]);
    });

    it('keeps a failed track without a failure_message free of that key', () => {
      const track = parseTrackResponse({
        ...fullTrack(),
        acquisition_status: 'failed',
        failure_reason: 'no_source',
      });
      expect(track.failure_reason).toBe('no_source');
      expect(track).not.toHaveProperty('failure_message');
    });

    it('drops failure text on a track that is not failed, so it decodes into one acquisition state', () => {
      const track = parseTrackResponse({
        ...fullTrack(),
        acquisition_status: 'ready',
        failure_reason: 'no_source',
        failure_message: 'stale',
      });
      expect(track.acquisition_status).toBe('ready');
      expect(track.failure_reason).toBeNull();
      expect(track).not.toHaveProperty('failure_message');
    });

    it.each(['weird', true, null])(
      'reads an unknown AcquisitionStatusName (%p) as pending and keeps the track',
      (status) => {
        const track = parseTrackResponse({ ...fullTrack(), acquisition_status: status });

        expect(track.acquisition_status).toBe('pending');
        expect(track.title).toBe(fullTrack().title);
      },
    );
  });

  describe('parseTrackResponseLenient — the lenient SSE sibling of parseTrackResponse', () => {
    it('parses a valid payload identically to the strict parser, including optional fields', () => {
      const wire = {
        ...fullTrack(),
        acquisition_status: 'failed',
        failure_reason: 'download_failed',
        failure_message: 'download failed',
        featured_artists: [{ name: 'Thom Yorke', mbid: 'mb-1', deezer_id: 9 }],
      };
      expect(parseTrackResponseLenient(wire)).toEqual({
        ok: true,
        value: parseTrackResponse(wire),
      });
    });

    it('returns a contract failure instead of throwing when a required field is missing or the wrong type', () => {
      const rejected = [
        { ...fullTrack(), artist: 42 },
        { ...fullTrack(), title: undefined },
        null,
        [],
      ].map((wire) => parseTrackResponseLenient(wire).ok);
      expect(rejected).toEqual([false, false, false, false]);
    });

    it('coerces an off-type nullable field to null rather than rejecting the whole track', () => {
      const parsed = parseTrackResponseLenient({
        ...fullTrack(),
        duration_seconds: '210',
        year: '2020',
      });
      expect(parsed.ok && [parsed.value.duration_seconds, parsed.value.year]).toEqual([null, null]);
    });
  });

  describe('the list tracks page getTracks parses', () => {
    it('parses a page and maps each item through the track parser', async () => {
      __http.reply('GET /v1/tracks', {
        status: 200,
        json: { ...listTracksResponseFactory.build({ limit: 20 }), items: [fullTrack()], total: 1 },
      });

      const page = await getTracks({ limit: 20, offset: 0 });

      expect(page.items).toHaveLength(1);
      expect(page.total).toBe(1);
    });

    it('rejects a body whose items field is not an array', async () => {
      __http.reply('GET /v1/tracks', {
        status: 200,
        json: { ...listTracksResponseFactory.build({ limit: 0 }), items: 'nope' },
      });

      await expect(getTracks({ limit: 20, offset: 0 })).rejects.toThrow(ContractError);
    });
  });
});

describe('backfillFeaturedArtists paging', () => {
  it('sends the start offset and parses truncated and next_offset', async () => {
    __http.reply('POST /v1/tracks/featured-backfill', {
      status: 200,
      json: { scanned: 10000, updated: 3, truncated: true, next_offset: 20000 },
    });

    await expect(backfillFeaturedArtists(BACKFILL_BATCH_SIZE)).resolves.toEqual({
      scanned: 10000,
      updated: 3,
      truncated: true,
      nextOffset: 20000,
    });
    expect(__http.last().path).toBe('/v1/tracks/featured-backfill');
    expect(new URLSearchParams(__http.last().query).get('offset')).toBe('10000');
  });

  it('rejects a body without the paging fields with a ContractError', async () => {
    __http.reply('POST /v1/tracks/featured-backfill', {
      status: 200,
      json: { scanned: 1, updated: 1 },
    });

    await expect(backfillFeaturedArtists()).rejects.toBeInstanceOf(ContractError);
  });
});

describe('getAllTracks truncation and cancellation', () => {
  function fullPage(offset: number) {
    return {
      status: 200,
      json: listTracksResponseFactory.build({
        items: Array.from({ length: 2000 }, (_, i) =>
          trackResponse({ id: asTrackId(`t${offset + i}`) }),
        ),
        total: 1_000_000,
        limit: 2000,
        offset,
        has_more: true,
      }),
    };
  }

  it('reports truncated: true when the server has more than MAX_ALL_TRACKS rows', async () => {
    __http.reply('GET /v1/tracks', fullPage(0));
    recordLogs();

    const result = await getAllTracks({});

    expect(result.truncated).toBe(true);
    expect(result.items).toHaveLength(MAX_ALL_TRACKS);
  });

  it('reports truncated: false when the library fits under the cap', async () => {
    __http.reply('GET /v1/tracks', {
      status: 200,
      json: listTracksResponseFactory.build({
        items: [trackResponse({ id: asTrackId('a') })],
        limit: 2000,
      }),
    });

    await expect(getAllTracks({})).resolves.toMatchObject({ truncated: false });
  });

  it('stops paging before the next request once the signal is aborted', async () => {
    const controller = new AbortController();
    __http.reply('GET /v1/tracks', fullPage(0));
    controller.abort();

    await expect(getAllTracks({ signal: controller.signal })).rejects.toMatchObject({
      name: 'AbortError',
      message: 'Aborted',
    });
    expect(__http.countFor('GET /v1/tracks')).toBe(0);
  });

  describe('with the React Native AbortController polyfill', () => {
    function polyfillController(): AbortController {
      const { AbortController: Polyfill } = require('abort-controller/dist/abort-controller');
      const controller: unknown = new Polyfill();
      if (!isAbortController(controller)) throw new Error('the polyfill is not an AbortController');
      return controller;
    }

    function isAbortController(value: unknown): value is AbortController {
      return (
        typeof value === 'object' &&
        value !== null &&
        typeof Reflect.get(value, 'abort') === 'function' &&
        typeof Reflect.get(value, 'signal') === 'object'
      );
    }

    it('returns every item across pages', async () => {
      const controller = polyfillController();
      __http.reply('GET /v1/tracks', {
        status: 200,
        json: listTracksResponseFactory.build({
          items: [trackResponse({ id: asTrackId('a') }), trackResponse({ id: asTrackId('b') })],
          limit: 2000,
        }),
      });

      const all = await getAllTracks({ signal: controller.signal });

      expect(all.items.map((t) => t.id)).toEqual(['a', 'b']);
    });

    it('rejects an already-aborted signal with an error isAbort accepts', async () => {
      const controller = polyfillController();
      controller.abort();

      const error = await getAllTracks({ signal: controller.signal }).catch((e: unknown) => e);

      expect(isAbort(error)).toBe(true);
      expect(__http.countFor('GET /v1/tracks')).toBe(0);
    });
  });
});

describe('the Idempotency-Key via the uuid port', () => {
  it('sends the id minted by the uuid port as the Idempotency-Key', async () => {
    __crypto.nextUuid('fixed-track-id');
    __http.reply('POST /v1/tracks', { status: 201, json: trackResponse() });

    await createTrack(baseCreateBody());

    expect(__http.last().headers['Idempotency-Key']).toBe('fixed-track-id');
  });
});

describe('listTracksFeaturing abort', () => {
  it('aborts its in-flight request when the caller signal fires', async () => {
    await expectAbortsInFlight('GET /v1/tracks/featuring', (signal) =>
      listTracksFeaturing({ name: 'Lindsey', mbid: null, deezer_id: null }, signal),
    );
  });
});
