import { errorReasonOf } from '@features/download/core/errorReason';
import type { ServerFrame } from '@features/download/core/frames';
import type { LifecycleEvent, TrackNames } from '@features/download/core/lifecycle';
import { phaseOfStage } from '@features/download/core/phase';

export interface Signal {
  readonly recognised: boolean;
  readonly lifecycle: LifecycleEvent | null;
  readonly libraryChanged: boolean;
}

const UNKNOWN: Signal = { recognised: false, lifecycle: null, libraryChanged: false };
const IGNORED: Signal = { recognised: true, lifecycle: null, libraryChanged: false };
const LIBRARY_ONLY: Signal = { recognised: true, lifecycle: null, libraryChanged: true };

const RESYNC = 'resync';

const LIBRARY_EVENTS: readonly string[] = [
  'track_added_to_library',
  'track_added_to_playlist',
  'tracks_added_to_playlist',
  'track_removed_from_playlist',
  'tracks_removed_from_playlist',
  'playlist_created',
  'playlist_deleted',
  'playlist_renamed',
  'playlist_reordered',
  RESYNC,
];

const ACQUISITION_EVENTS: readonly string[] = [
  'track_acquisition_started',
  'track_acquisition_progress',
  'track_acquisition_completed',
  'track_acquisition_failed',
  'track_replace_failed',
  'track_deleted',
];

function nonEmptyText(value: unknown): string | null {
  return typeof value === 'string' && value !== '' ? value : null;
}

function namesOf(frame: ServerFrame): TrackNames {
  return { title: nonEmptyText(frame.data.title), artist: nonEmptyText(frame.data.artist) };
}

function withLifecycle(lifecycle: LifecycleEvent | null): Signal {
  return { recognised: true, lifecycle, libraryChanged: lifecycle !== null };
}

function acquisitionSignal(frame: ServerFrame, trackId: string): Signal {
  switch (frame.event) {
    case 'track_acquisition_started':
      return withLifecycle({ type: 'started', trackId, names: namesOf(frame) });
    case 'track_acquisition_completed':
      return withLifecycle({ type: 'completed', trackId });
    case 'track_acquisition_failed':
      return withLifecycle({ type: 'failed', trackId, reason: errorReasonOf(frame.data.reason) });
    case 'track_replace_failed':
      return withLifecycle({ type: 'replaceFailed', trackId });
    case 'track_deleted':
      return withLifecycle({ type: 'deleted', trackId });
    default:
      return progressSignal(frame, trackId);
  }
}

function progressSignal(frame: ServerFrame, trackId: string): Signal {
  if (frame.event !== 'track_acquisition_progress') return UNKNOWN;
  const phase = phaseOfStage(frame.data.stage);
  if (phase === null) return IGNORED;
  return {
    recognised: true,
    lifecycle: { type: 'progressed', trackId, phase, names: namesOf(frame) },
    libraryChanged: false,
  };
}

function trackIdOf(frame: ServerFrame): string | null {
  return nonEmptyText(frame.data.track_id);
}

export function frameName(frame: ServerFrame): string {
  const trackId = trackIdOf(frame);
  const id = frame.id === '' ? '' : ` ${frame.id}`;
  return `${frame.event} frame${id}${trackId === null ? '' : ` of track ${trackId}`}`;
}

export function saysEventsWereLost(frame: ServerFrame): boolean {
  return frame.event === RESYNC;
}

export function signalOf(frame: ServerFrame): Signal {
  if (LIBRARY_EVENTS.includes(frame.event)) return LIBRARY_ONLY;
  const trackId = trackIdOf(frame);
  if (trackId !== null) return acquisitionSignal(frame, trackId);
  return ACQUISITION_EVENTS.includes(frame.event) ? IGNORED : UNKNOWN;
}
