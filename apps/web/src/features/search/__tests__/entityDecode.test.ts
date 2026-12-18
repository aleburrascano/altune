import { ContractError } from '@shared/failure';
import {
  deezerEnrichmentFactory,
  enrichmentFactory,
  listTracksResponseFactory,
  trackDtoFactory,
  unreleasedItemFactory,
  unreleasedResponseFactory,
  unreleasedSearchItemFactory,
  unreleasedSearchResponseFactory,
  unreleasedVersionFactory,
} from '@testing/factories';
import { jsonReply } from '@testing/scriptedFetch';
import { httpSearchPorts } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const STATUS_OK = 200;
const SOURCE = { provider: 'deezer', externalId: '1' };
const LOOKUP = { kind: 'album', title: 'Dawn', subtitle: 'Ada', mbid: null } as const;
const VOTES = 120;
const RATING = 4.25;
const DURATION_S = 215;
const MB_YEAR = 2019;
const LIBRARY_TOTAL = 2;

describe('the enrichment of an album or song', () => {
  it('reads the MusicBrainz genres, rating, kinds, artwork and degraded mark', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        enrichmentFactory.build({
          genres: ['rock'],
          rating: RATING,
          rating_votes: VOTES,
          primary_type: 'Album',
          secondary_types: ['Live'],
          artwork_url: 'https://art.example/a.jpg',
          degraded: true,
        }),
      ),
    ]);

    expect(await detail.musicBrainz(LOOKUP)).toMatchObject({
      genres: ['rock'],
      rating: RATING,
      ratingVotes: VOTES,
      primaryType: 'Album',
      secondaryTypes: ['Live'],
      artworkUrl: 'https://art.example/a.jpg',
      degraded: true,
    });
  });

  it('reads no rating when the server sent zero, and drops an artwork address that is not http', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(STATUS_OK, enrichmentFactory.build({ artwork_url: 'javascript:alert(1)' })),
    ]);

    expect(await detail.musicBrainz(LOOKUP)).toMatchObject({ rating: null, artworkUrl: null });
  });

  it('reads nothing but the degraded mark from MusicBrainz when it has no content', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        enrichmentFactory.build({
          has_content: false,
          year: MB_YEAR,
          genres: ['rock'],
          rating: RATING,
          primary_type: 'Album',
          secondary_types: ['Live'],
          artwork_url: 'https://art.example/a.jpg',
          degraded: true,
        }),
      ),
    ]);

    expect(await detail.musicBrainz(LOOKUP)).toEqual({
      year: null,
      genres: [],
      rating: null,
      ratingVotes: 0,
      primaryType: null,
      secondaryTypes: [],
      artworkUrl: null,
      degraded: true,
    });
  });

  it('is not degraded and not explicit when the server left the marks out', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(STATUS_OK, { ...enrichmentFactory.build(), degraded: undefined }),
      jsonReply(STATUS_OK, {
        ...deezerEnrichmentFactory.build(),
        degraded: undefined,
        explicit: undefined,
      }),
    ]);

    expect((await detail.musicBrainz(LOOKUP)).degraded).toBe(false);
    expect(await detail.deezer(LOOKUP)).toMatchObject({ degraded: false, explicit: false });
  });

  it('reads no year when the server sent zero', async () => {
    const { detail } = httpSearchPorts([jsonReply(STATUS_OK, enrichmentFactory.build())]);

    expect((await detail.musicBrainz(LOOKUP)).year).toBeNull();
  });

  it('reads the Deezer explicit mark, genres, label and degraded mark', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        deezerEnrichmentFactory.build({
          explicit: true,
          genres: ['pop'],
          label: 'Example Records',
          degraded: true,
        }),
      ),
    ]);

    expect(await detail.deezer(LOOKUP)).toMatchObject({
      explicit: true,
      genres: ['pop'],
      label: 'Example Records',
      degraded: true,
    });
  });

  it('keeps the degraded mark even when the source had nothing', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(
        STATUS_OK,
        deezerEnrichmentFactory.build({
          has_content: false,
          explicit: true,
          genres: ['pop'],
          label: 'Example Records',
          degraded: true,
        }),
      ),
    ]);

    expect(await detail.deezer(LOOKUP)).toEqual({
      featuredArtists: [],
      explicit: false,
      genres: [],
      label: null,
      degraded: true,
    });
  });
});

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

describe('the library tracks of an album or artist', () => {
  it('reads each track, and reads a status it does not know as unknown', async () => {
    const { detail } = httpSearchPorts([
      jsonReply(STATUS_OK, {
        ...listTracksResponseFactory.build({ total: LIBRARY_TOTAL, has_more: true }),
        items: [
          trackDtoFactory.build({ id: 't-1', acquisition_status: 'ready' }),
          { ...trackDtoFactory.build({ id: 't-2' }), acquisition_status: 'paused' },
        ],
      }),
    ]);

    const page = await detail.libraryTracks({ by: 'album', identityKey: 'album-key' });

    expect(page.total).toBe(LIBRARY_TOTAL);
    expect(page.hasMore).toBe(true);
    expect(page.items.map((track) => [track.id, track.status])).toEqual([
      ['t-1', 'ready'],
      ['t-2', 'unknown'],
    ]);
  });
});
