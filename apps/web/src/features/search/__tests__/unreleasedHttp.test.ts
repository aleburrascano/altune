import { ContractError } from '@shared/failure';
import {
  unreleasedItemFactory,
  unreleasedResponseFactory,
  unreleasedSearchItemFactory,
  unreleasedSearchResponseFactory,
  unreleasedVersionFactory,
} from '@testing/factories';
import { jsonReply } from '@testing/scriptedFetch';
import { API_BASE, httpSearchPorts } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const STATUS_OK = 200;
const SOURCE = { provider: 'deezer', externalId: '1' };
const DURATION_S = 215;
const SLASHED_SOURCE = { provider: 'deezer', externalId: 'a/1' };

describe('an unreleased version', () => {
  it('reads where it can be opened and heard, and its own length and date', async () => {
    const version = unreleasedVersionFactory.build({
      title: 'Demo',
      open_url: 'https://host.example/demo',
      open_host: 'host.example',
      audio_links: [
        { provider: 'youtube', external_id: 'y1', url: 'https://youtube.example/y1' },
        { provider: 'youtube', external_id: 'y2', url: 'ftp://nope' },
      ],
      extras: { duration: DURATION_S, release_date: '2026-12-24' },
    });
    const { detail } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        unreleasedResponseFactory.build({
          items: [unreleasedItemFactory.build({ versions: [version] })],
        }),
      ),
    ]);

    const list = await detail.artistUnreleased(SOURCE, 'Ada', '');

    expect(list.items[0]?.versions[0]).toMatchObject({
      openUrl: 'https://host.example/demo',
      openHost: 'host.example',
      audioLinks: [{ provider: 'youtube', url: 'https://youtube.example/y1' }],
      durationSeconds: DURATION_S,
      releaseDate: '2026-12-24',
    });
  });

  it('offers no link for an address that is not a web page or a source it cannot name', async () => {
    const version = unreleasedVersionFactory.build({
      title: 'Demo',
      open_url: 'javascript:alert(1)',
      open_host: 'host.example',
      audio_links: [{ provider: 'unknown', external_id: 'y1', url: 'https://youtube.example/y1' }],
    });
    const { detail } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        unreleasedResponseFactory.build({
          items: [unreleasedItemFactory.build({ versions: [version] })],
        }),
      ),
    ]);

    const list = await detail.artistUnreleased(SOURCE, 'Ada', '');

    expect(list.items[0]?.versions[0]).toMatchObject({ openUrl: null, audioLinks: [] });
  });

  it('reads no length or date for a version sent without its extras', async () => {
    const version = { ...unreleasedVersionFactory.build(), extras: undefined };
    const { detail } = httpSearchPorts([
      jsonReply(STATUS_OK, {
        ...unreleasedResponseFactory.build(),
        items: [{ ...unreleasedItemFactory.build(), versions: [version] }],
      }),
    ]);

    const list = await detail.artistUnreleased(SOURCE, 'Ada', '');

    expect(list.items[0]?.versions[0]).toMatchObject({ durationSeconds: null, releaseDate: null });
  });
});

