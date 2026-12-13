import type {
  DeezerEnrichment,
  FeaturedArtist,
  Hit,
  MusicBrainzEnrichment,
} from '@features/search/core/hit';

export interface Enrichment {
  readonly musicBrainz: MusicBrainzEnrichment | undefined;
  readonly deezer: DeezerEnrichment | undefined;
}

export function releasedYear(hit: Hit, enrichment: Enrichment): number | null {
  return enrichment.musicBrainz?.year ?? hit.year;
}

export function guestsOf(hit: Hit, enrichment: Enrichment): readonly FeaturedArtist[] {
  if (hit.featuredArtists.length > 0) return hit.featuredArtists;
  return enrichment.deezer?.featuredArtists ?? hit.featuredArtists;
}
