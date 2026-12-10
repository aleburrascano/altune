import type { Hit, HitKind, SuggestionKind } from '@features/search/core/hit';

function kindLabel(kind: HitKind): string {
  switch (kind) {
    case 'track':
      return 'Track';
    case 'album':
      return 'Album';
    case 'artist':
      return 'Artist';
    case 'other':
      return 'Result';
  }
}

export function kindPlural(kind: HitKind): string {
  switch (kind) {
    case 'track':
      return 'Tracks';
    case 'album':
      return 'Albums';
    case 'artist':
      return 'Artists';
    case 'other':
      return 'More results';
  }
}

export function suggestionLabel(kind: SuggestionKind): string {
  switch (kind) {
    case 'artist':
      return 'Artist';
    case 'track':
      return 'Track';
    case 'album':
      return 'Album';
    case 'query':
    case 'other':
      return 'Search';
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