describe('an unreleased track found by a search', () => {
  it('reads its artist, its owned copy and the audio it can be heard from', async () => {
    const item = unreleasedSearchItemFactory.build({
      identity_key: 'u-9',
      title: 'Night Tape',
      best_version_title: 'Night Tape (demo)',
      cover_url: 'https://img.example/u9.jpg',
      genius_url: 'https://genius.example/u9',
      has_media: true,
      extras: { owned_track_id: 'lib-9', owned_acquisition_status: 'pending' },
      audio_links: [{ provider: 'youtube', external_id: 'y1', url: 'https://youtube.example/y1' }],
    });
    const { search } = httpSearchPorts([
      jsonReply(STATUS_OK, unreleasedSearchResponseFactory.build({ items: [item] })),
    ]);

    const found = await search.searchUnreleased('night');

    expect(found).toEqual([
      expect.objectContaining({
        identityKey: 'u-9',
        title: 'Night Tape',
        artistName: 'Ada Artist',
        bestVersionTitle: 'Night Tape (demo)',
        coverUrl: 'https://img.example/u9.jpg',
        geniusUrl: 'https://genius.example/u9',
        hasMedia: true,
        ownedTrackId: 'lib-9',
        ownedStatus: 'pending',
        audioLinks: [{ provider: 'youtube', externalId: 'y1' }],
      }),
    ]);
  });

  it('keeps only the audio links with a named source, an id and an address', async () => {
    const item = {
      ...unreleasedSearchItemFactory.build(),
      audio_links: [
        { provider: 'youtube', external_id: 'ok', url: 'https://youtube.example/ok' },
        { provider: 'Bad Name', external_id: 'b1', url: 'https://youtube.example/b1' },
        { provider: 'y', external_id: 'b2', url: 'https://youtube.example/b2' },
        { provider: 'youtube', external_id: '', url: 'https://youtube.example/b3' },
        { provider: 'youtube', external_id: 'b4', url: '' },
      ],
    };
    const { search } = httpSearchPorts([
      jsonReply(STATUS_OK, { ...unreleasedSearchResponseFactory.build(), items: [item] }),
    ]);

    const [found] = await search.searchUnreleased('night');

    expect(found?.audioLinks).toEqual([{ provider: 'youtube', externalId: 'ok' }]);
  });

  it.each([
    ['a link that is not an object', [null], 'audio_links[0]'],
    [
      'a link whose id is not text',
      [{ provider: 'youtube', external_id: 5, url: 'u' }],
      'audio_links[0].external_id',
    ],
    [
      'a link whose address is not text',
      [{ provider: 'youtube', external_id: 'b2', url: 7 }],
      'audio_links[0].url',
    ],
    ['a list that is not a list', 'youtube', 'audio_links'],
    ['no list', undefined, 'audio_links'],
  ])('refuses %s, naming the field', async (_case, links, at) => {
    const item = { ...unreleasedSearchItemFactory.build(), audio_links: links };
    const { search } = httpSearchPorts([
      jsonReply(STATUS_OK, { ...unreleasedSearchResponseFactory.build(), items: [item] }),
    ]);

    const failure = await search.searchUnreleased('night').catch((error: unknown) => error);

    expect(failure).toBeInstanceOf(ContractError);
    expect(failure).toMatchObject({ at: `unreleased.items[0].${at}` });
  });

  it.each([
    ['no list', undefined],
    ['a list that is not a list', 'night'],
  ])('refuses a search reply with %s of items, naming the field', async (_case, items) => {
    const { search } = httpSearchPorts([
      jsonReply(STATUS_OK, { ...unreleasedSearchResponseFactory.build(), items }),
    ]);

    const failure = await search.searchUnreleased('night').catch((error: unknown) => error);

    expect(failure).toBeInstanceOf(ContractError);
    expect(failure).toMatchObject({ at: 'unreleased.items' });
  });

  it.each([
    ['no list', undefined],
    ['a list that is not a list', 'night'],
  ])('refuses an artist reply with %s of items, naming the field', async (_case, items) => {
    const { detail } = httpSearchPorts([
      jsonReply(STATUS_OK, { ...unreleasedResponseFactory.build(), items }),
    ]);

    const failure = await detail
      .artistUnreleased(SOURCE, 'Ada', '')
      .catch((error: unknown) => error);

    expect(failure).toBeInstanceOf(ContractError);
    expect(failure).toMatchObject({ at: 'unreleased.items' });
  });

  it('has no artist name when the server sent a null artist', async () => {
    const { search } = httpSearchPorts([
      jsonReply(STATUS_OK, {
        ...unreleasedSearchResponseFactory.build(),
        items: [{ ...unreleasedSearchItemFactory.build(), artist: null }],
      }),
    ]);

    const [found] = await search.searchUnreleased('night');

    expect(found?.artistName).toBeNull();
  });

  it('has no artist name or owned copy when the server sent none', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        unreleasedResponseFactory.build({ items: [unreleasedItemFactory.build()] }),
      ),
    ]);

    const list = await detail.artistUnreleased(SOURCE, 'Ada', '');

    expect(list.items[0]).toMatchObject({
      artistName: null,
      ownedTrackId: null,
      ownedStatus: null,
    });
  });
});

describe('what the unreleased calls ask the server', () => {
  it('searches the unreleased tracks of every artist by the query', async () => {
    const { script, search } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        unreleasedSearchResponseFactory.build({
          items: [unreleasedSearchItemFactory.build({ title: 'Lost Demo' })],
        }),
      ),
    ]);

    const found = await search.searchUnreleased('lost demo');

    expect(script.requests[0]?.url).toBe(`${API_BASE}/v1/discovery/unreleased/search?q=lost+demo`);
    expect(found.map((track) => [track.title, track.artistName])).toEqual([
      ['Lost Demo', 'Ada Artist'],
    ]);
  });

  it('reads an empty unreleased search as no tracks', async () => {
    const { search } = httpSearchPorts([
      jsonReply(STATUS_OK, unreleasedSearchResponseFactory.build()),
    ]);

    expect(await search.searchUnreleased('x')).toEqual([]);
  });

  it('asks the artist unreleased list for a filter only when there is one, and reads versions', async () => {
    const item = unreleasedItemFactory.build({
      quality: 'high',
      versions: [
        unreleasedVersionFactory.build({ title: 'Demo', label: 'Early demo', quality: 'low' }),
        unreleasedVersionFactory.build({ title: 'Final' }),
      ],
    });
    const { script, detail } = httpSearchPorts([
      jsonReply(STATUS_OK, unreleasedResponseFactory.build({ items: [item] })),
      jsonReply(STATUS_OK, unreleasedResponseFactory.build({ pending: true })),
    ]);

    const filtered = await detail.artistUnreleased(SLASHED_SOURCE, 'Ada', 'lost');
    await detail.artistUnreleased(SLASHED_SOURCE, 'Ada', '');

    expect(script.requests[0]?.url).toBe(
      `${API_BASE}/v1/discovery/artists/deezer/a%2F1/unreleased?name=Ada&q=lost`,
    );
    expect(script.requests[1]?.url).toBe(
      `${API_BASE}/v1/discovery/artists/deezer/a%2F1/unreleased?name=Ada`,
    );
    expect(filtered.items[0]).toMatchObject({
      quality: 'high',
      versions: [
        { title: 'Demo', label: 'Early demo', quality: 'low' },
        { title: 'Final', label: null, quality: null },
      ],
    });
  });
});
