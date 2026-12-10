import { asTrackId } from '@shared/catalog';
import { installFetch } from '@testing/typedDoubles';
import type { QueueToSave } from '@features/playback/core/savedQueue';
import { ContractError } from '@shared/failure';

import { createMemoryPlaybackPort } from '@features/playback/__tests__/fakes';
import { createTestPlaybackHttp } from '@testing/test/api';
import type { PlaybackPort } from '@features/playback/ports/ports';
import { signInTestUser } from '@testing/signInTestUser';

const { __http, fakeFetch } = require('@testing/doubles/fetch.js');

const URL_ORIGIN_PATTERN = /^[a-z]+:\/\/[^/]+/;
const AUDIO_STREAM_PATH_PATTERN = /\/v1\/tracks\/t1\/audio$/;
const NOT_FOUND_STATUS = 404;
const NO_CONTENT_STATUS = 204;
const AUDIO_URLS_PATH = '/v1/audio-urls';
const QUEUE_PATH = '/v1/playback/queue-state';
const T1 = asTrackId('t1');
const T1_AUDIO = { url: 'https://cdn.test/t1.mp3', version: 'v1' };
const LYRICS = { plain: 'la la', synced_lines: [], writers: [], copyright: 'c' };

function queueState(trackIds: string[]): QueueToSave {
  return {
    trackIds: trackIds.map(asTrackId),
    currentIndex: 0,
    positionMs: 0,
    shuffled: false,
    repeatMode: 'off',
    source: null,
    naturalOrder: trackIds.map(asTrackId),
  };
}

function servePlaybackOverHttp(): PlaybackPort {
  let saved: unknown;
  installFetch((url: string, init?: RequestInit) => {
    const path = String(url).replace(URL_ORIGIN_PATTERN, '').split('?')[0] ?? '';
    const method = String(init?.method ?? 'GET').toUpperCase();
    if (method === 'POST' && path === AUDIO_URLS_PATH) {
      __http.replyOnce(`POST ${path}`, {
        json: { urls: [{ track_id: 't1', ...T1_AUDIO }] },
      });
    } else if (method === 'PUT' && path === QUEUE_PATH) {
      saved = JSON.parse(String(init?.body));
      __http.replyOnce(`PUT ${path}`, { status: NO_CONTENT_STATUS });
    } else if (method === 'GET' && path === QUEUE_PATH) {
      __http.replyOnce(`GET ${path}`, { json: saved });
    } else if (path.startsWith('/v1/discovery/lyrics') || path.endsWith('/audio/recover')) {
      __http.replyOnce(`${method} ${path}`, { status: NOT_FOUND_STATUS });
    }
    return fakeFetch(url, init);
  });
  return playbackHttp;
}

const playbackHttp = createTestPlaybackHttp({ pinnedUri: () => undefined });

beforeEach(async () => {
  __http.reset();
  await signInTestUser();
});

afterEach(() => {
  global.fetch = fakeFetch;
});

describe.each<[string, () => PlaybackPort, boolean]>([
  [
    'createMemoryPlaybackPort',
    () =>
      createMemoryPlaybackPort({
        audioUrls: { t1: T1_AUDIO },
        lyrics: { Known: LYRICS },
      }),
    false,
  ],
  ['playbackHttp over HTTP', servePlaybackOverHttp, true],
])('%s satisfies the PlaybackPort contract', (_name, portFor, overHttp) => {
  it('serves no urls and sends no request for an empty list', async () => {
    const port = portFor();

    await expect(port.fetchAudioUrls([])).resolves.toEqual([]);

    if (overHttp) expect(__http.requests).toHaveLength(0);
  });

  it('serves the url and version of a requested track', async () => {
    const port = portFor();

    await expect(port.fetchAudioUrls([T1])).resolves.toEqual([{ trackId: 't1', ...T1_AUDIO }]);
  });

  it('serves back the saved queue state and replaces it on a second save', async () => {
    const port = portFor();
    const a = queueState(['t1']);
    const b = queueState(['t2', 't3']);

    await port.saveQueueState(a);
    await expect(port.getQueueState()).resolves.toEqual({ ok: true, value: a });

    await port.saveQueueState(b);
    await expect(port.getQueueState()).resolves.toEqual({ ok: true, value: b });
  });

  it('rejects lyrics for an unknown title', async () => {
    const port = portFor();

    await expect(port.getLyrics({ title: 'Unknown' })).rejects.toBeDefined();
  });

  it('rejects recovery of an unknown track', async () => {
    const port = portFor();

    await expect(port.recoverAudio(asTrackId('unknown'))).rejects.toBeDefined();
  });

  it('builds the audio stream url from the track id', () => {
    const port = portFor();

    expect(port.audioStreamUrl(T1)).toMatch(AUDIO_STREAM_PATH_PATTERN);
  });
});

describe('playbackHttp wire', () => {
  it('refuses an http audio url with a ContractError', async () => {
    global.fetch = fakeFetch;
    __http.replyOnce(`POST ${AUDIO_URLS_PATH}`, {
      json: { urls: [{ track_id: 't1', url: 'http://cdn.test/t1.mp3', version: 'v1' }] },
    });

    await expect(playbackHttp.fetchAudioUrls([T1])).rejects.toBeInstanceOf(ContractError);
  });

  it('sends no subtitle param for an empty subtitle', async () => {
    global.fetch = fakeFetch;
    __http.replyOnce('GET /v1/discovery/lyrics', { json: LYRICS });

    await playbackHttp.getLyrics({ title: 'Known', subtitle: '' });

    expect(new URLSearchParams(__http.last().query).has('subtitle')).toBe(false);
    expect(__http.last().query).toContain('title=Known');
  });

  it('recovers audio with POST /v1/tracks/t1/audio/recover', async () => {
    global.fetch = fakeFetch;
    __http.replyOnce('POST /v1/tracks/t1/audio/recover', { status: NO_CONTENT_STATUS });

    await playbackHttp.recoverAudio(T1);

    expect(__http.last()).toMatchObject({ method: 'POST', path: '/v1/tracks/t1/audio/recover' });
  });
});
