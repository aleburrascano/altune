import type { Hit, HitKind, SuggestionKind } from '@features/search/core/hit';

const SECONDS_PER_MINUTE = 60;
const SECOND_DIGITS = 2;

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

export function formatDuration(totalSeconds: number): string {
  const whole = Math.max(0, Math.floor(totalSeconds));
  const minutes = Math.floor(whole / SECONDS_PER_MINUTE);
  const seconds = String(whole % SECONDS_PER_MINUTE).padStart(SECOND_DIGITS, '0');
  return `${String(minutes)}:${seconds}`;
}

export function withFeaturing(artist: string, guests: readonly string[]): string {
  return guests.length === 0 ? artist : `${artist} feat. ${guests.join(', ')}`;
}

export function hitLine(hit: Hit): string {
  const parts: string[] = [kindLabel(hit.kind)];
  if (hit.kind === 'artist') return parts.join(' · ');
  if (hit.subtitle !== null && hit.subtitle !== '') {
    parts.push(
      hit.kind === 'track' ? withFeaturing(hit.subtitle, hit.featuredArtists) : hit.subtitle,
    );
  }
  if (hit.kind === 'album' && hit.year !== null) parts.push(String(hit.year));
  return parts.join(' · ');
}

export function hitKey(hit: Hit, index: number): string {
  const source = hit.sources[0];
  const identity = source === undefined ? `${hit.title}-${String(index)}` : source.externalId;
  return `${hit.kind}-${source?.provider ?? 'none'}-${identity}`;
}

export function countLabel(count: number, noun: string): string {
  return count === 1 ? `${String(count)} ${noun}` : `${String(count)} ${noun}s`;
}
