import type { DiscoverySource } from '@shared/catalog';

export type UnreleasedAudioLink = { provider: string; external_id: string; url: string };

interface UnreleasedPlayable {
  quality: string | null;
  audio_links: UnreleasedAudioLink[];
  open_url: string | null;
  open_host: string | null;
  extras: Record<string, unknown>;
}

export interface UnreleasedVersion extends UnreleasedPlayable {
  title: string;
  label: string | null;
}

export interface UnreleasedTrack extends UnreleasedPlayable {
  key: string;
  title: string;
  genius_id: number | null;
  tracker_key: string | null;
  genius_url: string | null;
  quality_rank: number;
  cover_url: string | null;
  release_date: string | null;
  has_media: boolean | null;
  off_streaming: boolean;
  versions: UnreleasedVersion[];
  best_version_title: string | null;
}

export type UnreleasedTracksResponse = { items: UnreleasedTrack[]; pending: boolean };

export type UnreleasedArtist = { provider: string; external_id: string; name: string };

export type UnreleasedSearchHit = UnreleasedTrack & { artist: UnreleasedArtist };

export type UnreleasedTracksRequest = {
  name: string;
  knownIds?: readonly DiscoverySource[];
};
