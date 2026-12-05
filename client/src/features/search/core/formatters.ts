import type { DiscoveryResult } from '@shared/catalog';
import {
  albumExtras,
  extractFeaturedFromText,
  trackExtras,
} from '@features/search/core/trackExtras';

const YEAR_DIGITS = 4;
const SECONDS_PER_MINUTE = 60;
const MINUTES_PER_HOUR = 60;

export function trackSubtitleWithFeaturing(track: DiscoveryResult): string {
  const base = track.subtitle ?? '';
  const names = trackExtras(track.extras).featuredArtists.map((f) => f.name);
  if (names.length > 0) return `${base}, ${names.join(', ')}`;
  const parsed = extractFeaturedFromText(track.title, track.subtitle);
  if (parsed !== null && parsed !== '') return `${base}, ${parsed}`;
  return base;
}

export function albumYear(album: DiscoveryResult): string | null {
  const ae = albumExtras(album.extras);
  if (ae.releaseDate != null) return ae.releaseDate.slice(0, YEAR_DIGITS);
  return ae.year;
}

export function formatRuntime(totalSeconds: number): string | null {
  if (totalSeconds <= 0) return null;
  const totalMinutes = Math.floor(totalSeconds / SECONDS_PER_MINUTE);
  if (totalMinutes === 0) return '< 1 min';
  const hours = Math.floor(totalMinutes / MINUTES_PER_HOUR);
  const minutes = totalMinutes % MINUTES_PER_HOUR;
  return hours > 0 ? `${hours} hr ${minutes} min` : `${minutes} min`;
}
