export { createHttpEventSender } from '@shared/telemetry/adapters/http/eventSender';
export {
  createBrowserScheduler,
  createPageLifecycle,
} from '@shared/telemetry/adapters/browser/pageLifecycle';
export { installWindowErrorReporting } from '@shared/telemetry/adapters/browser/windowErrors';
export type {
  ErrorEventLike,
  RejectionEventLike,
} from '@shared/telemetry/adapters/browser/windowErrors';
export { createOutboxStorage } from '@shared/telemetry/adapters/storage/outboxStorage';
export type { ClientErrorSource } from '@shared/telemetry/core/clientErrors';
export type { BuiltEvent, ClientEvent } from '@shared/telemetry/core/events';
export {
  libraryAddEvent,
  listenEvent,
  resultClickedEvent,
  searchDegradedEvent,
  searchFailedEvent,
  wrongAlbumPayload,
} from '@shared/telemetry/core/discoveryEvents';
export type {
  ListenSignalType,
  ListenedTrack,
  ProviderOutcome,
  QueryFailureSource,
  RankedResult,
} from '@shared/telemetry/core/discoveryEvents';
export {
  VISIBLE_FROM,
  impressionEvent,
  isVisible,
  shouldEmitImpression,
} from '@shared/telemetry/core/impressions';
export type { ImpressionHit } from '@shared/telemetry/core/impressions';
export type { Telemetry, TelemetryDeps } from '@shared/telemetry/ports/telemetry';
export { createTelemetry } from '@shared/telemetry/shell/telemetry';
export { TelemetryProvider, useTelemetry } from '@shared/telemetry/view/TelemetryProvider';
