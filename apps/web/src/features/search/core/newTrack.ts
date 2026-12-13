import type { Hit, HitSource } from '@features/search/core/hit';

const MAX_CATALOG_SOURCES = 16;

export interface NewTrack {
  readonly title: string;
  readonly artist: string;
  readonly album: string | null;
  readonly artworkUrl: string | null;
  readonly durationSeconds: number | null;
  readonly isrc: string | null;
  readonly genre: string | null;
  readonly year: number | null;
  readonly trackNumber: number | null;
  readonly mbid: string | null;
  readonly explicit: boolean | null;
  readonly featuredArtists: readonly string[];
  readonly sources: readonly HitSource[];
}

export function toNewTrack(hit: Hit): NewTrack {
  return {
    title: hit.title,
    artist: hit.subtitle ?? '',
    album: hit.album,
    artworkUrl: hit.imageUrl,
    durationSeconds: hit.durationSeconds === null ? null : Math.floor(hit.durationSeconds),
    isrc: hit.isrc,
    genre: hit.genre,
    year: hit.year,
    trackNumber: hit.trackNumber,
    mbid: hit.mbid,
    explicit: hit.explicit,
    featuredArtists: hit.featuredArtists.map((artist) => artist.name),
    sources: hit.sources.filter((source) => source.externalId !== '').slice(0, MAX_CATALOG_SOURCES),
  };
}
