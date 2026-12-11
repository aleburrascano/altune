export type Scalar = string | number | boolean | null;
export type Row = Readonly<Record<string, Scalar>>;
export type PayloadValue = Scalar | Row | readonly Scalar[] | readonly Row[];
export type EventPayload = Readonly<Record<string, PayloadValue>>;
export type EventChannel = 'discovery' | 'operational';

export const EVENT_TYPES = [
  'results_shown',
  'result_clicked',
  'play',
  'skip',
  'completed',
  'library_add',
  'wrong_album',
  'search_failed',
  'search_degraded',
  'playback_health',
  'search_detail_health',
  'download_ui',
  'client_error',
  'user_action',
  'failure_shown',
  'sse_reconnect',
  'outbox_flush_failed',
  'download_failed',
  'screen_view',
  'play_start',
] as const;
export type ClientEventType = (typeof EVENT_TYPES)[number];

const EVENT_CHANNEL: Readonly<Record<ClientEventType, EventChannel>> = {
  results_shown: 'discovery',
  result_clicked: 'discovery',
  play: 'discovery',
  skip: 'discovery',
  completed: 'discovery',
  library_add: 'discovery',
  wrong_album: 'discovery',
  search_failed: 'discovery',
  search_degraded: 'discovery',
  playback_health: 'operational',
  search_detail_health: 'operational',
  download_ui: 'operational',
  client_error: 'operational',
  user_action: 'operational',
  failure_shown: 'operational',
  sse_reconnect: 'operational',
  outbox_flush_failed: 'operational',
  download_failed: 'operational',
  screen_view: 'operational',
  play_start: 'operational',
};

export function channelOf(type: ClientEventType): EventChannel {
  return EVENT_CHANNEL[type];
}

export interface ClientEvent {
  readonly type: ClientEventType;
  readonly search_id?: string;
  readonly correlation_id?: string;
  readonly payload?: EventPayload;
}
function event(type: ClientEventType, payload?: EventPayload, searchId?: string): ClientEvent {
  return {
    type,
    ...(searchId === undefined ? null : { search_id: searchId }),
    ...(payload === undefined ? null : { payload }),
  };
}

export function buildResultsShown(payload?: EventPayload, searchId?: string): ClientEvent {
  return event('results_shown', payload, searchId);
}

export function buildResultClicked(payload?: EventPayload, searchId?: string): ClientEvent {
  return event('result_clicked', payload, searchId);
}

export function buildPlay(payload?: EventPayload, searchId?: string): ClientEvent {
  return event('play', payload, searchId);
}

export function buildSkip(payload?: EventPayload, searchId?: string): ClientEvent {
  return event('skip', payload, searchId);
}

export function buildCompleted(payload?: EventPayload, searchId?: string): ClientEvent {
  return event('completed', payload, searchId);
}

export function buildLibraryAdd(payload?: EventPayload, searchId?: string): ClientEvent {
  return event('library_add', payload, searchId);
}

export function buildWrongAlbum(payload?: EventPayload, searchId?: string): ClientEvent {
  return event('wrong_album', payload, searchId);
}

export function buildSearchFailed(payload?: EventPayload, searchId?: string): ClientEvent {
  return event('search_failed', payload, searchId);
}

export function buildSearchDegraded(payload?: EventPayload, searchId?: string): ClientEvent {
  return event('search_degraded', payload, searchId);
}

export function buildClientError(payload?: EventPayload): ClientEvent {
  return event('client_error', payload);
}

export function buildFailureShown(payload?: EventPayload): ClientEvent {
  return event('failure_shown', payload);
}

export function buildScreenView(payload?: EventPayload): ClientEvent {
  return event('screen_view', payload);
}

export function buildPlayStart(payload?: EventPayload): ClientEvent {
  return event('play_start', payload);
}
