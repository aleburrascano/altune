import type {
  AcquisitionStatus,
  AddOutcome,
  AlbumGroup,
  ArtistGroup,
  FeaturedArtist,
  FeaturingPage,
  GroupPage,
  LibraryTrack,
  Playlist,
  PlaylistDetail,
  PlaylistPage,
  TrackFacts,
  TrackPage,
} from '@features/library/core/types';
import {
  fieldsOf,
  flagOf,
  listOf,
  listOrNone,
  numberOf,
  numberOrNull,
  oneOf,
  textOf,
  textOrNull,
} from '@shared/apiClient';
import { webUrlOrNull } from '@shared/ui';

const STATUSES: readonly AcquisitionStatus[] = ['pending', 'ready', 'failed', 'unknown'];

function parseFeaturedArtist(value: unknown, at: string): FeaturedArtist {
  const fields = fieldsOf(value, at);
  return {
    name: textOf(fields.name, `${at}.name`),
    mbid: textOrNull(fields.mbid, `${at}.mbid`),
    deezerId: numberOrNull(fields.deezer_id, `${at}.deezer_id`),
  };
}

function parseTrack(value: unknown, at: string): LibraryTrack {
  const fields = fieldsOf(value, at);
  return {
    addedAt: textOf(fields.added_at, `${at}.added_at`),
    albumArtist: textOrNull(fields.album_artist, `${at}.album_artist`),
    genre: textOrNull(fields.genre, `${at}.genre`),
    featuredArtists: listOrNone(
      fields.featured_artists,
      `${at}.featured_artists`,
      parseFeaturedArtist,
    ),
    failureMessage: textOrNull(fields.failure_message, `${at}.failure_message`),
    failureReason: textOrNull(fields.failure_reason, `${at}.failure_reason`),
    status: oneOf(fields.acquisition_status, STATUSES, 'unknown'),
    artworkUrl: webUrlOrNull(textOrNull(fields.artwork_url, `${at}.artwork_url`)),
    id: textOf(fields.id, `${at}.id`),
    title: textOf(fields.title, `${at}.title`),
    artist: textOf(fields.artist, `${at}.artist`),
    durationSeconds: numberOrNull(fields.duration_seconds, `${at}.duration_seconds`),
    album: textOrNull(fields.album, `${at}.album`),
    trackNumber: numberOrNull(fields.track_number, `${at}.track_number`),
    year: numberOrNull(fields.year, `${at}.year`),
    albumKey: textOrNull(fields.album_identity_key, `${at}.album_identity_key`),
    artistKey: textOrNull(fields.artist_identity_key, `${at}.artist_identity_key`),
  };
}

export function parseTrackPage(value: unknown): TrackPage {
  const fields = fieldsOf(value, 'tracks');
  return {
    items: listOf(fields.items, 'tracks.items', parseTrack),
    total: numberOf(fields.total, 'tracks.total'),
    offset: numberOf(fields.offset, 'tracks.offset'),
    hasMore: flagOf(fields.has_more, 'tracks.has_more'),
  };
}

export function parseFeaturing(value: unknown): FeaturingPage {
  const fields = fieldsOf(value, 'featuring');
  return {
    items: listOf(fields.items, 'featuring.items', parseTrack),
    total: numberOf(fields.total, 'featuring.total'),
  };
}

export function parseTrackFacts(value: unknown): TrackFacts | null {
  const status = fieldsOf(value, 'status');
  if (status.server_facts === undefined || status.server_facts === null) return null;
  const at = 'status.server_facts';
  const fields = fieldsOf(status.server_facts, at);
  return {
    completedAt: textOf(fields.completed_at, `${at}.completed_at`),
    measuredSeconds: numberOrNull(fields.measured_seconds, `${at}.measured_seconds`),
    targetSeconds: numberOrNull(fields.target_seconds, `${at}.target_seconds`),
    codec: textOrNull(fields.source_codec, `${at}.source_codec`),
    kbps: numberOrNull(fields.source_kbps, `${at}.source_kbps`),
    storedBytes: numberOrNull(fields.stored_bytes, `${at}.stored_bytes`),
  };
}

