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
import type {
  ArtistContent,
  LibraryTrack,
  LibraryTrackPage,
  OwnedStatus,
  SavedTrack,
  UnreleasedHit,
  UnreleasedList,
} from '@features/search/core/hit';
import { parseHitList } from '@features/search/adapters/http/hitDecode';
import { webUrlOrNull } from '@features/search/core/webUrl';

const ACQUISITION_STATUSES: readonly OwnedStatus[] = ['pending', 'ready', 'failed', 'unknown'];

function acquisitionOf(value: unknown): OwnedStatus {
  return oneOf(value, ACQUISITION_STATUSES, 'unknown');
}

function parseVersionMarker(value: unknown, at: string): string {
  return textOf(fieldsOf(value, at)['title'], `${at}.title`);
}

function artistNameOf(value: unknown, at: string): string | null {
  if (value === undefined || value === null) return null;
  return textOf(fieldsOf(value, at)['name'], `${at}.name`);
}

function parseUnreleasedHit(value: unknown, at: string): UnreleasedHit {
  const fields = fieldsOf(value, at);
  return {
    identityKey: textOf(fields['identity_key'], `${at}.identity_key`),
    title: textOf(fields['title'], `${at}.title`),
    artistName: artistNameOf(fields['artist'], `${at}.artist`),
    coverUrl: webUrlOrNull(textOrNull(fields['cover_url'], `${at}.cover_url`)),
    releaseDate: textOrNull(fields['release_date'], `${at}.release_date`),
    versionCount: listOrNone(fields['versions'], `${at}.versions`, parseVersionMarker).length,
    openUrl: webUrlOrNull(textOrNull(fields['open_url'], `${at}.open_url`)),
    openHost: textOrNull(fields['open_host'], `${at}.open_host`),
    offStreaming: flagOf(fields['off_streaming'], `${at}.off_streaming`),
  };
}

export function parseUnreleasedSearch(value: unknown): readonly UnreleasedHit[] {
  const fields = fieldsOf(value, 'unreleased');
  return listOrNone(fields['items'], 'unreleased.items', parseUnreleasedHit);
}

export function parseUnreleasedList(value: unknown): UnreleasedList {
  const fields = fieldsOf(value, 'unreleased');
  return {
    items: listOrNone(fields['items'], 'unreleased.items', parseUnreleasedHit),
    pending: flagOf(fields['pending'], 'unreleased.pending'),
  };
}

export function parseArtistContent(value: unknown): ArtistContent {
  const fields = fieldsOf(value, 'artist-content');
  return {
    topTracks: parseHitList(fields['top_tracks'], 'artist-content.top_tracks'),
    albums: parseHitList(fields['albums'], 'artist-content.albums'),
  };
}

function parseLibraryTrack(value: unknown, at: string): LibraryTrack {
  const fields = fieldsOf(value, at);
  return {
    id: textOf(fields['id'], `${at}.id`),
    title: textOf(fields['title'], `${at}.title`),
    artist: textOf(fields['artist'], `${at}.artist`),
    album: textOrNull(fields['album'], `${at}.album`),
    durationSeconds: numberOrNull(fields['duration_seconds'], `${at}.duration_seconds`),
    status: acquisitionOf(fields['acquisition_status']),
  };
}

export function parseLibraryTrackPage(value: unknown): LibraryTrackPage {
  const fields = fieldsOf(value, 'tracks');
  return {
    items: listOf(fields['items'], 'tracks.items', parseLibraryTrack),
    total: numberOf(fields['total'], 'tracks.total'),
    hasMore: flagOf(fields['has_more'], 'tracks.has_more'),
  };
}

export function parseSavedTrack(value: unknown): SavedTrack {
  const fields = fieldsOf(value, 'track');
  return {
    id: textOf(fields['id'], 'track.id'),
    status: acquisitionOf(fields['acquisition_status']),
  };
}
