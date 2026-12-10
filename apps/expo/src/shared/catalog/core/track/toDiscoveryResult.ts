import type { DiscoveryResult } from '@shared/catalog/core/discoveryResult';
import type { TrackResponse } from '@shared/catalog/core/track/response';

function trackExtras(track: TrackResponse): Record<string, unknown> {
  const extras: Record<string, unknown> = {};
  if (track.album != null) extras['album'] = track.album;
  if (track.duration_seconds != null) extras['duration_seconds'] = track.duration_seconds;
  if (track.track_number != null) extras['track_position'] = track.track_number;
  if (track.featured_artists && track.featured_artists.length > 0) {
    extras['featured_artists'] = track.featured_artists;
  }
  extras['acquisition_status'] = track.acquisition_status;
  extras['track_id'] = track.id;
  return extras;
}

export function trackToDiscoveryResult(track: TrackResponse): DiscoveryResult {
  return {
    kind: 'track',
    title: track.title,
    subtitle: track.artist,
    image_url: track.artwork_url === '' ? null : track.artwork_url,
    confidence: 'high',
    identity_key: track.identity_key,
    sources: [],
    extras: trackExtras(track),
  };
}
