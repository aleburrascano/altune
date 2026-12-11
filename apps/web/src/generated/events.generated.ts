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

export interface ClientEvent<T extends ClientEventType = ClientEventType> {
  readonly type: T;
  readonly search_id?: string;
  readonly correlation_id?: string;
  readonly payload?: EventPayload;
}
declare const BUILT: unique symbol;
type Branded<T extends ClientEventType> = ClientEvent<T> & {
  readonly [BUILT]: T;
};
export type BuiltEvent<T extends ClientEventType = ClientEventType> = {
  [K in T]: Branded<K>;
}[T];
function event<T extends ClientEventType>(
  type: T,
  payload?: EventPayload,
  searchId?: string,
): Branded<T> {
  return {
    type,
    ...(searchId === undefined ? null : { search_id: searchId }),
    ...(payload === undefined ? null : { payload }),
  } as Branded<T>;
}

export function buildResultsShown(
  payload?: EventPayload,
  searchId?: string,
): BuiltEvent<'results_shown'> {
  return event('results_shown', payload, searchId);
}

export function buildResultClicked(
  payload?: EventPayload,
  searchId?: string,
): BuiltEvent<'result_clicked'> {
  return event('result_clicked', payload, searchId);
}

export function buildPlay(payload?: EventPayload, searchId?: string): BuiltEvent<'play'> {
  return event('play', payload, searchId);
}

export function buildSkip(payload?: EventPayload, searchId?: string): BuiltEvent<'skip'> {
  return event('skip', payload, searchId);
}

export function buildCompleted(payload?: EventPayload, searchId?: string): BuiltEvent<'completed'> {
  return event('completed', payload, searchId);
}

export function buildLibraryAdd(
  payload?: EventPayload,
  searchId?: string,
): BuiltEvent<'library_add'> {
  return event('library_add', payload, searchId);
}

export function buildWrongAlbum(
  payload?: EventPayload,
  searchId?: string,
): BuiltEvent<'wrong_album'> {
  return event('wrong_album', payload, searchId);
}

export function buildSearchFailed(
  payload?: EventPayload,
  searchId?: string,
): BuiltEvent<'search_failed'> {
  return event('search_failed', payload, searchId);
}

export function buildSearchDegraded(
  payload?: EventPayload,
  searchId?: string,
): BuiltEvent<'search_degraded'> {
  return event('search_degraded', payload, searchId);
}

export function buildClientError(payload?: EventPayload): BuiltEvent<'client_error'> {
  return event('client_error', payload);
}

export function buildScreenView(payload?: EventPayload): BuiltEvent<'screen_view'> {
  return event('screen_view', payload);
}

export function buildPlayStart(payload?: EventPayload): BuiltEvent<'play_start'> {
  return event('play_start', payload);
}
