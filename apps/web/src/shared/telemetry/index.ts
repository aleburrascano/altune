export * from '@generated/events.generated';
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
  resultClickedEvent,
  searchDegradedEvent,
  searchFailedEvent,
  wrongAlbumPayload,
} from '@shared/telemetry/core/discoveryEvents';
export type { BuiltEvent, ClientEvent, ScreenName } from '@shared/telemetry/core/events';
export {
  SCREEN_ROUTE_PATTERNS,
  screenOfRoute,
  WEB_SCREEN_ROUTES,
} from '@shared/telemetry/core/events';
export type { ImpressionHit } from '@shared/telemetry/core/impressions';
export {
  impressionEvent,
  isVisible,
  shouldEmitImpression,
  VISIBLE_FROM,
} from '@shared/telemetry/core/impressions';
export type { Telemetry, TelemetryDeps } from '@shared/telemetry/ports/telemetry';
export { createTelemetry } from '@shared/telemetry/shell/telemetry';
export { TelemetryProvider, useTelemetry } from '@shared/telemetry/view/TelemetryProvider';
