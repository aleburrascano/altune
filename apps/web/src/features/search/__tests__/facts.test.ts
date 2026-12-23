import type { Enrichment } from '@features/search/core/enrichment';
import {
  albumFacts,
  artistPageFacts,
  artworkOf,
  detailsDegraded,
  isExplicit,
  originalYearNote,
  trackFacts,
} from '@features/search/core/facts';
import { NO_DETAILS } from '@features/search/core/hit';
import { strings } from '@generated/strings';
import { artistPageOf, creditsOf, hitOf, releaseFactsOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const fact = strings.search.fact;
const NONE: Enrichment = { releaseFacts: undefined, credits: undefined };
const HIT_YEAR = 2011;
const MB_YEAR = 1999;
const SECONDS = 215;
const RATING = 4.25;
const VOTES = 12;
const VIEWS = 205716768;
const ARTIST_VOTES = 3;
const COVER = 'https://img.example/cover.jpg';
const MB_ART = 'https://img.example/mb.jpg';

describe('the facts of a song', () => {
  it('lists the album, year, length, genre and composer in that order', () => {
    const hit = hitOf({
      album: 'Dawn',
      year: HIT_YEAR,
      durationSeconds: SECONDS,
      genre: 'Jazz',
      details: { ...NO_DETAILS, composer: 'Ada' },
    });

    expect(trackFacts(hit, NONE)).toEqual([
      { label: fact.album.title, value: 'Dawn' },
      { label: fact.year.title, value: String(HIT_YEAR) },
      { label: fact.length.title, value: '3:35' },
      { label: fact.genre.title, value: 'Jazz' },
      { label: fact.composer.title, value: 'Ada' },
    ]);
  });

  it('takes the year from MusicBrainz', () => {
    const facts = trackFacts(hitOf({ year: HIT_YEAR }), {
      releaseFacts: releaseFactsOf({ year: MB_YEAR }),
      credits: undefined,
    });

    expect(facts).toEqual([{ label: fact.year.title, value: String(MB_YEAR) }]);
  });

  it('leaves out a missing or blank fact', () => {
    expect(trackFacts(hitOf({ album: '  ', genre: null }), NONE)).toEqual([]);
  });
});

describe('the facts of an album', () => {
  it('lists the date, label, genres, type, rating and copyright in that order', () => {
    const hit = hitOf({
      kind: 'album',
      details: {
        ...NO_DETAILS,
        releaseDate: '2011-03-04',
        recordLabel: 'Blue',
        copyright: '(c) Blue',
      },
    });
    const enrichment: Enrichment = {
      releaseFacts: releaseFactsOf({
        genres: ['jazz', 'soul'],
        primaryType: 'Album',
        secondaryTypes: ['Live', 'Remix'],
        rating: RATING,
        ratingVotes: VOTES,
      }),
      credits: creditsOf({ label: 'Other', genres: ['pop'] }),
    };

    expect(albumFacts(hit, enrichment)).toEqual([
      { label: fact.releaseDate.title, value: '2011-03-04' },
      { label: fact.label.title, value: 'Blue' },
      { label: fact.genres.title, value: 'jazz, soul' },
      { label: fact.kind.title, value: 'Album · Live, Remix' },
      {
        label: fact.rating.title,
        value: strings.search.rating.value.body({ rating: '4.3', count: VOTES }),
      },
      { label: fact.copyright.title, value: '(c) Blue' },
    ]);
  });

  it('falls back to the Deezer label and genres, then the result tags', () => {
    const hit = hitOf({ kind: 'album', details: { ...NO_DETAILS, tags: 'rock' } });

    expect(
      albumFacts(hit, { releaseFacts: undefined, credits: creditsOf({ label: 'Dee' }) }),
    ).toEqual([
      { label: fact.label.title, value: 'Dee' },
      { label: fact.genres.title, value: 'rock' },
    ]);
    expect(
      albumFacts(hit, {
        releaseFacts: releaseFactsOf({ genres: [] }),
        credits: creditsOf({ genres: ['pop'] }),
      }),
    ).toContainEqual({ label: fact.genres.title, value: 'pop' });
  });

  it('takes the type from the result when MusicBrainz has none', () => {
    const hit = hitOf({ kind: 'album', details: { ...NO_DETAILS, secondaryTypes: 'Live' } });

    expect(albumFacts(hit, NONE)).toEqual([{ label: fact.kind.title, value: 'Live' }]);
    expect(
      albumFacts(hit, { releaseFacts: releaseFactsOf({ primaryType: 'EP' }), credits: undefined }),
    ).toEqual([{ label: fact.kind.title, value: 'EP · Live' }]);
  });

  it('words a rating nobody voted on without a count', () => {
    const facts = albumFacts(hitOf({ kind: 'album' }), {
      releaseFacts: releaseFactsOf({ rating: RATING, ratingVotes: 0 }),
      credits: undefined,
    });

    expect(facts).toEqual([
      { label: fact.rating.title, value: strings.search.rating.unvoted.body({ rating: '4.3' }) },
    ]);
  });

  it('lists nothing for an album with no facts', () => {
    expect(albumFacts(hitOf({ kind: 'album' }), NONE)).toEqual([]);
  });
});

describe('the facts of an artist page', () => {
  it('lists the area, genres, rating and views', () => {
    const about = {
      ...artistPageOf().about,
      area: 'Lagos',
      genres: ['afrobeats', 'highlife'],
      rating: { value: RATING, votes: ARTIST_VOTES },
      views: VIEWS,
    };

    expect(artistPageFacts(about)).toEqual([
      { label: fact.area.title, value: 'Lagos' },
      { label: fact.genres.title, value: 'afrobeats, highlife' },
      {
        label: fact.rating.title,
        value: strings.search.rating.value.body({ rating: '4.3', count: ARTIST_VOTES }),
      },
      { label: fact.views.title, value: new Intl.NumberFormat().format(VIEWS) },
    ]);
  });

  it('shows zero views, and leaves out what the page does not know', () => {
    expect(artistPageFacts({ ...artistPageOf().about, views: 0 })).toEqual([
      { label: fact.views.title, value: '0' },
    ]);
    expect(artistPageFacts(artistPageOf().about)).toEqual([]);
  });
});

describe('the marks of a detail page', () => {
  it('shows the result artwork, then the MusicBrainz one, then none', () => {
    const enrichment = { releaseFacts: releaseFactsOf({ artworkUrl: MB_ART }), credits: undefined };

    expect(artworkOf(hitOf({ imageUrl: COVER }), enrichment)).toBe(COVER);
    expect(artworkOf(hitOf(), enrichment)).toBe(MB_ART);
    expect(artworkOf(hitOf(), NONE)).toBeNull();
  });

  it('takes the explicit mark from the result, then Deezer, else not explicit', () => {
    const deezer = { releaseFacts: undefined, credits: creditsOf({ explicit: true }) };

    expect(isExplicit(hitOf({ explicit: false }), deezer)).toBe(false);
    expect(isExplicit(hitOf(), deezer)).toBe(true);
    expect(isExplicit(hitOf(), NONE)).toBe(false);
  });

  it('is degraded when either source says so', () => {
    expect(
      detailsDegraded({ releaseFacts: releaseFactsOf({ degraded: true }), credits: undefined }),
    ).toBe(true);
    expect(
      detailsDegraded({ releaseFacts: undefined, credits: creditsOf({ degraded: true }) }),
    ).toBe(true);
    expect(detailsDegraded({ releaseFacts: releaseFactsOf(), credits: creditsOf() })).toBe(false);
    expect(detailsDegraded(NONE)).toBe(false);
  });
});

describe('the original year note', () => {
  const mb = { releaseFacts: releaseFactsOf({ year: MB_YEAR }), credits: undefined };

  it('says the year MusicBrainz knows when the result has another', () => {
    expect(originalYearNote(hitOf({ year: HIT_YEAR }), mb)).toBe(
      strings.search.album.released.body({ year: String(MB_YEAR) }),
    );
  });

  it('says nothing when the years agree or no year is known', () => {
    expect(originalYearNote(hitOf({ year: MB_YEAR }), mb)).toBeNull();
    expect(originalYearNote(hitOf(), NONE)).toBeNull();
  });

  it('says nothing when the release date already shows that year', () => {
    const hit = hitOf({ year: HIT_YEAR, details: { ...NO_DETAILS, releaseDate: '1999-05-01' } });

    expect(originalYearNote(hit, mb)).toBeNull();
  });
});
