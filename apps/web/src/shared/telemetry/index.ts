export type {
  InteractionFacts,
  InteractionHost,
  InteractionWatch,
} from '@shared/telemetry/adapters/browser/interactions';
export {
  browserInteractionHost,
  watchInteractions,
} from '@shared/telemetry/adapters/browser/interactions';
export {
  createBrowserScheduler,
  createPageLifecycle,
} from '@shared/telemetry/adapters/browser/pageLifecycle';
export type {
  ErrorEventLike,
  RejectionEventLike,
} from '@shared/telemetry/adapters/browser/windowErrors';
export { installWindowErrorReporting } from '@shared/telemetry/adapters/browser/windowErrors';
export { createHttpEventSender } from '@shared/telemetry/adapters/http/eventSender';
export { createOutboxStorage } from '@shared/telemetry/adapters/storage/outboxStorage';
export type { ClientErrorSource } from '@shared/telemetry/core/clientErrors';
export type {
  ListenedTrack,
  ListenSignalType,
  ProviderOutcome,
  QueryFailureSource,
  RankedResult,
} from '@shared/telemetry/core/discoveryEvents';
export {
  libraryAddEvent,
  listenEvent,
  listPosition,
  resultClickedEvent,
  searchDegradedEvent,
  searchFailedEvent,
  wrongAlbumPayload,
} from '@shared/telemetry/core/discoveryEvents';
export * from '@shared/telemetry/core/events';
export type { ImpressionHit } from '@shared/telemetry/core/impressions';
export {
  isVisible,
  shouldEmitImpression,
  VISIBLE_FROM,
} from '@shared/telemetry/core/impressions';
export type { JourneyBook } from '@shared/telemetry/core/journeyBook';
export { playlistFailureOf, rollbackReasonOf } from '@shared/telemetry/core/outcomes';
export type { Telemetry, TelemetryDeps } from '@shared/telemetry/ports/telemetry';
export {
  holdCopy,
  holdSaveRequested,
  holdStarted,
  recordEnded,
  recordImpression,
  recordStarted,
  saveSubject,
  timeUntil,
} from '@shared/telemetry/shell/journeyUse';
export { createTelemetry } from '@shared/telemetry/shell/telemetry';
export { TelemetryProvider, useTelemetry } from '@shared/telemetry/view/TelemetryProvider';
