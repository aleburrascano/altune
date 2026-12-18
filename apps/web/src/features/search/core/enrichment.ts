import type { FeaturedArtist, Hit } from '@features/search/core/hit';

export interface ReleaseFacts {
  readonly year: number | null;
  readonly genres: readonly string[];
  readonly rating: number | null;
  readonly ratingVotes: number;
  readonly primaryType: string | null;
  readonly secondaryTypes: readonly string[];
  readonly artworkUrl: string | null;
  readonly degraded: boolean;
}

export interface Credits {
  readonly featuredArtists: readonly FeaturedArtist[];
  readonly genres: readonly string[];
  readonly label: string | null;
  readonly explicit: boolean;
  readonly degraded: boolean;
}

export interface Enrichment {
  readonly releaseFacts: ReleaseFacts | undefined;
  readonly credits: Credits | undefined;
}

export function releasedYear(hit: Hit, enrichment: Enrichment): number | null {
  return enrichment.releaseFacts?.year ?? hit.year;
}

export function guestsOf(hit: Hit, enrichment: Enrichment): readonly FeaturedArtist[] {
  if (hit.featuredArtists.length > 0) return hit.featuredArtists;
  return enrichment.credits?.featuredArtists ?? hit.featuredArtists;
}
