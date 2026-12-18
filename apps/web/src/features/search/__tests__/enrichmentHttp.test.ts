import { deezerEnrichmentFactory, enrichmentFactory } from '@testing/factories';
import { jsonReply } from '@testing/scriptedFetch';
import { API_BASE, httpSearchPorts } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const STATUS_OK = 200;
const LOOKUP = { kind: 'album', title: 'Dawn', subtitle: 'Ada', mbid: null } as const;
const VOTES = 120;
const RATING = 4.25;
const MB_YEAR = 2019;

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

    expect(await detail.releaseFacts(LOOKUP)).toMatchObject({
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

    expect(await detail.releaseFacts(LOOKUP)).toMatchObject({ rating: null, artworkUrl: null });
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

    expect(await detail.releaseFacts(LOOKUP)).toEqual({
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

    expect((await detail.releaseFacts(LOOKUP)).degraded).toBe(false);
    expect(await detail.credits(LOOKUP)).toMatchObject({ degraded: false, explicit: false });
  });

  it('reads no year when the server sent zero', async () => {
    const { detail } = httpSearchPorts([jsonReply(STATUS_OK, enrichmentFactory.build())]);

    expect((await detail.releaseFacts(LOOKUP)).year).toBeNull();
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

    expect(await detail.credits(LOOKUP)).toMatchObject({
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

    expect(await detail.credits(LOOKUP)).toEqual({
      featuredArtists: [],
      explicit: false,
      genres: [],
      label: null,
      degraded: true,
    });
  });
});

describe('what the enrichment calls ask the server', () => {
  it('reads the year and the featured artists only when the enrichment has content', async () => {
    const { script, detail } = httpSearchPorts([
      jsonReply(STATUS_OK, enrichmentFactory.build({ year: MB_YEAR })),
      jsonReply(STATUS_OK, enrichmentFactory.build({ has_content: false, year: MB_YEAR })),
      jsonReply(
        STATUS_OK,
        deezerEnrichmentFactory.build({ featured_artists: [{ name: 'Bo', role: 'featured' }] }),
      ),
    ]);
    const lookup = { kind: 'track', title: 'Dawn', subtitle: 'Ada', mbid: 'mb-1' } as const;

    expect((await detail.releaseFacts(lookup)).year).toBe(MB_YEAR);
    expect((await detail.releaseFacts(lookup)).year).toBeNull();
    expect((await detail.credits(lookup)).featuredArtists).toEqual([
      { name: 'Bo', role: 'featured' },
    ]);
    expect(script.requests[0]?.url).toBe(
      `${API_BASE}/v1/discovery/enrichment?kind=track&title=Dawn&subtitle=Ada&mbid=mb-1`,
    );
    expect(script.requests[2]?.url).toBe(
      `${API_BASE}/v1/discovery/enrichment/deezer?kind=track&title=Dawn&subtitle=Ada`,
    );
  });
});
