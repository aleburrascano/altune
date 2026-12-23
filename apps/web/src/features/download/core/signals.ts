import { errorReasonOf } from '@features/download/core/errorReason';
import type { ServerFrame } from '@features/download/core/frames';
import type { LifecycleEvent, TrackNames } from '@features/download/core/lifecycle';
import { phaseOfStage } from '@features/download/core/phase';
import type { LibraryFrame } from '@features/download/ports/downloadPorts';
import type { components } from '@generated/wire.generated';

export type Signal =
  | { readonly kind: 'unknown' }
  | { readonly kind: 'ignored' }
  | { readonly kind: 'eventsLost' }
  | { readonly kind: 'library'; readonly frame: LibraryFrame }
  | { readonly kind: 'lifecycle'; readonly event: LifecycleEvent };

type Schemas = components['schemas'];

type DownloadEventName = Schemas[
  | 'TrackAcquisitionStartedFrame'
  | 'TrackAcquisitionProgressFrame'
  | 'TrackAcquisitionCompletedFrame'
  | 'TrackAcquisitionFailedFrame'
  | 'TrackReplaceFailedFrame'
  | 'TrackDeletedFrame']['event'];

type FrameFields = ServerFrame['data'];
type ReadEvent = (trackId: string, fields: FrameFields) => LifecycleEvent | null;

const RESYNC: Schemas['ResyncFrame']['event'] = 'resync';

const LIBRARY_EVENTS: Readonly<Record<LibraryFrame['event'], true>> = {
  track_added_to_library: true,
  track_added_to_playlist: true,
  tracks_added_to_playlist: true,
  track_removed_from_playlist: true,
  tracks_removed_from_playlist: true,
  playlist_created: true,
  playlist_deleted: true,
  playlist_renamed: true,
  playlist_reordered: true,
};

const DOWNLOAD_EVENTS: Readonly<Record<DownloadEventName, ReadEvent>> = {
  track_acquisition_started: (trackId, fields) => ({
    type: 'started',
    trackId,
    names: namesOf(fields),
  }),
  track_acquisition_progress: (trackId, fields) => {
    const phase = phaseOfStage(fields.stage);
    return phase === null ? null : { type: 'progressed', trackId, phase, names: namesOf(fields) };
  },
  track_acquisition_completed: (trackId) => ({ type: 'completed', trackId }),
  track_acquisition_failed: (trackId, fields) => ({
    type: 'failed',
    trackId,
    reason: errorReasonOf(fields.reason),
  }),
  track_replace_failed: (trackId) => ({ type: 'replaceFailed', trackId }),
  track_deleted: (trackId) => ({ type: 'deleted', trackId }),
};

function nonEmptyText(value: unknown): string | null {
  return typeof value === 'string' && value !== '' ? value : null;
}

function namesOf(fields: FrameFields): TrackNames {
  return { title: nonEmptyText(fields.title), artist: nonEmptyText(fields.artist) };
}

function trackIdOf(frame: ServerFrame): string | null {
  return nonEmptyText(frame.data.track_id);
}

export function frameName(frame: ServerFrame): string {
  const trackId = trackIdOf(frame);
  const id = frame.id === '' ? '' : ` ${frame.id}`;
  return `${frame.event} frame${id}${trackId === null ? '' : ` of track ${trackId}`}`;
}

export function changesLibrary(event: LifecycleEvent): boolean {
  return event.type !== 'progressed';
}

function isLibraryEvent(event: string): event is LibraryFrame['event'] {
  return Object.hasOwn(LIBRARY_EVENTS, event);
}

export function signalOf(frame: ServerFrame): Signal {
  if (frame.event === RESYNC) return { kind: 'eventsLost' };
  if (isLibraryEvent(frame.event))
    return { kind: 'library', frame: { event: frame.event, data: frame.data } };
  const known = Object.entries(DOWNLOAD_EVENTS).find(([name]) => name === frame.event);
  if (known === undefined) return { kind: 'unknown' };
  const [, readEvent] = known;
  const trackId = trackIdOf(frame);
  const event = trackId === null ? null : readEvent(trackId, frame.data);
  return event === null ? { kind: 'ignored' } : { kind: 'lifecycle', event };
}
