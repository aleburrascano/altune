import {
  createHttpDetailPort,
  createHttpSearchPort,
} from '@features/search/adapters/http/searchHttp';
import { createApiClient } from '@shared/apiClient';
import {
  contentFetchFactory,
  deezerEnrichmentFactory,
  discoverySearchResponseFactory,
  enrichmentFactory,
  relatedGroupFactory,
  searchResultFactory,
  unreleasedVersionFactory,
} from '@testing/factories';
import type { ScriptedReply } from '@testing/scriptedFetch';
import { jsonReply, scriptedFetch } from '@testing/scriptedFetch';
import { describe, expect, it } from 'vitest';

const STATUS_OK = 200;
const BASE = 'https://api.example.com';
const SOURCE = { provider: 'deezer', externalId: '1' };
const HINT = { title: 'Dawn', artist: 'Ada' };
const LOOKUP = { kind: 'album', title: 'Dawn', subtitle: 'Ada', mbid: null } as const;
const VOTES = 120;
const RATING = 4.25;
const FANS = 5300;
const TOTAL = 57;
const GROUPS = 2;
const DISC = 2;
const DURATION_S = 215;
const REQUEST = { q: 'dawn', offset: 0, limit: 20, searchId: null, kinds: [] } as const;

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
    search: createHttpSearchPort(client),
    detail: createHttpDetailPort(client, { now: () => 0 }),
  };
}

describe('a list the server fetched from one source', () => {
  it('keeps why it served nothing, that it is incomplete and which source answered', async () => {
    const { detail } = wired([
      jsonReply(
        STATUS_OK,
        contentFetchFactory.build({
          status: 'timeout',
          code: 'discovery.provider_timeout',
          partial: true,
          provider_name: 'deezer',
        }),
      ),
      jsonReply(
        STATUS_OK,
        contentFetchFactory.build({ status: 'error', code: 'search.provider_rate_limited' }),
      ),
      jsonReply(STATUS_OK, contentFetchFactory.build({ code: 'search.content_unserved' })),
      jsonReply(STATUS_OK, { ...contentFetchFactory.build(), code: 'discovery.something_new' }),
    ]);

    expect(await detail.albumTracks(SOURCE, HINT)).toMatchObject({
      failure: 'timeout',
      partial: true,
      provider: 'deezer',
    });
    expect((await detail.albumTracks(SOURCE, HINT)).failure).toBe('rate_limited');
    expect((await detail.albumTracks(SOURCE, HINT)).failure).toBe('unserved');
    expect((await detail.albumTracks(SOURCE, HINT)).failure).toBe('unknown');
  });

  it('names no source when the server could not tell which one answered', async () => {
    const { detail } = wired([
      jsonReply(STATUS_OK, contentFetchFactory.build({ provider_name: 'unknown' })),
    ]);

    expect((await detail.albumTracks(SOURCE, HINT)).provider).toBeNull();
  });

  it('has no failure when the server sent no code', async () => {
    const { detail } = wired([jsonReply(STATUS_OK, contentFetchFactory.build())]);

    expect(await detail.relatedTracks(SOURCE)).toMatchObject({
      failure: null,
      partial: false,
    });
  });
});

