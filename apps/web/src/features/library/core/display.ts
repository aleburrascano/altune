import type {
  AcquisitionStatus,
  AlbumGroup,
  ArtistGroup,
  LibraryTrack,
  Playlist,
  PlayTrack,
} from '@features/library/core/types';
import { strings } from '@generated/strings';
import { formatDate } from '@shared/ui';

const SECONDS_PER_MINUTE = 60;

export function statusText(status: AcquisitionStatus): string {
  switch (status) {
    case 'pending':
      return strings.library.track.pending.status;
    case 'failed':
      return strings.library.track.failed.status;
    case 'ready':
    case 'unknown':
      return strings.library.track.ready.status;
  }
}

export function failureNote(track: LibraryTrack): string | null {
  if (track.status !== 'failed') return null;
  const note = track.failureMessage ?? track.failureReason;
  return note === null || note === '' ? null : note;
}

export function trackLine(track: LibraryTrack): string {
  return track.album === null ? track.artist : `${track.artist} · ${track.album}`;
}

export function albumLine(album: AlbumGroup): string {
  const parts = [album.artist, strings.library.tracks.count({ count: album.trackCount })];
  if (album.year !== null) parts.splice(1, 0, String(album.year));
  return parts.join(' · ');
}

export function artistLine(artist: ArtistGroup): string {
  return strings.library.tracks.count({ count: artist.trackCount });
}

export function groupMeta(
  subtitle: string | null,
  year: number | null,
  total: number | null,
): string {
  const parts = [subtitle, year === null ? null : String(year)];
  if (total !== null && total > 0) parts.push(strings.library.tracks.count({ count: total }));
  return parts.filter((part) => part !== null && part !== '').join(' · ');
}

export interface GroupFacts {
  readonly artworkUrl: string | null;
  readonly year: number | null;
}

export function groupFacts(tracks: readonly LibraryTrack[]): GroupFacts {
  return {
    artworkUrl: tracks.find((track) => track.artworkUrl !== null)?.artworkUrl ?? null,
    year: tracks[0]?.year ?? null,
  };
}

export function playlistLine(playlist: Playlist): string {
  return [
    strings.library.tracks.count({ count: playlist.trackCount }),
    strings.library.playlist.updated.body({ date: formatDate(playlist.updatedAt) }),
  ].join(' · ');
}

export function playlistDates(playlist: Playlist): string {
  return [
    strings.library.playlist.created.body({ date: formatDate(playlist.createdAt) }),
    strings.library.playlist.updated.body({ date: formatDate(playlist.updatedAt) }),
  ].join(' · ');
}

export function playlistSummary(trackCount: number, totalDurationSeconds: number): string {
  const tracks = strings.library.tracks.count({ count: trackCount });
  const minutes = Math.round(totalDurationSeconds / SECONDS_PER_MINUTE);
  return minutes < 1 ? tracks : strings.library.playlist.summary.body({ tracks, minutes });
}

const NO_COVERS: readonly string[] = [];

export function coversOf(url: string | null): readonly string[] {
  return url === null ? NO_COVERS : [url];
}

const WARM_LIMIT = 10;

export function warmableIds(tracks: readonly LibraryTrack[]): readonly string[] {
  return tracks
    .filter((track) => track.status === 'ready')
    .slice(0, WARM_LIMIT)
    .map((track) => track.id);
}

export function playableOf(track: LibraryTrack): PlayTrack | null {
  if (track.status !== 'ready') return null;
  return {
    trackId: track.id,
    title: track.title,
    artist: track.artist,
    artworkUrl: track.artworkUrl,
    durationSeconds: track.durationSeconds,
  };
}

export function queueFrom(tracks: readonly LibraryTrack[], startId: string): readonly PlayTrack[] {
  const start = tracks.findIndex((track) => track.id === startId);
  return tracks
    .slice(Math.max(start, 0))
    .map(playableOf)
    .filter((track) => track !== null);
}

export function playablesOf(tracks: readonly LibraryTrack[]): readonly PlayTrack[] {
  return tracks.map(playableOf).filter((track) => track !== null);
}

export function trackLabel(track: LibraryTrack): string {
  return `${track.title} — ${track.artist}`;
}
