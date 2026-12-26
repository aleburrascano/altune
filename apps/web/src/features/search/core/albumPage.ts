import type { Hit, HitSource, SourceLink } from '@features/search/core/hit';
import { NO_DETAILS } from '@features/search/core/hit';
import { strings } from '@generated/strings';

export type AlbumReleaseType = 'album' | 'ep' | 'single' | 'live' | 'compilation';

export const ALBUM_RELEASE_TYPES: readonly AlbumReleaseType[] = [
  'album',
  'ep',
  'single',
  'live',
  'compilation',
];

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
  readonly favoriteKey: string;
}

export interface AlbumPage {
  readonly about: AlbumAbout;
  readonly tracks: readonly Hit[];
}

function ownedCountOf(tracks: readonly Hit[]): number {
  return tracks.filter((track) => track.ownedStatus !== null).length;
}

export function albumHitOf(page: AlbumPage): Hit {
  const { about, tracks } = page;
  return {
    kind: 'album',
    title: about.title,
    subtitle: about.artists.length === 0 ? null : about.artists.join(', '),
    imageUrl: about.imageUrl,
    identityKey: about.identityKey,
    favoriteKey: about.favoriteKey,
    sources: about.sources,
    year: about.year,
    durationSeconds: null,
    explicit: about.explicit,
    album: null,
    isrc: null,
    genre: null,
    mbid: null,
    trackNumber: null,
    previewUrl: null,
    featuredArtists: [],
    links: about.links,
    details: NO_DETAILS,
    hasLyrics: false,
    inLibrary: false,
    collapsedArtists: 0,
    trackCount: tracks.length,
    recordType: 'unknown',
    ownedTrackId: null,
    ownedStatus: null,
    ownedCount: ownedCountOf(tracks),
    resultSignature: null,
    confidence: null,
  };
}

export function releaseTypeText(type: AlbumReleaseType): string {
  switch (type) {
    case 'album':
      return strings.search.release.album.title;
    case 'ep':
      return strings.search.release.extendedPlay.title;
    case 'single':
      return strings.search.release.single.title;
    case 'live':
      return strings.search.release.live.title;
    case 'compilation':
      return strings.search.release.compilation.title;
  }
}