describe('a search page with the details the server sends', () => {
  it('reads the total, each source status and the related groups with their heading fields', async () => {
    const owned = searchResultFactory.build({ title: 'Dawn Song' });
    const page = discoverySearchResponseFactory.build({
      total: TOTAL,
      providers: [
        { provider: 'deezer', status: 'ok', latency_ms: 5, result_count: 3 },
        { provider: 'itunes', status: 'circuit_open', latency_ms: 0, result_count: 0 },
      ],
      related: [
        relatedGroupFactory.build({
          relationship: 'library_matches',
          related_to: 'dawn',
          items: [owned],
        }),
        relatedGroupFactory.build({ relationship: 'artist_albums', related_to: 'Ada' }),
      ],
    });
    const newer = {
      ...page,
      providers: [
        ...page.providers,
        { provider: 'spotify', status: 'brand_new', latency_ms: 0, result_count: 0 },
      ],
    };
    const { search } = wired([jsonReply(STATUS_OK, newer)]);

    const read = await search.search(REQUEST);

    expect(read.total).toBe(TOTAL);
    expect(read.providers.map((outcome) => outcome.status)).toEqual([
      'ok',
      'circuit_open',
      'unknown',
    ]);
    expect(read.related).toHaveLength(GROUPS);
    expect(read.related[0]).toMatchObject({ relationship: 'library_matches', relatedTo: 'dawn' });
    expect(read.related[0]?.items[0]?.title).toBe('Dawn Song');
    expect(read.related[1]?.relationship).toBe('artist_albums');
  });

  it('reads the marks, the details, the sources links and the featured roles of a result', async () => {
    const result = searchResultFactory.build({
      kind: 'album',
      sources: [
        { provider: 'deezer', external_id: '100', url: 'https://deezer.example/100' },
        { provider: 'itunes', external_id: '9', url: 'javascript:alert(1)' },
      ],
      extras: {
        has_lyrics: true,
        source: 'library',
        disambiguation: 'the other one',
        collapsed_artists: [
          { title: 'Ada', subtitle: '', sources: [], extras: {} },
          { title: 'Ada B', subtitle: '', sources: [], extras: {} },
        ],
        composer: 'Cy Composer',
        copyright: '(c) Example',
        disc_number: DISC,
        record_label: 'Example Records',
        release_date: '2019-05-03',
        secondary_types: 'live, remix',
        mb_tags: 'rock, indie',
        area: 'Liverpool',
        artist_type: 'Group',
        bio: 'A band.',
        nb_fan: FANS,
        featured_artists: [{ name: 'Bo', role: 'featured' }],
      },
    });
    const withNewRole = {
      ...result,
      extras: {
        ...result.extras,
        featured_artists: [
          { name: 'Bo', role: 'featured' },
          { name: 'Cy', role: 'remixer' },
        ],
      },
    };
    const { search } = wired([
      jsonReply(STATUS_OK, {
        ...discoverySearchResponseFactory.build(),
        results: [withNewRole],
      }),
    ]);

    const hit = (await search.search(REQUEST)).results[0];

    expect(hit).toMatchObject({
      hasLyrics: true,
      inLibrary: true,
      collapsedArtists: 2,
      links: [{ provider: 'deezer', url: 'https://deezer.example/100' }],
      featuredArtists: [
        { name: 'Bo', role: 'featured' },
        { name: 'Cy', role: 'unknown' },
      ],
      details: {
        disambiguation: 'the other one',
        composer: 'Cy Composer',
        copyright: '(c) Example',
        discNumber: DISC,
        recordLabel: 'Example Records',
        releaseDate: '2019-05-03',
        secondaryTypes: 'live, remix',
        tags: 'rock, indie',
        area: 'Liverpool',
        artistType: 'Group',
        bio: 'A band.',
        fanCount: FANS,
      },
    });
  });

  it('marks nothing on a result that carries none of it', async () => {
    const { search } = wired([
      jsonReply(
        STATUS_OK,
        discoverySearchResponseFactory.build({ results: [searchResultFactory.build()] }),
      ),
    ]);

    const hit = (await search.search(REQUEST)).results[0];

    expect(hit).toMatchObject({ hasLyrics: false, inLibrary: false, collapsedArtists: 0 });
    expect(hit?.details.disambiguation).toBeNull();
  });
});

describe('the enrichment of an album or song', () => {
  it('reads the MusicBrainz genres, rating, kinds, artwork and degraded mark', async () => {
    const { detail } = wired([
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
    const { detail } = wired([
      jsonReply(STATUS_OK, enrichmentFactory.build({ artwork_url: 'javascript:alert(1)' })),
    ]);

    expect(await detail.musicBrainz(LOOKUP)).toMatchObject({ rating: null, artworkUrl: null });
  });

  it('reads the Deezer explicit mark, genres, label and degraded mark', async () => {
    const { detail } = wired([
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
    const { detail } = wired([
      jsonReply(STATUS_OK, deezerEnrichmentFactory.build({ has_content: false, degraded: true })),
    ]);

    expect(await detail.deezer(LOOKUP)).toMatchObject({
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
    const { detail } = wired([
      jsonReply(STATUS_OK, {
        items: [
          { identity_key: 'u-1', title: 'Lost Demo', off_streaming: false, versions: [version] },
        ],
        pending: false,
      }),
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
    const { detail } = wired([
      jsonReply(STATUS_OK, {
        items: [
          { identity_key: 'u-1', title: 'Lost Demo', off_streaming: false, versions: [version] },
        ],
        pending: false,
      }),
    ]);

    const list = await detail.artistUnreleased(SOURCE, 'Ada', '');

    expect(list.items[0]?.versions[0]).toMatchObject({ openUrl: null, audioLinks: [] });
  });
});
