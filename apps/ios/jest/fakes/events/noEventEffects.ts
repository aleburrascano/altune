import type { EventEffects } from '@shared/events';

export const noEventEffects: EventEffects = {
  audioReplaced: () => undefined,
  audioInvalidated: () => undefined,
  isStaleStart: () => false,
  statusReported: () => undefined,
  trackIdentified: () => undefined,
  trackForgotten: () => undefined,
  downloadMetaKnown: () => undefined,
  downloadStarted: () => undefined,
  downloadProgressed: () => undefined,
  downloadCompleted: () => undefined,
  downloadFailed: () => undefined,
};
