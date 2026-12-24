import type { Enrichment } from '@features/search/core/enrichment';
import { releasedYear } from '@features/search/core/enrichment';
import type { AlbumAbout } from '@features/search/core/albumPage';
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

function firstList(...lists: readonly (readonly string[] | undefined)[]): string | null {
  const found = lists.find((list) => list !== undefined && list.length > 0);
  return found === undefined ? null : found.join(', ');
}

function genresOf(hit: Hit, enrichment: Enrichment): string | null {
  return firstList(enrichment.releaseFacts?.genres, enrichment.credits?.genres) ?? hit.details.tags;
}

export function artworkOf(hit: Hit, enrichment: Enrichment): string | null {
  return hit.imageUrl ?? enrichment.releaseFacts?.artworkUrl ?? null;
}

export function isExplicit(hit: Hit, enrichment: Enrichment): boolean {
  return hit.explicit ?? enrichment.credits?.explicit ?? false;
}

export function detailsDegraded(enrichment: Enrichment): boolean {
  return enrichment.releaseFacts?.degraded === true || enrichment.credits?.degraded === true;
}

function kindOf(hit: Hit, enrichment: Enrichment): string | null {
  const secondary =
    firstList(enrichment.releaseFacts?.secondaryTypes) ?? hit.details.secondaryTypes;
  const parts = [enrichment.releaseFacts?.primaryType ?? null, secondary].filter(present);
  return parts.length === 0 ? null : parts.join(' · ');
}

export function originalYearNote(hit: Hit, enrichment: Enrichment): string | null {
  const year = releasedYear(hit, enrichment);
  if (year === null || year === hit.year) return null;
  if (hit.details.releaseDate?.startsWith(String(year)) === true) return null;
  return strings.search.album.released.body({ year: String(year) });
}

function ratingOf(enrichment: Enrichment): string | null {
  const rating = enrichment.releaseFacts?.rating ?? null;
  if (rating === null) return null;
  return ratingText(rating, enrichment.releaseFacts?.ratingVotes ?? 0);
}

function ratingText(rating: number, votes: number): string {
  const score = rating.toFixed(1);
  return votes > 0
    ? strings.search.rating.value.body({ rating: score, count: votes })
    : strings.search.rating.unvoted.body({ rating: score });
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

export function albumFacts(hit: Hit, enrichment: Enrichment): readonly Fact[] {
  return compact([
    [strings.search.fact.releaseDate.title, hit.details.releaseDate],
    [strings.search.fact.label.title, hit.details.recordLabel ?? enrichment.credits?.label ?? null],
    [strings.search.fact.genres.title, genresOf(hit, enrichment)],
    [strings.search.fact.kind.title, kindOf(hit, enrichment)],
    [strings.search.fact.rating.title, ratingOf(enrichment)],
    [strings.search.fact.copyright.title, hit.details.copyright],
  ]);
}

export function albumPageFacts(_about: AlbumAbout): readonly Fact[] {
  return [];
}

export function artistPageFacts(about: ArtistAbout): readonly Fact[] {
  return compact([
    [strings.search.fact.area.title, about.area],
    [strings.search.fact.genres.title, firstList(about.genres)],
    [
      strings.search.fact.rating.title,
      about.rating === null ? null : ratingText(about.rating.value, about.rating.votes),
    ],
    [strings.search.fact.views.title, about.views === null ? null : COUNT.format(about.views)],
  ]);
}
