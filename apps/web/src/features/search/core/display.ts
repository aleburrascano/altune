import { strings } from '@generated/strings';
import type { Hit, HitKind, SuggestionKind } from '@features/search/core/hit';

function kindLabel(kind: HitKind): string {
  switch (kind) {
    case 'track':
      return strings.search.kind.track.title;
    case 'album':
      return strings.search.kind.album.title;
    case 'artist':
      return strings.search.kind.artist.title;
    case 'other':
      return strings.search.kind.other.title;
  }
}

export function kindPlural(kind: HitKind): string {
  switch (kind) {
    case 'track':
      return strings.library.chip.tracks.title;
    case 'album':
      return strings.library.chip.albums.title;
    case 'artist':
      return strings.library.chip.artists.title;
    case 'other':
      return strings.search.results.more.title;
  }
}

export function seeAllLabel(kind: HitKind): string | null {
  switch (kind) {
    case 'track':
      return strings.search.results.tracks.seeAll.label;
    case 'album':
      return strings.search.results.albums.seeAll.label;
    case 'artist':
      return strings.search.results.artists.seeAll.label;
    case 'other':
      return null;
  }
}

export function noneFoundText(kind: Exclude<HitKind, 'other'>): string {
  switch (kind) {
    case 'track':
      return strings.search.results.tracks.empty;
    case 'album':
      return strings.search.results.albums.empty;
    case 'artist':
      return strings.search.results.artists.empty;
  }
}

export function suggestionLabel(kind: SuggestionKind): string {
  switch (kind) {
    case 'artist':
      return strings.search.kind.artist.title;
    case 'track':
      return strings.search.kind.track.title;
    case 'album':
      return strings.search.kind.album.title;
    case 'query':
    case 'other':
      return strings.search.suggestion.query.title;
  }
}

function withFeaturing(artist: string, guests: readonly string[]): string {
  return guests.length === 0 ? artist : `${artist} feat. ${guests.join(', ')}`;
}

const NO_GUESTS: readonly string[] = [];

export function hitLine(
  hit: Hit,
  guests: readonly string[] = hit.kind === 'track' ? hit.featuredArtists : NO_GUESTS,
): string {
  const parts: string[] = [kindLabel(hit.kind)];
  if (hit.kind === 'artist') return parts.join(' · ');
  if (hit.subtitle !== null && hit.subtitle !== '') {
    parts.push(withFeaturing(hit.subtitle, guests));
  }
  if (hit.kind === 'album' && hit.year !== null) parts.push(String(hit.year));
  return parts.join(' · ');
}

export function hitKey(hit: Hit, index: number): string {
  const source = hit.sources[0];
  const identity = source === undefined ? `${hit.title}-${String(index)}` : source.externalId;
  return `${hit.kind}-${source?.provider ?? 'none'}-${identity}`;
}
