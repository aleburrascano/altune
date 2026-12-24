import type { Enrichment } from '@features/search/core/enrichment';
import {
  albumPageFacts,
  artistPageFacts,
  detailsDegraded,
  trackFacts,
} from '@features/search/core/facts';
import { NO_DETAILS } from '@features/search/core/hit';
import { strings } from '@generated/strings';
import { albumPageOf, artistPageOf, creditsOf, hitOf, releaseFactsOf } from '@testing/searchFakes';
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

describe('the facts of an album page', () => {
  it('lists the type, label, genres, rating and copyright the server sent, in that order', () => {
    const about = {
      ...albumPageOf().about,
      releaseType: 'ep',
      label: 'Harbour Records',
      genres: ['surf rock', 'dream pop'],
      rating: { value: RATING, votes: VOTES },
      copyright: '2019 Harbour Records',
    } as const;

    expect(albumPageFacts(about)).toEqual([
      { label: fact.kind.title, value: strings.search.release.extendedPlay.title },
      { label: fact.label.title, value: 'Harbour Records' },
      { label: fact.genres.title, value: 'surf rock, dream pop' },
      {
        label: fact.rating.title,
        value: strings.search.rating.value.body({ rating: '4.3', count: VOTES }),
      },
      { label: fact.copyright.title, value: '2019 Harbour Records' },
    ]);
  });

  it('words each release type', () => {
    function typeOf(releaseType: 'album' | 'single' | 'live' | 'compilation') {
      return albumPageFacts({ ...albumPageOf().about, releaseType });
    }

    expect(typeOf('album')).toEqual([
      { label: fact.kind.title, value: strings.search.release.album.title },
    ]);
    expect(typeOf('single')).toEqual([
      { label: fact.kind.title, value: strings.search.release.single.title },
    ]);
    expect(typeOf('live')).toEqual([
      { label: fact.kind.title, value: strings.search.release.live.title },
    ]);
    expect(typeOf('compilation')).toEqual([
      { label: fact.kind.title, value: strings.search.release.compilation.title },
    ]);
  });

  it('words a rating nobody voted on without a count', () => {
    const about = { ...albumPageOf().about, rating: { value: RATING, votes: 0 } };

    expect(albumPageFacts(about)).toEqual([
      { label: fact.rating.title, value: strings.search.rating.unvoted.body({ rating: '4.3' }) },
    ]);
  });

  it('lists nothing for an album the server knows no facts of', () => {
    expect(albumPageFacts(albumPageOf().about)).toEqual([]);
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

describe('the enrichment of a song page', () => {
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
