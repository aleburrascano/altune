import { httpOfflinePort } from '@features/offline/adapters/http/offlineHttp';
import { installFetch } from '@testing/typedDoubles';
import { signInTestUser } from '@testing/signInTestUser';
import { asTrackId } from '@shared/catalog';

import { type OfflinePort } from '@features/offline/ports/ports';
import {
  createMemoryOfflinePort,
  type SeededAudioUrls,
} from '@features/offline/__tests__/memoryOfflinePort';

const { __http, fakeFetch } = require('@testing/doubles/fetch.js');

const AUDIO_URLS_PATH = '/v1/audio-urls';
const T1_URL = 'https://cdn.example.com/t1.mp3?sig=a';

type RecordedRequest = { path: string; method: string; body: string };

function wireUrls(urls: SeededAudioUrls, body: unknown): unknown {
  const parsed: { track_ids: string[] } = JSON.parse(String(body));
  const requested = parsed.track_ids;
  return {
    urls: requested
      .filter((id) => Object.hasOwn(urls, id))
      .map((id) => ({ track_id: id, url: urls[id]?.url, version: urls[id]?.version })),
  };
}

function serveAudioUrlsOverHttp(urls: SeededAudioUrls): OfflinePort {
  installFetch((url: string, init?: RequestInit) => {
    if (String(url).includes(AUDIO_URLS_PATH) && init?.method === 'POST') {
      __http.replyOnce(`POST ${AUDIO_URLS_PATH}`, { json: wireUrls(urls, init.body) });
    }
    return fakeFetch(url, init);
  });
  return httpOfflinePort;
}

beforeEach(async () => {
  await signInTestUser();
});

afterEach(() => {
  global.fetch = fakeFetch;
});

describe.each<[string, (urls: SeededAudioUrls) => OfflinePort]>([
  ['createMemoryOfflinePort', (urls) => createMemoryOfflinePort({ urls })],
  ['apiClient over HTTP', serveAudioUrlsOverHttp],
])('%s satisfies the OfflinePort contract', (name, portFor) => {
  it('resolves no urls for no track ids, sending nothing over the wire', async () => {
    const port = portFor({ t1: { url: T1_URL, version: 'v1' } });

    await expect(port.fetchAudioUrls([])).resolves.toEqual([]);

    if (name.startsWith('apiClient')) expect(__http.requests).toEqual([]);
  });

  it('resolves the seeded url and version of one track id', async () => {
    const port = portFor({ t1: { url: T1_URL, version: 'v1' } });

    await expect(port.fetchAudioUrls([asTrackId('t1')])).resolves.toEqual([
      { trackId: 't1', url: T1_URL, version: 'v1' },
    ]);
  });

  it('leaves out an id that only looks like a seeded one, without rejecting', async () => {
    const port = portFor({ t1: { url: T1_URL, version: 'v1' } });

    await expect(port.fetchAudioUrls([asTrackId('t1x')])).resolves.toEqual([]);
    await expect(port.fetchAudioUrls([asTrackId('t1x'), asTrackId('t1')])).resolves.toEqual([
      { trackId: 't1', url: T1_URL, version: 'v1' },
    ]);
  });

  it('serves the version the seed holds at the time of each call', async () => {
    const urls: SeededAudioUrls = { t1: { url: T1_URL, version: 'v1' } };
    const port = portFor(urls);

    const first = await port.fetchAudioUrls([asTrackId('t1')]);
    urls['t1'] = { url: T1_URL, version: 'v2' };
    const second = await port.fetchAudioUrls([asTrackId('t1')]);

    expect([first[0]?.version, second[0]?.version]).toEqual(['v1', 'v2']);
  });
});

describe('apiClient offline port', () => {
  it('sends POST /v1/audio-urls with the requested ids as track_ids', async () => {
    const port = serveAudioUrlsOverHttp({ t1: { url: T1_URL, version: 'v1' } });

    await port.fetchAudioUrls([asTrackId('t1')]);

    const sent: RecordedRequest = __http.last();
    expect({ method: sent.method, path: sent.path, body: JSON.parse(sent.body) }).toEqual({
      method: 'POST',
      path: AUDIO_URLS_PATH,
      body: { track_ids: ['t1'] },
    });
  });
});
