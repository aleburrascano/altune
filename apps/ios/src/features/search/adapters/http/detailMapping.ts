import type { UnreleasedAudioLink, UnreleasedTrack, UnreleasedVersion } from '@shared/catalog';
import type {
  ArtistContentResponse as WireArtistContent,
  ContentFetchResponse as WireContentFetch,
  DeezerEnrichmentResponse as WireDeezerEnrichment,
  EnrichmentResponse as WireEnrichment,
  ListAlbumsResponse as WireAlbumsPage,
  UnreleasedAudioLink as WireAudioLink,
  UnreleasedTrack as WireUnreleasedTrack,
  UnreleasedTracksResponse as WireUnreleasedTracks,
  UnreleasedVersion as WireUnreleasedVersion,
} from '@shared/apiClient';

import type {
  ArtistContentResponse,
  ContentFetchResponse,
  DeezerEnrichmentResponse,
  EnrichmentResponse,
  LibraryAlbumsPage,
} from '@features/search/core/content';
import type { UnreleasedTracksResponse } from '@features/search/core/unreleasedTracks';

export function toContentFetch(wire: WireContentFetch): ContentFetchResponse {
  return { items: wire.items, provider_name: wire.provider_name, status: wire.status };
}

export function toArtistContent(wire: WireArtistContent): ArtistContentResponse {
  return {
    top_tracks: toContentFetch(wire.top_tracks),
    albums: toContentFetch(wire.albums),
  };
}

export function toEnrichment(wire: WireEnrichment): EnrichmentResponse {
  return {
    has_content: wire.has_content,
    mbid: wire.mbid,
    genres: wire.genres,
    year: wire.year,
    rating: wire.rating,
    rating_votes: wire.rating_votes,
    primary_type: wire.primary_type,
    secondary_types: wire.secondary_types,
    external_ids: wire.external_ids,
    artwork_url: wire.artwork_url,
  };
}

export function toDeezerEnrichment(wire: WireDeezerEnrichment): DeezerEnrichmentResponse {
  const mapped: DeezerEnrichmentResponse = {
    has_content: wire.has_content,
    bpm: wire.bpm,
    gain: wire.gain,
    explicit: wire.explicit,
    label: wire.label,
    genres: wire.genres,
    upc: wire.upc,
    record_type: wire.record_type,
  };
  if (wire.featured_artists !== undefined) mapped.featured_artists = wire.featured_artists;
  return mapped;
}

function toAudioLink(wire: WireAudioLink): UnreleasedAudioLink {
  return { provider: wire.provider, external_id: wire.external_id, url: wire.url };
}

function toVersion(wire: WireUnreleasedVersion): UnreleasedVersion {
  return {
    title: wire.title,
    label: wire.label,
    quality: wire.quality,
    audio_links: wire.audio_links.map(toAudioLink),
    open_url: wire.open_url,
    open_host: wire.open_host,
    extras: wire.extras,
  };
}

function toUnreleasedTrack(wire: WireUnreleasedTrack): UnreleasedTrack {
  return {
    key: wire.key,
    genius_id: wire.genius_id,
    tracker_key: wire.tracker_key,
    title: wire.title,
    quality: wire.quality,
    quality_rank: wire.quality_rank,
    cover_url: wire.cover_url,
    genius_url: wire.genius_url,
    release_date: wire.release_date,
    has_media: wire.has_media,
    off_streaming: wire.off_streaming,
    audio_links: wire.audio_links.map(toAudioLink),
    open_url: wire.open_url,
    open_host: wire.open_host,
    versions: wire.versions.map(toVersion),
    best_version_title: wire.best_version_title,
    identity_key: wire.identity_key,
    extras: wire.extras,
  };
}

export function toUnreleasedTracks(wire: WireUnreleasedTracks): UnreleasedTracksResponse {
  return { items: wire.items.map(toUnreleasedTrack), pending: wire.pending };
}

export function toAlbumsPage(wire: WireAlbumsPage): LibraryAlbumsPage {
  return {
    items: wire.items.map((group) => ({
      identity_key: group.identity_key,
      album: group.album,
      artist: group.artist,
      artwork_url: group.artwork_url,
      year: group.year,
      track_count: group.track_count,
    })),
    total: wire.total,
  };
}
