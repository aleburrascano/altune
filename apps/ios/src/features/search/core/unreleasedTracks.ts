import type { DiscoverySource, UnreleasedTrack } from '@shared/catalog';

export interface UnreleasedTracksResponse {
  items: readonly UnreleasedTrack[];
  pending: boolean;
}

export interface UnreleasedTracksRequest {
  name: string;
  knownIds?: readonly DiscoverySource[];
  query?: string;
}
