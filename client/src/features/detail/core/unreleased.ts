import type { DiscoverySource, UnreleasedTrack } from '@shared/catalog';

export type UnreleasedTracksResponse = { items: UnreleasedTrack[]; pending: boolean };

export type UnreleasedTracksRequest = {
  name: string;
  knownIds?: readonly DiscoverySource[];
};
