import type { Enrichment } from '@features/search/core/enrichment';
import { releasedYear } from '@features/search/core/enrichment';
import type { AlbumAbout } from '@features/search/core/albumPage';
import { releaseTypeText } from '@features/search/core/albumPage';
import type { ArtistAbout } from '@features/search/core/artistPage';
import type { Hit } from '@features/search/core/hit';
import { strings } from '@generated/strings';
import { formatDuration } from '@shared/ui';

const COUNT = new Intl.NumberFormat();

export interface Fact {
  readonly label: string;
  readonly value: string;
}

function present(text: string | null): text is string {
  return text !== null && text.trim() !== '';
}

type Entry = readonly [label: string, value: string | null];

function compact(entries: readonly Entry[]): readonly Fact[] {
  return entries
    .map(([label, value]) => (present(value) ? { label, value } : null))
    .filter((fact) => fact !== null);
}

function listText(list: readonly string[]): string | null {
  return list.length === 0 ? null : list.join(', ');
}

export function detailsDegraded(enrichment: Enrichment): boolean {
  return enrichment.releaseFacts?.degraded === true || enrichment.credits?.degraded === true;
}

function ratingText(rating: number, votes: number): string {
  const score = rating.toFixed(1);
  return votes > 0
    ? strings.search.rating.value.body({ rating: score, count: votes })
    : strings.search.rating.unvoted.body({ rating: score });
}

interface Scored {
  readonly value: number;
  readonly votes: number;
}

function ratingOf(rating: Scored | null): string | null {
  return rating === null ? null : ratingText(rating.value, rating.votes);
}

export function trackFacts(hit: Hit, enrichment: Enrichment): readonly Fact[] {
  const year = releasedYear(hit, enrichment);
  return compact([
    [strings.search.fact.album.title, hit.album],
    [strings.search.fact.year.title, year === null ? null : String(year)],
    [
      strings.search.fact.length.title,
      hit.durationSeconds === null ? null : formatDuration(hit.durationSeconds),
    ],
    [strings.search.fact.genre.title, hit.genre],
    [strings.search.fact.composer.title, hit.details.composer],
  ]);
}

export function albumPageFacts(about: AlbumAbout): readonly Fact[] {
  return compact([
    [
      strings.search.fact.kind.title,
      about.releaseType === null ? null : releaseTypeText(about.releaseType),
    ],
    [strings.search.fact.label.title, about.label],
    [strings.search.fact.genres.title, listText(about.genres)],
    [strings.search.fact.rating.title, ratingOf(about.rating)],
    [strings.search.fact.copyright.title, about.copyright],
  ]);
}

export function artistPageFacts(about: ArtistAbout): readonly Fact[] {
  return compact([
    [strings.search.fact.area.title, about.area],
    [strings.search.fact.genres.title, listText(about.genres)],
    [strings.search.fact.rating.title, ratingOf(about.rating)],
    [strings.search.fact.views.title, about.views === null ? null : COUNT.format(about.views)],
  ]);
}
