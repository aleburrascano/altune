import type { Hit } from '@features/search/core/hit';
import { strings } from '@generated/strings';

export type ArtistSectionKind =
  | 'top_songs'
  | 'albums'
  | 'eps'
  | 'singles'
  | 'live'
  | 'compilations'
  | 'appears_on'
  | 'fans_also_like';

export const ARTIST_SECTION_KINDS: readonly ArtistSectionKind[] = [
  'top_songs',
  'albums',
  'eps',
  'singles',
  'live',
  'compilations',
  'appears_on',
  'fans_also_like',
];

export interface ArtistSection {
  readonly kind: ArtistSectionKind;
  readonly items: readonly Hit[];
  readonly partial: boolean;
}

export interface ArtistRating {
  readonly value: number;
  readonly votes: number;
}

export interface ArtistAbout {
  readonly imageUrl: string | null;
  readonly description: string | null;
  readonly audience: string | null;
  readonly views: number | null;
  readonly area: string | null;
  readonly genres: readonly string[];
  readonly rating: ArtistRating | null;
}

export interface ArtistPage {
  readonly about: ArtistAbout;
  readonly sections: readonly ArtistSection[];
}

export function shownCount(page: ArtistPage): number {
  return page.sections.reduce((count, section) => count + section.items.length, 0);
}

export function sectionTitle(kind: ArtistSectionKind): string {
  switch (kind) {
    case 'top_songs':
      return strings.search.artist.topTracks.title;
    case 'albums':
      return strings.search.artist.releases.title;
    case 'eps':
      return strings.search.artist.eps.title;
    case 'singles':
      return strings.search.artist.singleReleases.title;
    case 'live':
      return strings.search.artist.live.title;
    case 'compilations':
      return strings.search.artist.compilations.title;
    case 'appears_on':
      return strings.search.artist.appearsOn.title;
    case 'fans_also_like':
      return strings.search.artist.similar.title;
  }
}
