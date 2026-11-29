import type { EventEffects } from '@shared/events';
import type { Acquisition } from '@features/acquisition';

export type AcquisitionEventEffects = Omit<EventEffects, 'audioReplaced'>;

export function acquisitionEffects(acquisition: Acquisition): AcquisitionEventEffects {
  function statuses() {
    return acquisition.trackStatus.getState();
  }
  function downloads() {
    return acquisition.downloads.getState();
  }
  return {
    audioInvalidated: (trackId) => acquisition.audioReplaced.notify(trackId),
    isStaleStart: (trackId) => acquisition.isStaleStart(trackId),
    statusReported: (trackId, status) => statuses().patch(trackId, status, 'sse'),
    trackIdentified: (trackId, identity) => statuses().link(identity, trackId),
    trackForgotten: (trackId) => statuses().remove(trackId),
    downloadMetaKnown: (trackId, meta) => downloads().rememberMeta(trackId, meta),
    downloadStarted: (trackId, meta) => downloads().start(trackId, meta),
    downloadProgressed: (trackId, stage, meta) =>
      acquisition.downloadProgressed(trackId, stage, meta),
    downloadCompleted: (trackId) => downloads().complete(trackId),
    downloadFailed: (trackId) => downloads().fail(trackId),
  };
}
