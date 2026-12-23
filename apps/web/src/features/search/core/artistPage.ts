import type { Hit } from '@features/search/core/hit';

export type ArtistSectionKind =
  | 'top_songs'
  | 'albums'
  | 'eps'
  | 'singles'
  | 'live'
  | 'compilations'
  | 'fans_also_like';

export const ARTIST_SECTION_KINDS: readonly ArtistSectionKind[] = [
  'top_songs',
  'albums',
  'eps',
  'singles',
  'live',
  'compilations',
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
  readonly name: string;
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
