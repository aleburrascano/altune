import type { Hit, HitSource, SourceLink } from '@features/search/core/hit';

export type AlbumReleaseType = 'album' | 'ep' | 'single' | 'live' | 'compilation';

export interface AlbumRating {
  readonly value: number;
  readonly votes: number;
}

export interface AlbumAbout {
  readonly title: string;
  readonly artists: readonly string[];
  readonly year: number | null;
  readonly releaseType: AlbumReleaseType | null;
  readonly explicit: boolean;
  readonly imageUrl: string | null;
  readonly label: string | null;
  readonly genres: readonly string[];
  readonly rating: AlbumRating | null;
  readonly copyright: string | null;
  readonly sources: readonly HitSource[];
  readonly links: readonly SourceLink[];
  readonly identityKey: string;
}

export interface AlbumPage {
  readonly about: AlbumAbout;
  readonly tracks: readonly Hit[];
}
