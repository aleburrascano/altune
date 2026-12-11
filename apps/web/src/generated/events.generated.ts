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
  'signin_submitted',
  'session_established',
  'oauth_started',
  'oauth_returned',
  'oauth_finished',
  'signup_submitted',
  'signup_result',
  'mail_request_sent',
  'mail_handoff_reported',
  'recover_submitted',
  'check_email_notice_shown',
  'auth_link_opened',
  'link_outcome_shown',
  'password_submitted',
  'password_updated',
  'others_revoke_finished',
  'app_opened',
  'session_resolved',
  'refresh_started',
  'refresh_done',
  'refresh_failed',
  'session_state',
  'signout_confirmed',
  'signed_out_screen_shown',
  'signout_finished',
  'process_started',
  'app_usable',
  'first_frame',
  'app_foregrounded',
  'app_backgrounded',
  'nav_tapped',
  'screen_content_visible',
  'tap_received',
  'next_frame_painted',
  'page_loaded',
  'page_hidden',
  'hang_began',
  'hang_ended',
  'animation_sampled',
  'session_started',
  'session_ended',
  'user_day_ended',
  'play_requested',
  'audio_audible',
  'track_ended',
  'track_left',
  'queue_restored',
  'clear_history_confirmed',
  'history_clear_finished',
  'search_history_read',
  'backfill_tapped',
  'backfill_finished',
  'remove_downloads_confirmed',
  'remove_result_shown',
  'track_save_requested',
  'track_playable',
  'acquire_finished',
  'retry_tapped',
  'download_bar_shows_track_name',
  'server_state_changed',
  'status_shown',
  'grade_written',
  'version_checked',
  'length_measured',
  'wrong_song_window_closed',
  'source_format_written',
  'track_below_floor',
  'upgrade_stored',
  'library_opened',
  'library_first_page_shown',
  'list_end_near',
  'next_page_shown',
  'track_row_shown',
  'playlist_change_requested',
  'playlist_change_finished',
  'selection_action_confirmed',
  'selection_action_finished',
  'change_acknowledged',
  'change_visible',
  'delete_acknowledged',
  'library_reconciled',
  'change_requested',
  'change_outcome_known',
  'list_shown',
  'playlist_or_group_shown',
  'group_tracks_read',
  'group_opened',
  'group_session_ended',
  'idle_minute_counted',
  'save_requested',
  'save_ready',
  'save_finished',
  'save_state_shown',
  'saved_list_shown',
  'saved_verified',
  'storage_shown',
  'remove_requested',
  'remove_finished',
  'search_submitted',
  'suggest_requested',
  'suggestions_shown',
  'suggestion_picked',
  'result_picked',
  'search_ended',
  'correction_resolved',
  'scrolled_to_end_of_page',
  'result_tapped',
  'detail_shown',
  'detail_settled',
  'detail_left',
  'discover_opened',
  'discover_shown',
  'discover_left',
  'add_tapped',
  'row_shows_added',
  'track_created_response',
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
  signin_submitted: 'operational',
  session_established: 'operational',
  oauth_started: 'operational',
  oauth_returned: 'operational',
  oauth_finished: 'operational',
  signup_submitted: 'operational',
  signup_result: 'operational',
  mail_request_sent: 'operational',
  mail_handoff_reported: 'operational',
  recover_submitted: 'operational',
  check_email_notice_shown: 'operational',
  auth_link_opened: 'operational',
  link_outcome_shown: 'operational',
  password_submitted: 'operational',
  password_updated: 'operational',
  others_revoke_finished: 'operational',
  app_opened: 'operational',
  session_resolved: 'operational',
  refresh_started: 'operational',
  refresh_done: 'operational',
  refresh_failed: 'operational',
  session_state: 'operational',
  signout_confirmed: 'operational',
  signed_out_screen_shown: 'operational',
  signout_finished: 'operational',
  process_started: 'operational',
  app_usable: 'operational',
  first_frame: 'operational',
  app_foregrounded: 'operational',
  app_backgrounded: 'operational',
  nav_tapped: 'operational',
  screen_content_visible: 'operational',
  tap_received: 'operational',
  next_frame_painted: 'operational',
  page_loaded: 'operational',
  page_hidden: 'operational',
  hang_began: 'operational',
  hang_ended: 'operational',
  animation_sampled: 'operational',
  session_started: 'operational',
  session_ended: 'operational',
  user_day_ended: 'operational',
  play_requested: 'operational',
  audio_audible: 'operational',
  track_ended: 'operational',
  track_left: 'operational',
  queue_restored: 'operational',
  clear_history_confirmed: 'operational',
  history_clear_finished: 'operational',
  search_history_read: 'operational',
  backfill_tapped: 'operational',
  backfill_finished: 'operational',
  remove_downloads_confirmed: 'operational',
  remove_result_shown: 'operational',
  track_save_requested: 'operational',
  track_playable: 'operational',
  acquire_finished: 'operational',
  retry_tapped: 'operational',
  download_bar_shows_track_name: 'operational',
  server_state_changed: 'operational',
  status_shown: 'operational',
  grade_written: 'operational',
  version_checked: 'operational',
  length_measured: 'operational',
  wrong_song_window_closed: 'operational',
  source_format_written: 'operational',
  track_below_floor: 'operational',
  upgrade_stored: 'operational',
  library_opened: 'operational',
  library_first_page_shown: 'operational',
  list_end_near: 'operational',
  next_page_shown: 'operational',
  track_row_shown: 'operational',
  playlist_change_requested: 'operational',
  playlist_change_finished: 'operational',
  selection_action_confirmed: 'operational',
  selection_action_finished: 'operational',
  change_acknowledged: 'operational',
  change_visible: 'operational',
  delete_acknowledged: 'operational',
  library_reconciled: 'operational',
  change_requested: 'operational',
  change_outcome_known: 'operational',
  list_shown: 'operational',
  playlist_or_group_shown: 'operational',
  group_tracks_read: 'operational',
  group_opened: 'operational',
  group_session_ended: 'operational',
  idle_minute_counted: 'operational',
  save_requested: 'operational',
  save_ready: 'operational',
  save_finished: 'operational',
  save_state_shown: 'operational',
  saved_list_shown: 'operational',
  saved_verified: 'operational',
  storage_shown: 'operational',
  remove_requested: 'operational',
  remove_finished: 'operational',
  search_submitted: 'discovery',
  suggest_requested: 'discovery',
  suggestions_shown: 'discovery',
  suggestion_picked: 'discovery',
  result_picked: 'discovery',
  search_ended: 'discovery',
  correction_resolved: 'discovery',
  scrolled_to_end_of_page: 'discovery',
  result_tapped: 'discovery',
  detail_shown: 'discovery',
  detail_settled: 'discovery',
  detail_left: 'discovery',
  discover_opened: 'discovery',
  discover_shown: 'discovery',
  discover_left: 'discovery',
  add_tapped: 'discovery',
  row_shows_added: 'discovery',
  track_created_response: 'discovery',
};

