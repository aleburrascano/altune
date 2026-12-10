import type { DiscoverySource } from '@shared/catalog';

export type { UnreleasedTracksResponse } from '@shared/apiClient';

export interface UnreleasedTracksRequest {
  name: string;
  knownIds?: readonly DiscoverySource[];
  query?: string;
}