function parseAlbum(value: unknown, at: string): AlbumGroup {
  const fields = fieldsOf(value, at);
  return {
    key: textOf(fields.key, `${at}.key`),
    identityKey: textOf(fields.identity_key, `${at}.identity_key`),
    album: textOf(fields.album, `${at}.album`),
    artist: textOf(fields.artist, `${at}.artist`),
    artworkUrl: webUrlOrNull(textOrNull(fields.artwork_url, `${at}.artwork_url`)),
    year: numberOrNull(fields.year, `${at}.year`),
    trackCount: numberOf(fields.track_count, `${at}.track_count`),
  };
}

function parseArtist(value: unknown, at: string): ArtistGroup {
  const fields = fieldsOf(value, at);
  return {
    key: textOf(fields.key, `${at}.key`),
    identityKey: textOf(fields.identity_key, `${at}.identity_key`),
    artist: textOf(fields.artist, `${at}.artist`),
    artworkUrl: webUrlOrNull(textOrNull(fields.artwork_url, `${at}.artwork_url`)),
    trackCount: numberOf(fields.track_count, `${at}.track_count`),
  };
}

export function parseAlbumPage(value: unknown): GroupPage<AlbumGroup> {
  const fields = fieldsOf(value, 'albums');
  return {
    items: listOf(fields.items, 'albums.items', parseAlbum),
    total: numberOf(fields.total, 'albums.total'),
  };
}

export function parseArtistPage(value: unknown): GroupPage<ArtistGroup> {
  const fields = fieldsOf(value, 'artists');
  return {
    items: listOf(fields.items, 'artists.items', parseArtist),
    total: numberOf(fields.total, 'artists.total'),
  };
}

function parseArtworkUrl(value: unknown, at: string): string | null {
  return webUrlOrNull(textOf(value, at));
}

function parsePlaylistFields(fields: Readonly<Record<string, unknown>>, at: string): Playlist {
  return {
    id: textOf(fields.id, `${at}.id`),
    name: textOf(fields.name, `${at}.name`),
    trackCount: numberOf(fields.track_count, `${at}.track_count`),
    artworkUrls: listOf(
      fields.preview_artwork_urls,
      `${at}.preview_artwork_urls`,
      parseArtworkUrl,
    ).filter((url) => url !== null),
    createdAt: textOf(fields.created_at, `${at}.created_at`),
    updatedAt: textOf(fields.updated_at, `${at}.updated_at`),
  };
}

export function parsePlaylist(value: unknown, at = 'playlist'): Playlist {
  return parsePlaylistFields(fieldsOf(value, at), at);
}

export function parsePlaylistPage(value: unknown): PlaylistPage {
  const fields = fieldsOf(value, 'playlists');
  return {
    items: listOf(fields.items, 'playlists.items', parsePlaylist),
    total: numberOf(fields.total, 'playlists.total'),
  };
}

export function parsePlaylistDetail(value: unknown): PlaylistDetail {
  const fields = fieldsOf(value, 'playlist');
  return {
    ...parsePlaylistFields(fields, 'playlist'),
    totalDurationSeconds: numberOf(
      fields.total_duration_seconds,
      'playlist.total_duration_seconds',
    ),
    tracks: listOf(fields.tracks, 'playlist.tracks', parseTrack),
  };
}

export function parseRemoved(value: unknown): number {
  return numberOf(fieldsOf(value, 'removed').removed, 'removed.removed');
}

export function parseAddOutcome(value: unknown): AddOutcome {
  const fields = fieldsOf(value, 'added');
  return {
    added: numberOf(fields.added, 'added.added'),
    skipped: numberOf(fields.skipped, 'added.skipped'),
  };
}