export function channelOf(type: ClientEventType): EventChannel {
  return EVENT_CHANNEL[type];
}

const SCREEN_NAMES = [
  'home',
  'search',
  'track',
  'album',
  'artist',
  'artist_unreleased',
  'library',
  'library_album',
  'library_artist',
  'library_playlist',
  'library_featuring',
  'settings',
  'not_found',
  'reset_password',
] as const;
export type ScreenName = (typeof SCREEN_NAMES)[number];

const SCREEN_ROUTE: Readonly<Record<ScreenName, string>> = {
  home: '/',
  search: '/search',
  track: '/track/:provider/:externalId',
  album: '/album/:provider/:externalId',
  artist: '/artist/:provider/:externalId',
  artist_unreleased: '/artist/:provider/:externalId/unreleased',
  library: '/library',
  library_album: '/library/albums/:identityKey',
  library_artist: '/library/artists/:identityKey',
  library_playlist: '/library/playlists/:playlistId',
  library_featuring: '/library/featuring',
  settings: '/settings',
  not_found: '*',
  reset_password: '/reset-password',
};

export function routeOfScreen(screen: ScreenName): string {
  return SCREEN_ROUTE[screen];
}

export const SCREEN_ROUTE_PATTERNS: readonly string[] = [
  '/',
  '/search',
  '/track/:provider/:externalId',
  '/album/:provider/:externalId',
  '/artist/:provider/:externalId',
  '/artist/:provider/:externalId/unreleased',
  '/library',
  '/library/albums/:identityKey',
  '/library/artists/:identityKey',
  '/library/playlists/:playlistId',
  '/library/featuring',
  '/settings',
  '/reset-password',
];

export const WEB_SCREEN_ROUTES: readonly string[] = [
  '/',
  '/search',
  '/track/:provider/:externalId',
  '/album/:provider/:externalId',
  '/artist/:provider/:externalId',
  '/artist/:provider/:externalId/unreleased',
  '/library',
  '/library/albums/:identityKey',
  '/library/artists/:identityKey',
  '/library/playlists/:playlistId',
  '/library/featuring',
  '/settings',
  '*',
  '/sign-in',
  '/sign-up',
  '/forgot-password',
  '/reset-password',
  '/auth/callback',
  '/auth/confirm',
  '/auth/recovery',
];

export function screenOfRoute(pattern: string): ScreenName | undefined {
  return SCREEN_NAMES.find((screen) => SCREEN_ROUTE[screen] === pattern);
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
