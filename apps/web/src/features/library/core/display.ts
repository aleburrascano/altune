import { countLabel } from '@shared/ui';
import type {
  AcquisitionStatus,
  AlbumGroup,
  ArtistGroup,
  LibraryTrack,
  PlayTrack,
  Playlist,
} from '@features/library/core/types';

const SECONDS_PER_MINUTE = 60;

export function statusText(status: AcquisitionStatus): string {
  switch (status) {
    case 'pending':
      return 'Downloading…';
    case 'failed':
      return 'Download failed';
    case 'ready':
    case 'unknown':
      return 'In library';
  }
}

export function trackLine(track: LibraryTrack): string {
  return track.album === null ? track.artist : `${track.artist} · ${track.album}`;
}

export function albumLine(album: AlbumGroup): string {
  const parts = [album.artist, countLabel(album.trackCount, 'track')];
  if (album.year !== null) parts.splice(1, 0, String(album.year));
  return parts.join(' · ');
}

export function artistLine(artist: ArtistGroup): string {
  return countLabel(artist.trackCount, 'track');
}

export function playlistLine(playlist: Playlist): string {
  return countLabel(playlist.trackCount, 'track');
}

export function playlistSummary(trackCount: number, totalDurationSeconds: number): string {
  const tracks = countLabel(trackCount, 'track');
  const minutes = Math.round(totalDurationSeconds / SECONDS_PER_MINUTE);
  return minutes < 1 ? tracks : `${tracks} · ${String(minutes)} min`;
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
