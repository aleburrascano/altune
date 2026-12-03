import type { PlaybackSource, PlaybackTrack } from '@shared/catalog/core/playbackTrack';
import type { TrackId } from '@shared/catalog/core/ids';

export type PlaybackStatus = 'idle' | 'loading' | 'playing' | 'paused' | 'ended' | 'error';

export type PlaybackErrorKind =
  | 'network'
  | 'auth'
  | 'not_found'
  | 'decode'
  | 'queue_out_of_sync'
  | 'queue_update_failed'
  | 'unknown';

export interface PlaybackState {
  readonly status: PlaybackStatus;
  readonly track: PlaybackTrack | null;
  readonly positionMs: number;
  readonly durationMs: number;
  readonly errorMessage: string | null;
  readonly errorKind: PlaybackErrorKind | null;
}

export interface TrackPlayback extends PlaybackState {
  play(track: PlaybackTrack): Promise<void>;
  pause(): void;
}

export function playingLibraryTrackId(
  playback: Pick<PlaybackState, 'status' | 'track'>,
): TrackId | null {
  const isActive = playback.status === 'playing' || playback.status === 'loading';
  if (!isActive || !playback.track || playback.track.source.kind !== 'library') return null;
  return playback.track.source.trackId;
}

export function isCurrentlyPlaying(
  playback: Pick<PlaybackState, 'status' | 'track'>,
  source: PlaybackSource,
): boolean {
  const isActive = playback.status === 'playing' || playback.status === 'loading';
  if (!isActive || !playback.track) return false;
  if (source.kind === 'library') {
    return (
      playback.track.source.kind === 'library' && playback.track.source.trackId === source.trackId
    );
  }
  return (
    playback.track.source.kind === 'preview' &&
    playback.track.source.previewUrl === source.previewUrl
  );
}
