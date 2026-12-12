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
  'page_hidden',
  'foreground_hour_counted',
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
  'wrong_track_window_closed',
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
  'library_reconciled',
  'change_requested',
  'change_outcome_known',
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
  'action_performed',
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
  page_hidden: 'operational',
  foreground_hour_counted: 'operational',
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
  wrong_track_window_closed: 'operational',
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
  library_reconciled: 'operational',
  change_requested: 'operational',
  change_outcome_known: 'operational',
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
  action_performed: 'operational',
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
  'player',
  'queue',
  'player_options',
  'not_found',
  'sign_in',
  'sign_up',
  'forgot_password',
  'reset_password',
  'auth_callback',
  'auth_confirm',
  'auth_recovery',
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
  player: '/player',
  queue: '/player/queue',
  player_options: '/player/options',
  not_found: '*',
  sign_in: '/sign-in',
  sign_up: '/sign-up',
  forgot_password: '/forgot-password',
  reset_password: '/reset-password',
  auth_callback: '/auth/callback',
  auth_confirm: '/auth/confirm',
  auth_recovery: '/auth/recovery',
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
  '/player',
  '/player/queue',
  '/player/options',
  '/sign-in',
  '/sign-up',
  '/forgot-password',
  '/reset-password',
  '/auth/callback',
  '/auth/confirm',
  '/auth/recovery',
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
  '/player',
  '/player/queue',
  '/player/options',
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

declare const ID_KIND: unique symbol;
export type Id<K extends IdKind> = string & { readonly [ID_KIND]: K };
export type IdKind =
  | 'app_version'
  | 'correlation_id'
  | 'external_id'
  | 'os_version'
  | 'provider'
  | 'provider_status'
  | 'route'
  | 'surface'
  | 'track_id';
const ID_MAX_LENGTH: Readonly<Record<IdKind, number>> = {
  app_version: 64,
  correlation_id: 64,
  external_id: 128,
  os_version: 32,
  provider: 32,
  provider_status: 32,
  route: 128,
  surface: 32,
  track_id: 64,
};
const ID_PATTERN = /^[A-Za-z0-9_.:~/()[\]*-]+$/;

function isValidId(kind: IdKind, value: string): boolean {
  return (value === '' || ID_PATTERN.test(value)) && value.length <= ID_MAX_LENGTH[kind];
}

export function idOf<K extends IdKind>(kind: K, value: string): Id<K> {
  if (!isValidId(kind, value)) {
    throw new RangeError(`not a valid ${kind}`);
  }
  return value as Id<K>;
}

export function optionalId<K extends IdKind>(
  kind: K,
  value: string | null | undefined,
): Id<K> | null {
  if (value === null || value === undefined || !isValidId(kind, value)) return null;
  return value as Id<K>;
}

export type ActionName =
  | 'acquisition.list.close'
  | 'acquisition.list.open'
  | 'acquisition.track.retry'
  | 'album-detail.list.retry'
  | 'album-detail.load.retry'
  | 'album-detail.tracks.play-all'
  | 'album-detail.tracks.save-all'
  | 'app-shell.boundary.retry'
  | 'app-shell.not-found.go-home'
  | 'app-shell.password-notice.dismiss'
  | 'app-shell.session.retry'
  | 'app-shell.tab.select'
  | 'artist-detail.list.retry'
  | 'artist-detail.load.retry'
  | 'artist-detail.unreleased.open'
  | 'artist-detail.wrong-album.report'
  | 'artist-unreleased.check-again'
  | 'artist-unreleased.list.retry'
  | 'artist-unreleased.load.retry'
  | 'artist-unreleased.version.play'
  | 'artist-unreleased.version.save'
  | 'artist-unreleased.versions.close'
  | 'artist-unreleased.versions.open'
  | 'auth-links.failure.leave'
  | 'discover.favorite.toggle'
  | 'discover.filter.select'
  | 'discover.library.retry'
  | 'discover.more.load'
  | 'discover.original.search'
  | 'discover.query.clear'
  | 'discover.query.submit'
  | 'discover.recent-clear.open'
  | 'discover.recent.clear'
  | 'discover.recent.pick'
  | 'discover.recent.retry'
  | 'discover.result.add'
  | 'discover.result.play'
  | 'discover.result.retry'
  | 'discover.retry'
  | 'discover.see-all.open'
  | 'discover.suggestion.pick'
  | 'featuring.back'
  | 'featuring.explore'
  | 'featuring.load.retry'
  | 'library-browse.albums.retry'
  | 'library-browse.artists.retry'
  | 'library-browse.filter.select'
  | 'library-browse.more.load'
  | 'library-browse.play-all'
  | 'library-browse.playlists.retry'
  | 'library-browse.query.clear'
  | 'library-browse.query.submit'
  | 'library-browse.shuffle'
  | 'library-browse.track-delete.cancel'
  | 'library-browse.track-delete.open'
  | 'library-browse.track-number.cancel'
  | 'library-browse.track-number.save'
  | 'library-browse.track-number.set'
  | 'library-browse.track.delete'
  | 'library-browse.track.offline'
  | 'library-browse.track.play'
  | 'library-browse.track.queue'
  | 'library-browse.track.reacquire'
  | 'library-browse.track.retry'
  | 'library-browse.track.tap'
  | 'library-browse.tracks.retry'
  | 'library-selection.begin'
  | 'library-selection.cancel'
  | 'library-selection.delete.cancel'
  | 'library-selection.delete.confirm'
  | 'library-selection.delete.open'
  | 'library-selection.offline.apply'
  | 'library-selection.playlist.add'
  | 'library-selection.queue'
  | 'library-selection.select-all'
  | 'offline-downloads.alert.dismiss'
  | 'offline-downloads.remove-all.confirm'
  | 'offline-downloads.remove-all.open'
  | 'offline-downloads.track.remove'
  | 'offline-saves.save'
  | 'password-recovery.expired-link.leave'
  | 'password-recovery.password.submit'
  | 'password-recovery.request.submit'
  | 'password-recovery.sign-in.open'
  | 'player-ui.lyrics.back'
  | 'player-ui.lyrics.open'
  | 'player-ui.lyrics.retry'
  | 'player-ui.lyrics.seek-line'
  | 'player-ui.options.open'
  | 'player-ui.playback.retry'
  | 'player-ui.player.close'
  | 'player-ui.player.open'
  | 'player-ui.queue.open'
  | 'player-ui.repeat.cycle'
  | 'player-ui.seek.back'
  | 'player-ui.seek.forward'
  | 'player-ui.seek.set'
  | 'player-ui.shuffle.toggle'
  | 'player-ui.transport.next'
  | 'player-ui.transport.previous'
  | 'player-ui.transport.toggle'
  | 'playlists.add-tracks.cancel'
  | 'playlists.add-tracks.open'
  | 'playlists.add-tracks.retry'
  | 'playlists.create'
  | 'playlists.delete'
  | 'playlists.delete.cancel'
  | 'playlists.delete.open'
  | 'playlists.load.retry'
  | 'playlists.name.cancel'
  | 'playlists.new.open'
  | 'playlists.offline.apply'
  | 'playlists.picker.cancel'
  | 'playlists.picker.open'
  | 'playlists.picker.retry'
  | 'playlists.rename'
  | 'playlists.rename.open'
  | 'playlists.track-remove.cancel'
  | 'playlists.track-remove.open'
  | 'playlists.track.add'
  | 'playlists.track.remove'
  | 'playlists.track.reorder'
  | 'queue.clear'
  | 'queue.clear-all'
  | 'queue.item.earlier'
  | 'queue.item.later'
  | 'queue.item.play'
  | 'queue.item.remove'
  | 'queue.sheet.close'
  | 'rate-sleep-volume.rate.set'
  | 'rate-sleep-volume.sheet.close'
  | 'rate-sleep-volume.sleep.set'
  | 'rate-sleep-volume.volume.set'
  | 'settings.backfill.run'
  | 'settings.clear-history.cancel'
  | 'settings.clear-history.confirm'
  | 'settings.clear-history.open'
  | 'settings.history.clear'
  | 'settings.sign-out.cancel'
  | 'settings.sign-out.open'
  | 'settings.sign-out.tap'
  | 'settings.theme.pick'
  | 'sign-in.forgot-password.open'
  | 'sign-in.form.submit'
  | 'sign-in.google.start'
  | 'sign-in.password.reveal'
  | 'sign-in.sign-up.open'
  | 'sign-up.form.submit'
  | 'sign-up.google.start'
  | 'sign-up.notice.leave'
  | 'sign-up.sign-in.open'
  | 'track-detail.featuring.open'
  | 'track-detail.list.retry'
  | 'track-detail.load.retry'
  | 'track-detail.result.open'
  | 'track-detail.track.play';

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
export function enumOf<T extends string>(
  values: readonly T[],
  value: string | null | undefined,
): T | null {
  return values.find((candidate) => candidate === value) ?? null;
}
function payloadOf(fields: object): EventPayload | undefined {
  const entries = Object.entries(fields).filter(([, value]) => value !== undefined);
  return entries.length === 0 ? undefined : Object.fromEntries(entries);
}
function event<T extends ClientEventType>(
  type: T,
  fields: object,
  searchId?: string,
  correlationId?: string,
): Branded<T> {
  const payload = payloadOf(fields);
  return {
    type,
    ...(searchId === undefined ? null : { search_id: searchId }),
    ...(correlationId === undefined ? null : { correlation_id: correlationId }),
    ...(payload === undefined ? null : { payload }),
  } as Branded<T>;
}
export interface JourneyEnv {
  readonly nowMs: () => number;
  readonly newCorrelationId: () => string;
}
export class Journey<S extends ClientEventType> {
  readonly start: S;
  readonly correlationId: string;
  readonly #env: JourneyEnv;
  readonly #startedAtMs: number;
  #ended = false;
  readonly #steps = new Map<string, number>();
  constructor(
    start: S,
    env: JourneyEnv,
    correlationId: string = env.newCorrelationId(),
    startedAtMs: number = env.nowMs(),
  ) {
    this.start = start;
    this.correlationId = correlationId;
    this.#env = env;
    this.#startedAtMs = startedAtMs;
  }
  fork(): Journey<S> {
    return new Journey(this.start, this.#env, this.correlationId, this.#startedAtMs);
  }
  finish(): number | undefined {
    if (this.#ended) return undefined;
    this.#ended = true;
    return Math.max(0, Math.round(this.#env.nowMs() - this.#startedAtMs));
  }
  timed<R>(step: JourneyStep<S>, run: () => Promise<R>): Promise<R>;
  timed<R>(step: JourneyStep<S>, run: () => R): R;
  timed(step: JourneyStep<S>, run: () => unknown): unknown {
    const startedAtMs = this.#env.nowMs();
    const record = (): void => {
      this.#steps.set(step, Math.max(0, Math.round(this.#env.nowMs() - startedAtMs)));
    };
    try {
      const outcome = run();
      if (outcome instanceof Promise) return outcome.finally(record);
      record();
      return outcome;
    } catch (error) {
      record();
      throw error;
    }
  }
  stepsOf(limits: Readonly<Record<string, number>>, named: object): Record<string, number> {
    const found: Record<string, number> = {};
    for (const [step, maximum] of Object.entries(limits)) {
      const ms = this.#steps.get(step);
      if (ms !== undefined && Reflect.get(named, step) === undefined)
        found[step] = Math.min(ms, maximum);
    }
    return found;
  }
}
export interface StartedJourney<S extends ClientEventType> {
  readonly journey: Journey<S>;
  readonly event: BuiltEvent<S>;
}
interface JourneySteps {
  readonly add_tapped: 'tap_to_state_ms';
  readonly app_backgrounded:
    | 'cached_library_read_ms'
    | 'first_content_ms'
    | 'first_frame_ms'
    | 'fonts_and_assets_ms'
    | 'process_to_js_ready_ms'
    | 'repaint_ms'
    | 'session_read_from_storage_ms'
    | 'session_read_ms'
    | 'stale_data_refetch_ms'
    | 'token_check_ms';
  readonly app_foregrounded:
    | 'cached_library_read_ms'
    | 'first_content_ms'
    | 'first_frame_ms'
    | 'fonts_and_assets_ms'
    | 'process_to_js_ready_ms'
    | 'repaint_ms'
    | 'session_read_from_storage_ms'
    | 'session_read_ms'
    | 'stale_data_refetch_ms'
    | 'token_check_ms';
  readonly app_opened:
    | 'age_ms'
    | 'fetch_saved_queue_ms'
    | 'file_check_ms'
    | 'index_load_ms'
    | 'load_tracks_ms'
    | 'persist_session_ms'
    | 'position_ms'
    | 'read_stored_session_ms'
    | 'refresh_request_ms'
    | 'render_ms'
    | 'seek_to_position_ms'
    | 'token_still_fresh_ms';
  readonly audio_audible: 'stall_ms';
  readonly auth_link_opened:
    | 'parse_link_ms'
    | 'persist_session_ms'
    | 'route_ms'
    | 'verify_request_ms';
  readonly backfill_tapped: 'repaint_ms';
  readonly change_acknowledged: 'event_push_to_other_device_ms' | 'refetch_ms' | 'render_ms';
  readonly change_requested: 'known_outcome_ms';
  readonly clear_history_confirmed: 'local_cache_clear_ms' | 'repaint_ms';
  readonly discover_opened: 'render_ms';
  readonly discover_shown: 'viewed_ms';
  readonly library_opened: 'cache_read_ms' | 'fetch_first_page_ms' | 'map_and_render_ms';
  readonly list_end_near: 'append_and_render_ms' | 'fetch_page_ms' | 'render_ms';
  readonly mail_request_sent: 'queue_wait_ms' | 'smtp_accept_ms' | 'smtp_connect_ms';
  readonly nav_tapped:
    | 'background_refetch_ms'
    | 'data_ready_ms'
    | 'first_paint_ms'
    | 'route_change_ms'
    | 'tap_to_highlight_ms';
  readonly oauth_returned:
    | 'code_exchange_request_ms'
    | 'parse_link_ms'
    | 'parse_redirect_ms'
    | 'persist_session_ms'
    | 'route_ms'
    | 'route_to_library_ms'
    | 'token_request_ms'
    | 'update_request_ms'
    | 'validate_form_ms'
    | 'verify_request_ms';
  readonly password_submitted:
    | 'code_exchange_request_ms'
    | 'parse_link_ms'
    | 'parse_redirect_ms'
    | 'persist_session_ms'
    | 'route_ms'
    | 'route_to_library_ms'
    | 'token_request_ms'
    | 'update_request_ms'
    | 'validate_form_ms'
    | 'verify_request_ms';
  readonly play_requested:
    | 'decode_to_audible_ms'
    | 'file_open_ms'
    | 'first_byte_to_audible_ms'
    | 'index_lookup_ms'
    | 'tap_to_request_ms';
  readonly playlist_change_requested: 'response_to_shown_ms' | 'tap_to_request_ms';
  readonly process_started:
    | 'cached_library_read_ms'
    | 'first_content_ms'
    | 'first_frame_ms'
    | 'first_render_ms'
    | 'fonts_and_assets_ms'
    | 'process_to_js_ready_ms'
    | 'repaint_ms'
    | 'session_read_from_storage_ms'
    | 'session_read_ms'
    | 'stale_data_refetch_ms'
    | 'system_setup_ms'
    | 'token_check_ms';
  readonly recover_submitted: 'recover_request_ms' | 'validate_form_ms';
  readonly refresh_started: 'persist_session_ms' | 'refresh_request_ms';
  readonly remove_downloads_confirmed:
    | 'remove_offline_files_ms'
    | 'repaint_ms'
    | 'update_usage_stats_ms';
  readonly remove_requested: 'run_ms';
  readonly result_tapped:
    | 'artwork_ms'
    | 'content_fetch_ms'
    | 'enrichment_fetch_ms'
    | 'handoff_render_ms';
  readonly results_shown: 'refined_ms';
  readonly retry_tapped: 'progress_gap_ms' | 'queue_wait_ms' | 'settled_ms';
  readonly save_requested:
    | 'bytes_transfer_ms'
    | 'queue_wait_ms'
    | 'resolve_signed_url_ms'
    | 'state_shown_ms'
    | 'wait_between_attempts_ms'
    | 'write_and_verify_ms';
  readonly scrolled_to_end_of_page: 'append_and_render_ms' | 'fetch_page_ms' | 'render_ms';
  readonly search_submitted: 'provider_wait_ms' | 'render_ms' | 'tap_to_request_ms';
  readonly selection_action_confirmed: 'run_ms';
  readonly signin_submitted:
    | 'code_exchange_request_ms'
    | 'parse_link_ms'
    | 'parse_redirect_ms'
    | 'persist_session_ms'
    | 'route_ms'
    | 'route_to_library_ms'
    | 'token_request_ms'
    | 'update_request_ms'
    | 'validate_form_ms'
    | 'verify_request_ms';
  readonly signout_confirmed: 'clear_local_data_ms' | 'route_to_sign_in_ms';
  readonly signup_submitted: 'mail_handoff_ms' | 'signup_request_ms' | 'validate_form_ms';
  readonly storage_shown: 'age_ms';
  readonly suggest_requested: 'debounce_wait_ms' | 'render_ms';
  readonly tap_received:
    | 'handler_time_ms'
    | 'input_delay_ms'
    | 'next_paint_ms'
    | 'presentation_delay_ms';
  readonly track_below_floor: 'better_ms';
  readonly track_ended:
    | 'decode_to_audible_ms'
    | 'file_open_ms'
    | 'first_byte_to_audible_ms'
    | 'index_lookup_ms'
    | 'tap_to_request_ms';
  readonly track_save_requested:
    | 'download_ms'
    | 'first_progress_ms'
    | 'progress_gap_ms'
    | 'queue_wait_ms'
    | 'response_to_bar_ms'
    | 'response_to_row_shown_ms'
    | 'search_ms'
    | 'select_ms'
    | 'settled_ms'
    | 'store_ms'
    | 'tag_ms'
    | 'tap_to_optimistic_row_ms'
    | 'tap_to_request_ms'
    | 'update_track_ms'
    | 'verify_ms';
}
export type JourneyStep<S extends ClientEventType> = S extends keyof JourneySteps
  ? JourneySteps[S]
  : never;

export type SessionRequirement = 'required' | 'none' | 'either';

const SESSION: Readonly<Partial<Record<ClientEventType, SessionRequirement>>> = {
  signin_submitted: 'none',
  oauth_started: 'none',
  oauth_returned: 'none',
  oauth_finished: 'none',
  signup_submitted: 'none',
  signup_result: 'none',
  mail_request_sent: 'none',
  mail_handoff_reported: 'none',
  recover_submitted: 'none',
  check_email_notice_shown: 'none',
  auth_link_opened: 'none',
  link_outcome_shown: 'none',
  password_submitted: 'none',
  app_opened: 'either',
  session_resolved: 'either',
  signed_out_screen_shown: 'none',
  process_started: 'either',
  app_usable: 'either',
  first_frame: 'either',
};

const SESSION_NONE_WHEN: Readonly<
  Partial<Record<ClientEventType, { readonly field: string; readonly values: readonly string[] }>>
> = {
  failure_shown: { field: 'area', values: ['signin', 'signup', 'recover', 'link'] },
  screen_view: {
    field: 'screen',
    values: [
      'sign_in',
      'sign_up',
      'forgot_password',
      'check_email',
      'link_failure',
      'auth_callback',
      'auth_confirm',
      'auth_recovery',
    ],
  },
};

export function sessionOf(built: ClientEvent): SessionRequirement {
  const noneWhen = SESSION_NONE_WHEN[built.type];
  const value = noneWhen === undefined ? undefined : built.payload?.[noneWhen.field];
  if (noneWhen !== undefined && typeof value === 'string' && noneWhen.values.includes(value))
    return 'none';
  return SESSION[built.type] ?? 'required';
}

export const RESULTS_SHOWN_ERROR_CODE = [
  'timeout',
  'rate_limited',
  'circuit_open',
  'other',
] as const;
type ResultsShownErrorCode = (typeof RESULTS_SHOWN_ERROR_CODE)[number];
export const RESULTS_SHOWN_RESULTS_ROW_CONFIDENCE = ['low', 'medium', 'high'] as const;
type ResultsShownResultsRowConfidence = (typeof RESULTS_SHOWN_RESULTS_ROW_CONFIDENCE)[number];
type ResultsShownResultsRow = Readonly<{
  result_signature?: string | null | undefined;
  position?: number | null | undefined;
  provider?: Id<'provider'> | null | undefined;
  confidence?: ResultsShownResultsRowConfidence | null | undefined;
}>;
type ResultsShownProvidersRow = Readonly<{
  provider?: Id<'provider'> | null | undefined;
  provider_status?: Id<'provider_status'> | null | undefined;
}>;
export type ResultsShownFields = Readonly<{
  results?: readonly ResultsShownResultsRow[] | null | undefined;
  tap_to_request_ms?: number | null | undefined;
  server_first_byte_ms?: number | null | undefined;
  provider_wait_ms?: number | null | undefined;
  render_ms?: number | null | undefined;
  failed?: boolean | null | undefined;
  error_code?: ResultsShownErrorCode | null | undefined;
  partial?: boolean | null | undefined;
  zero_results?: boolean | null | undefined;
  result_count?: number | null | undefined;
  corrected?: boolean | null | undefined;
  requests?: number | null | undefined;
  suggest_requests_per_query?: number | null | undefined;
  pages_loaded?: number | null | undefined;
  provider_calls?: number | null | undefined;
  cache_hit?: boolean | null | undefined;
  circuit_open_skips?: number | null | undefined;
  providers?: readonly ResultsShownProvidersRow[] | null | undefined;
}>;
type ResultsShownStart = 'search_submitted';
const RESULTS_SHOWN_ELAPSED_MAX_MS = 86400000;
const RESULTS_SHOWN_STEP_LIMITS_MS = {
  tap_to_request_ms: 86400000,
  provider_wait_ms: 86400000,
  render_ms: 86400000,
} as const;
export function endResultsShown(
  journey: Journey<ResultsShownStart>,
  fields: ResultsShownFields = {},
  searchId?: string,
): BuiltEvent<'results_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'results_shown',
    {
      ...fields,
      ...journey.stepsOf(RESULTS_SHOWN_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, RESULTS_SHOWN_ELAPSED_MAX_MS),
    },
    searchId,
    journey.correlationId,
  );
}
export function beginResultsShown(
  env: JourneyEnv,
  fields: ResultsShownFields = {},
  searchId?: string,
): StartedJourney<'results_shown'> {
  const journey = new Journey('results_shown', env);
  return { journey, event: event('results_shown', fields, searchId, journey.correlationId) };
}
export function continueResultsShown(
  journey: Journey<ResultsShownStart>,
  env: JourneyEnv,
  fields: ResultsShownFields = {},
  searchId?: string,
): StartedJourney<'results_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  const next = new Journey('results_shown', env, journey.correlationId);
  return {
    journey: next,
    event: event(
      'results_shown',
      {
        ...fields,
        ...journey.stepsOf(RESULTS_SHOWN_STEP_LIMITS_MS, fields),
        elapsed_ms: Math.min(elapsedMs, RESULTS_SHOWN_ELAPSED_MAX_MS),
      },
      searchId,
      next.correlationId,
    ),
  };
}

export const RESULT_CLICKED_KIND = [
  'track',
  'album',
  'artist',
  'playlist',
  'unknown',
  'other',
] as const;
type ResultClickedKind = (typeof RESULT_CLICKED_KIND)[number];
export const RESULT_CLICKED_CONFIDENCE = ['low', 'medium', 'high'] as const;
type ResultClickedConfidence = (typeof RESULT_CLICKED_CONFIDENCE)[number];
export type ResultClickedFields = Readonly<{
  kind?: ResultClickedKind | null | undefined;
  confidence?: ResultClickedConfidence | null | undefined;
  provider?: Id<'provider'> | null | undefined;
  external_id?: Id<'external_id'> | null | undefined;
  result_signature?: string | null | undefined;
  position?: number | null | undefined;
}>;
export function buildResultClicked(
  fields: ResultClickedFields = {},
  searchId?: string,
): BuiltEvent<'result_clicked'> {
  return event('result_clicked', fields, searchId);
}

export const PLAY_SOURCE_KIND = ['library', 'preview'] as const;
type PlaySourceKind = (typeof PLAY_SOURCE_KIND)[number];
export type PlayFields = Readonly<{
  source_kind?: PlaySourceKind | null | undefined;
  track_id?: Id<'track_id'> | null | undefined;
  surface?: Id<'surface'> | null | undefined;
  result_signature?: string | null | undefined;
  dwell_ms?: number | null | undefined;
}>;
export function buildPlay(fields: PlayFields = {}, searchId?: string): BuiltEvent<'play'> {
  return event('play', fields, searchId);
}

export const SKIP_SOURCE_KIND = ['library', 'preview'] as const;
type SkipSourceKind = (typeof SKIP_SOURCE_KIND)[number];
export type SkipFields = Readonly<{
  source_kind?: SkipSourceKind | null | undefined;
  track_id?: Id<'track_id'> | null | undefined;
  surface?: Id<'surface'> | null | undefined;
  result_signature?: string | null | undefined;
  dwell_ms?: number | null | undefined;
}>;
export function buildSkip(fields: SkipFields = {}, searchId?: string): BuiltEvent<'skip'> {
  return event('skip', fields, searchId);
}

export const COMPLETED_SOURCE_KIND = ['library', 'preview'] as const;
type CompletedSourceKind = (typeof COMPLETED_SOURCE_KIND)[number];
export type CompletedFields = Readonly<{
  source_kind?: CompletedSourceKind | null | undefined;
  track_id?: Id<'track_id'> | null | undefined;
  surface?: Id<'surface'> | null | undefined;
  result_signature?: string | null | undefined;
  dwell_ms?: number | null | undefined;
}>;
export function buildCompleted(
  fields: CompletedFields = {},
  searchId?: string,
): BuiltEvent<'completed'> {
  return event('completed', fields, searchId);
}

export type LibraryAddFields = Readonly<{
  provider?: Id<'provider'> | null | undefined;
  external_id?: Id<'external_id'> | null | undefined;
  result_signature?: string | null | undefined;
  year?: number | null | undefined;
}>;
export function buildLibraryAdd(
  fields: LibraryAddFields = {},
  searchId?: string,
): BuiltEvent<'library_add'> {
  return event('library_add', fields, searchId);
}

export const WRONG_ALBUM_KIND = [
  'track',
  'album',
  'artist',
  'playlist',
  'unknown',
  'other',
] as const;
type WrongAlbumKind = (typeof WRONG_ALBUM_KIND)[number];
export type WrongAlbumFields = Readonly<{
  kind?: WrongAlbumKind | null | undefined;
  provider?: Id<'provider'> | null | undefined;
  external_id?: Id<'external_id'> | null | undefined;
  result_signature?: string | null | undefined;
}>;
export function buildWrongAlbum(
  fields: WrongAlbumFields = {},
  searchId?: string,
): BuiltEvent<'wrong_album'> {
  return event('wrong_album', fields, searchId);
}

export const SEARCH_FAILED_SOURCE = [
  'search',
  'unreleased_search',
  'suggest',
  'history',
  'record_history',
  'clear_history',
] as const;
type SearchFailedSource = (typeof SEARCH_FAILED_SOURCE)[number];
export type SearchFailedFields = Readonly<{
  source?: SearchFailedSource | null | undefined;
  status?: number | null | undefined;
}>;
export function buildSearchFailed(
  fields: SearchFailedFields = {},
  searchId?: string,
): BuiltEvent<'search_failed'> {
  return event('search_failed', fields, searchId);
}

type SearchDegradedDegradedProvidersRow = Readonly<{
  provider?: Id<'provider'> | null | undefined;
  status?: Id<'provider_status'> | null | undefined;
}>;
export type SearchDegradedFields = Readonly<{
  result_count?: number | null | undefined;
  degraded_providers?: readonly SearchDegradedDegradedProvidersRow[] | null | undefined;
}>;
export function buildSearchDegraded(
  fields: SearchDegradedFields = {},
  searchId?: string,
): BuiltEvent<'search_degraded'> {
  return event('search_degraded', fields, searchId);
}

export const CLIENT_ERROR_SOURCE = [
  'uncaught',
  'unhandled_rejection',
  'boundary',
  'query',
  'mutation',
  'playback',
] as const;
type ClientErrorSource = (typeof CLIENT_ERROR_SOURCE)[number];
export type ClientErrorFields = Readonly<{
  source?: ClientErrorSource | null | undefined;
  message?: string | null | undefined;
  stack?: string | null | undefined;
  app_version?: Id<'app_version'> | null | undefined;
  suppressed_repeats?: number | null | undefined;
  correlation_id?: Id<'correlation_id'> | null | undefined;
}>;
export function buildClientError(fields: ClientErrorFields = {}): BuiltEvent<'client_error'> {
  return event('client_error', fields, undefined);
}

export const FAILURE_SHOWN_AREA = [
  'signin',
  'signup',
  'recover',
  'link',
  'download',
  'library',
  'settings',
] as const;
type FailureShownArea = (typeof FAILURE_SHOWN_AREA)[number];
export const FAILURE_SHOWN_CAUSE = [
  'invalid_credentials',
  'network',
  'rate_limited',
  'server',
  'locked_out',
  'other',
] as const;
type FailureShownCause = (typeof FAILURE_SHOWN_CAUSE)[number];
export type FailureShownFields = Readonly<{
  area?: FailureShownArea | null | undefined;
  cause?: FailureShownCause | null | undefined;
  reason_matches_cause?: boolean | null | undefined;
}>;
export function buildFailureShown(fields: FailureShownFields = {}): BuiltEvent<'failure_shown'> {
  return event('failure_shown', fields, undefined);
}

export const SCREEN_VIEW_SCREEN = [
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
  'player',
  'queue',
  'player_options',
  'not_found',
  'sign_in',
  'sign_up',
  'forgot_password',
  'reset_password',
  'check_email',
  'link_failure',
  'link_failure_in_session',
  'reset_link_expired',
  'auth_callback',
  'auth_confirm',
  'auth_recovery',
] as const;
type ScreenViewScreen = (typeof SCREEN_VIEW_SCREEN)[number];
export type ScreenViewFields = Readonly<{
  route?: Id<'route'> | null | undefined;
  screen?: ScreenViewScreen | null | undefined;
}>;
export function buildScreenView(fields: ScreenViewFields = {}): BuiltEvent<'screen_view'> {
  return event('screen_view', fields, undefined);
}

export const PLAY_START_OUTCOME = ['playing', 'never_started'] as const;
type PlayStartOutcome = (typeof PLAY_START_OUTCOME)[number];
export const PLAY_START_TRIGGER = ['play', 'queue', 'resume', 'remote'] as const;
type PlayStartTrigger = (typeof PLAY_START_TRIGGER)[number];
export type PlayStartFields = Readonly<{
  outcome?: PlayStartOutcome | null | undefined;
  trigger?: PlayStartTrigger | null | undefined;
  cold?: boolean | null | undefined;
  route?: Id<'route'> | null | undefined;
  start_ms?: number | null | undefined;
  urls_ms?: number | null | undefined;
  ready_ms?: number | null | undefined;
  progress_ms?: number | null | undefined;
  acquire_ms?: number | null | undefined;
  since_launch_ms?: number | null | undefined;
  prefetched?: boolean | null | undefined;
  local?: boolean | null | undefined;
  cache_hit?: boolean | null | undefined;
  url_prefetched?: boolean | null | undefined;
  acquired?: boolean | null | undefined;
  first_play_since_launch?: boolean | null | undefined;
  session_restoring?: boolean | null | undefined;
  setup_needed?: boolean | null | undefined;
}>;
export function buildPlayStart(fields: PlayStartFields = {}): BuiltEvent<'play_start'> {
  return event('play_start', fields, undefined);
}

export function beginSigninSubmitted(env: JourneyEnv): StartedJourney<'signin_submitted'> {
  const journey = new Journey('signin_submitted', env);
  return { journey, event: event('signin_submitted', {}, undefined, journey.correlationId) };
}

export type SessionEstablishedFields = Readonly<{
  validate_form_ms?: number | null | undefined;
  token_request_ms?: number | null | undefined;
  server_check_password_ms?: number | null | undefined;
  persist_session_ms?: number | null | undefined;
  route_to_library_ms?: number | null | undefined;
  parse_redirect_ms?: number | null | undefined;
  code_exchange_request_ms?: number | null | undefined;
  server_exchange_ms?: number | null | undefined;
  update_request_ms?: number | null | undefined;
  server_set_password_ms?: number | null | undefined;
  parse_link_ms?: number | null | undefined;
  verify_request_ms?: number | null | undefined;
  server_verify_ms?: number | null | undefined;
  route_ms?: number | null | undefined;
}>;
type SessionEstablishedStart = 'oauth_returned' | 'password_submitted' | 'signin_submitted';
const SESSION_ESTABLISHED_ELAPSED_MAX_MS = 86400000;
const SESSION_ESTABLISHED_STEP_LIMITS_MS = {
  validate_form_ms: 86400000,
  token_request_ms: 86400000,
  persist_session_ms: 86400000,
  route_to_library_ms: 86400000,
  parse_redirect_ms: 86400000,
  code_exchange_request_ms: 86400000,
  update_request_ms: 86400000,
  parse_link_ms: 86400000,
  verify_request_ms: 86400000,
  route_ms: 86400000,
} as const;
export function endSessionEstablished(
  journey: Journey<SessionEstablishedStart>,
  fields: SessionEstablishedFields = {},
): BuiltEvent<'session_established'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'session_established',
    {
      ...fields,
      ...journey.stepsOf(SESSION_ESTABLISHED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, SESSION_ESTABLISHED_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginOauthStarted(env: JourneyEnv): StartedJourney<'oauth_started'> {
  const journey = new Journey('oauth_started', env);
  return { journey, event: event('oauth_started', {}, undefined, journey.correlationId) };
}

export function beginOauthReturned(env: JourneyEnv): StartedJourney<'oauth_returned'> {
  const journey = new Journey('oauth_returned', env);
  return { journey, event: event('oauth_returned', {}, undefined, journey.correlationId) };
}

export const OAUTH_FINISHED_FAILURE_CAUSE = [
  'browser_unavailable',
  'redirect_lost',
  'code_refused',
  'exchange_failed',
] as const;
type OauthFinishedFailureCause = (typeof OAUTH_FINISHED_FAILURE_CAUSE)[number];
export type OauthFinishedFields = Readonly<{
  signed_in?: boolean | null | undefined;
  cancelled?: boolean | null | undefined;
  failure_cause?: OauthFinishedFailureCause | null | undefined;
}>;
type OauthFinishedStart = 'oauth_started';
const OAUTH_FINISHED_ELAPSED_MAX_MS = 86400000;
export function endOauthFinished(
  journey: Journey<OauthFinishedStart>,
  fields: OauthFinishedFields = {},
): BuiltEvent<'oauth_finished'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'oauth_finished',
    { ...fields, elapsed_ms: Math.min(elapsedMs, OAUTH_FINISHED_ELAPSED_MAX_MS) },
    undefined,
    journey.correlationId,
  );
}

export function beginSignupSubmitted(env: JourneyEnv): StartedJourney<'signup_submitted'> {
  const journey = new Journey('signup_submitted', env);
  return { journey, event: event('signup_submitted', {}, undefined, journey.correlationId) };
}

export type SignupResultFields = Readonly<{
  validate_form_ms?: number | null | undefined;
  signup_request_ms?: number | null | undefined;
  server_create_user_ms?: number | null | undefined;
  mail_handoff_ms?: number | null | undefined;
}>;
type SignupResultStart = 'signup_submitted';
const SIGNUP_RESULT_ELAPSED_MAX_MS = 86400000;
const SIGNUP_RESULT_STEP_LIMITS_MS = {
  validate_form_ms: 86400000,
  signup_request_ms: 86400000,
  mail_handoff_ms: 86400000,
} as const;
export function endSignupResult(
  journey: Journey<SignupResultStart>,
  fields: SignupResultFields = {},
): BuiltEvent<'signup_result'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'signup_result',
    {
      ...fields,
      ...journey.stepsOf(SIGNUP_RESULT_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, SIGNUP_RESULT_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginMailRequestSent(env: JourneyEnv): StartedJourney<'mail_request_sent'> {
  const journey = new Journey('mail_request_sent', env);
  return { journey, event: event('mail_request_sent', {}, undefined, journey.correlationId) };
}

export type MailHandoffReportedFields = Readonly<{
  accepted?: boolean | null | undefined;
  queue_wait_ms?: number | null | undefined;
  smtp_connect_ms?: number | null | undefined;
  smtp_accept_ms?: number | null | undefined;
}>;
type MailHandoffReportedStart = 'mail_request_sent';
const MAIL_HANDOFF_REPORTED_ELAPSED_MAX_MS = 86400000;
const MAIL_HANDOFF_REPORTED_STEP_LIMITS_MS = {
  queue_wait_ms: 86400000,
  smtp_connect_ms: 86400000,
  smtp_accept_ms: 86400000,
} as const;
export function endMailHandoffReported(
  journey: Journey<MailHandoffReportedStart>,
  fields: MailHandoffReportedFields = {},
): BuiltEvent<'mail_handoff_reported'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'mail_handoff_reported',
    {
      ...fields,
      ...journey.stepsOf(MAIL_HANDOFF_REPORTED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, MAIL_HANDOFF_REPORTED_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginRecoverSubmitted(env: JourneyEnv): StartedJourney<'recover_submitted'> {
  const journey = new Journey('recover_submitted', env);
  return { journey, event: event('recover_submitted', {}, undefined, journey.correlationId) };
}

export type CheckEmailNoticeShownFields = Readonly<{
  validate_form_ms?: number | null | undefined;
  recover_request_ms?: number | null | undefined;
  server_answer_ms?: number | null | undefined;
}>;
type CheckEmailNoticeShownStart = 'recover_submitted';
const CHECK_EMAIL_NOTICE_SHOWN_ELAPSED_MAX_MS = 86400000;
const CHECK_EMAIL_NOTICE_SHOWN_STEP_LIMITS_MS = {
  validate_form_ms: 86400000,
  recover_request_ms: 86400000,
} as const;
export function endCheckEmailNoticeShown(
  journey: Journey<CheckEmailNoticeShownStart>,
  fields: CheckEmailNoticeShownFields = {},
): BuiltEvent<'check_email_notice_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'check_email_notice_shown',
    {
      ...fields,
      ...journey.stepsOf(CHECK_EMAIL_NOTICE_SHOWN_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, CHECK_EMAIL_NOTICE_SHOWN_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginAuthLinkOpened(env: JourneyEnv): StartedJourney<'auth_link_opened'> {
  const journey = new Journey('auth_link_opened', env);
  return { journey, event: event('auth_link_opened', {}, undefined, journey.correlationId) };
}

export const LINK_OUTCOME_SHOWN_OUTCOME = ['signed_in', 'reset_form', 'failed'] as const;
type LinkOutcomeShownOutcome = (typeof LINK_OUTCOME_SHOWN_OUTCOME)[number];
export type LinkOutcomeShownFields = Readonly<{
  outcome?: LinkOutcomeShownOutcome | null | undefined;
  signed_in_after?: boolean | null | undefined;
  failure_shown?: boolean | null | undefined;
  parse_link_ms?: number | null | undefined;
  verify_request_ms?: number | null | undefined;
  server_verify_ms?: number | null | undefined;
  persist_session_ms?: number | null | undefined;
  route_ms?: number | null | undefined;
}>;
type LinkOutcomeShownStart = 'auth_link_opened';
const LINK_OUTCOME_SHOWN_ELAPSED_MAX_MS = 86400000;
const LINK_OUTCOME_SHOWN_STEP_LIMITS_MS = {
  parse_link_ms: 86400000,
  verify_request_ms: 86400000,
  persist_session_ms: 86400000,
  route_ms: 86400000,
} as const;
export function endLinkOutcomeShown(
  journey: Journey<LinkOutcomeShownStart>,
  fields: LinkOutcomeShownFields = {},
): BuiltEvent<'link_outcome_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'link_outcome_shown',
    {
      ...fields,
      ...journey.stepsOf(LINK_OUTCOME_SHOWN_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, LINK_OUTCOME_SHOWN_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginPasswordSubmitted(env: JourneyEnv): StartedJourney<'password_submitted'> {
  const journey = new Journey('password_submitted', env);
  return { journey, event: event('password_submitted', {}, undefined, journey.correlationId) };
}

export function beginPasswordUpdated(env: JourneyEnv): StartedJourney<'password_updated'> {
  const journey = new Journey('password_updated', env);
  return { journey, event: event('password_updated', {}, undefined, journey.correlationId) };
}

export type OthersRevokeFinishedFields = Readonly<{
  others_revoked?: boolean | null | undefined;
}>;
type OthersRevokeFinishedStart = 'password_updated';
export function endOthersRevokeFinished(
  journey: Journey<OthersRevokeFinishedStart>,
  fields: OthersRevokeFinishedFields = {},
): BuiltEvent<'others_revoke_finished'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event('others_revoke_finished', fields, undefined, journey.correlationId);
}

export const APP_OPENED_CHANGE_EVENT = [
  'app_update',
  'os_update',
  'device_restart',
  'low_storage_cleanup',
] as const;
type AppOpenedChangeEvent = (typeof APP_OPENED_CHANGE_EVENT)[number];
export type AppOpenedFields = Readonly<{
  after_change?: boolean | null | undefined;
  change_event?: AppOpenedChangeEvent | null | undefined;
}>;
export function beginAppOpened(
  env: JourneyEnv,
  fields: AppOpenedFields = {},
): StartedJourney<'app_opened'> {
  const journey = new Journey('app_opened', env);
  return { journey, event: event('app_opened', fields, undefined, journey.correlationId) };
}

export type SessionResolvedFields = Readonly<{
  signed_in?: boolean | null | undefined;
  read_stored_session_ms?: number | null | undefined;
  token_still_fresh_ms?: number | null | undefined;
  refresh_request_ms?: number | null | undefined;
  persist_session_ms?: number | null | undefined;
}>;
type SessionResolvedStart = 'app_opened';
const SESSION_RESOLVED_ELAPSED_MAX_MS = 86400000;
const SESSION_RESOLVED_STEP_LIMITS_MS = {
  read_stored_session_ms: 86400000,
  token_still_fresh_ms: 86400000,
  refresh_request_ms: 86400000,
  persist_session_ms: 86400000,
} as const;
export function endSessionResolved(
  journey: Journey<SessionResolvedStart>,
  fields: SessionResolvedFields = {},
): BuiltEvent<'session_resolved'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'session_resolved',
    {
      ...fields,
      ...journey.stepsOf(SESSION_RESOLVED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, SESSION_RESOLVED_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginRefreshStarted(env: JourneyEnv): StartedJourney<'refresh_started'> {
  const journey = new Journey('refresh_started', env);
  return { journey, event: event('refresh_started', {}, undefined, journey.correlationId) };
}

export const REFRESH_DONE_TRIGGER = ['timer', 'resume', 'unauthorized'] as const;
type RefreshDoneTrigger = (typeof REFRESH_DONE_TRIGGER)[number];
export type RefreshDoneFields = Readonly<{
  refresh_request_ms?: number | null | undefined;
  server_rotate_token_ms?: number | null | undefined;
  persist_session_ms?: number | null | undefined;
  refreshes_per_hour?: number | null | undefined;
  trigger?: RefreshDoneTrigger | null | undefined;
}>;
type RefreshDoneStart = 'refresh_started';
const REFRESH_DONE_ELAPSED_MAX_MS = 86400000;
const REFRESH_DONE_STEP_LIMITS_MS = {
  refresh_request_ms: 86400000,
  persist_session_ms: 86400000,
} as const;
export function endRefreshDone(
  journey: Journey<RefreshDoneStart>,
  fields: RefreshDoneFields = {},
): BuiltEvent<'refresh_done'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'refresh_done',
    {
      ...fields,
      ...journey.stepsOf(REFRESH_DONE_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, REFRESH_DONE_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export type RefreshFailedFields = Readonly<{
  transient_failure?: boolean | null | undefined;
}>;
export function beginRefreshFailed(
  env: JourneyEnv,
  fields: RefreshFailedFields = {},
): StartedJourney<'refresh_failed'> {
  const journey = new Journey('refresh_failed', env);
  return { journey, event: event('refresh_failed', fields, undefined, journey.correlationId) };
}

export type SessionStateFields = Readonly<{
  session_kept?: boolean | null | undefined;
}>;
type SessionStateStart = 'refresh_failed';
export function endSessionState(
  journey: Journey<SessionStateStart>,
  fields: SessionStateFields = {},
): BuiltEvent<'session_state'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event('session_state', fields, undefined, journey.correlationId);
}

export function beginSignoutConfirmed(env: JourneyEnv): StartedJourney<'signout_confirmed'> {
  const journey = new Journey('signout_confirmed', env);
  return { journey, event: event('signout_confirmed', {}, undefined, journey.correlationId) };
}

export type SignedOutScreenShownFields = Readonly<{
  server_logout_ms?: number | null | undefined;
  clear_local_data_ms?: number | null | undefined;
  route_to_sign_in_ms?: number | null | undefined;
}>;
type SignedOutScreenShownStart = 'signout_confirmed';
const SIGNED_OUT_SCREEN_SHOWN_ELAPSED_MAX_MS = 86400000;
const SIGNED_OUT_SCREEN_SHOWN_STEP_LIMITS_MS = {
  clear_local_data_ms: 86400000,
  route_to_sign_in_ms: 86400000,
} as const;
export function endSignedOutScreenShown(
  journey: Journey<SignedOutScreenShownStart>,
  fields: SignedOutScreenShownFields = {},
): BuiltEvent<'signed_out_screen_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'signed_out_screen_shown',
    {
      ...fields,
      ...journey.stepsOf(SIGNED_OUT_SCREEN_SHOWN_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, SIGNED_OUT_SCREEN_SHOWN_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export type SignoutFinishedFields = Readonly<{
  signed_out?: boolean | null | undefined;
}>;
type SignoutFinishedStart = 'signout_confirmed';
export function endSignoutFinished(
  journey: Journey<SignoutFinishedStart>,
  fields: SignoutFinishedFields = {},
): BuiltEvent<'signout_finished'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event('signout_finished', fields, undefined, journey.correlationId);
}

export type ProcessStartedFields = Readonly<{
  offline?: boolean | null | undefined;
  first_launch_of_update?: boolean | null | undefined;
}>;
export function beginProcessStarted(
  env: JourneyEnv,
  fields: ProcessStartedFields = {},
): StartedJourney<'process_started'> {
  const journey = new Journey('process_started', env);
  return { journey, event: event('process_started', fields, undefined, journey.correlationId) };
}

export type AppUsableFields = Readonly<{
  usable?: boolean | null | undefined;
  ota_failed?: boolean | null | undefined;
  same_screen?: boolean | null | undefined;
  process_to_js_ready_ms?: number | null | undefined;
  fonts_and_assets_ms?: number | null | undefined;
  session_read_ms?: number | null | undefined;
  session_read_from_storage_ms?: number | null | undefined;
  cached_library_read_ms?: number | null | undefined;
  first_frame_ms?: number | null | undefined;
  first_content_ms?: number | null | undefined;
  token_check_ms?: number | null | undefined;
  stale_data_refetch_ms?: number | null | undefined;
  repaint_ms?: number | null | undefined;
}>;
type AppUsableStart = 'app_backgrounded' | 'app_foregrounded' | 'process_started';
const APP_USABLE_ELAPSED_MAX_MS = 86400000;
const APP_USABLE_STEP_LIMITS_MS = {
  process_to_js_ready_ms: 86400000,
  fonts_and_assets_ms: 86400000,
  session_read_ms: 86400000,
  session_read_from_storage_ms: 86400000,
  cached_library_read_ms: 86400000,
  first_frame_ms: 86400000,
  first_content_ms: 86400000,
  token_check_ms: 86400000,
  stale_data_refetch_ms: 86400000,
  repaint_ms: 86400000,
} as const;
export function endAppUsable(
  journey: Journey<AppUsableStart>,
  fields: AppUsableFields = {},
): BuiltEvent<'app_usable'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'app_usable',
    {
      ...fields,
      ...journey.stepsOf(APP_USABLE_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, APP_USABLE_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export type FirstFrameFields = Readonly<{
  first_frame_ms?: number | null | undefined;
  system_setup_ms?: number | null | undefined;
  process_to_js_ready_ms?: number | null | undefined;
  first_render_ms?: number | null | undefined;
}>;
type FirstFrameStart = 'process_started';
const FIRST_FRAME_ELAPSED_MAX_MS = 86400000;
const FIRST_FRAME_STEP_LIMITS_MS = {
  first_frame_ms: 86400000,
  system_setup_ms: 86400000,
  process_to_js_ready_ms: 86400000,
  first_render_ms: 86400000,
} as const;
export function endFirstFrame(
  journey: Journey<FirstFrameStart>,
  fields: FirstFrameFields = {},
): BuiltEvent<'first_frame'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'first_frame',
    {
      ...fields,
      ...journey.stepsOf(FIRST_FRAME_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, FIRST_FRAME_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginAppForegrounded(env: JourneyEnv): StartedJourney<'app_foregrounded'> {
  const journey = new Journey('app_foregrounded', env);
  return { journey, event: event('app_foregrounded', {}, undefined, journey.correlationId) };
}

export function beginAppBackgrounded(env: JourneyEnv): StartedJourney<'app_backgrounded'> {
  const journey = new Journey('app_backgrounded', env);
  return { journey, event: event('app_backgrounded', {}, undefined, journey.correlationId) };
}

export type NavTappedFields = Readonly<{
  revisit?: boolean | null | undefined;
}>;
export function beginNavTapped(
  env: JourneyEnv,
  fields: NavTappedFields = {},
): StartedJourney<'nav_tapped'> {
  const journey = new Journey('nav_tapped', env);
  return { journey, event: event('nav_tapped', fields, undefined, journey.correlationId) };
}

export type ScreenContentVisibleFields = Readonly<{
  tap_to_highlight_ms?: number | null | undefined;
  route_change_ms?: number | null | undefined;
  first_paint_ms?: number | null | undefined;
  data_ready_ms?: number | null | undefined;
  cache_hit?: boolean | null | undefined;
  scroll_restored?: boolean | null | undefined;
  background_refetch_ms?: number | null | undefined;
  duplicate_requests?: number | null | undefined;
  duplicate_route?: Id<'route'> | null | undefined;
}>;
type ScreenContentVisibleStart = 'nav_tapped';
const SCREEN_CONTENT_VISIBLE_ELAPSED_MAX_MS = 86400000;
const SCREEN_CONTENT_VISIBLE_STEP_LIMITS_MS = {
  tap_to_highlight_ms: 86400000,
  route_change_ms: 86400000,
  first_paint_ms: 86400000,
  data_ready_ms: 86400000,
  background_refetch_ms: 86400000,
} as const;
export function endScreenContentVisible(
  journey: Journey<ScreenContentVisibleStart>,
  fields: ScreenContentVisibleFields = {},
): BuiltEvent<'screen_content_visible'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'screen_content_visible',
    {
      ...fields,
      ...journey.stepsOf(SCREEN_CONTENT_VISIBLE_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, SCREEN_CONTENT_VISIBLE_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginTapReceived(env: JourneyEnv): StartedJourney<'tap_received'> {
  const journey = new Journey('tap_received', env);
  return { journey, event: event('tap_received', {}, undefined, journey.correlationId) };
}

export type NextFramePaintedFields = Readonly<{
  next_paint_ms?: number | null | undefined;
  input_delay_ms?: number | null | undefined;
  handler_time_ms?: number | null | undefined;
  presentation_delay_ms?: number | null | undefined;
}>;
export function buildNextFramePainted(
  fields: NextFramePaintedFields = {},
): BuiltEvent<'next_frame_painted'> {
  return event('next_frame_painted', fields, undefined);
}
type NextFramePaintedStart = 'tap_received';
const NEXT_FRAME_PAINTED_ELAPSED_MAX_MS = 86400000;
const NEXT_FRAME_PAINTED_STEP_LIMITS_MS = {
  next_paint_ms: 86400000,
  input_delay_ms: 86400000,
  handler_time_ms: 86400000,
  presentation_delay_ms: 86400000,
} as const;
export function endNextFramePainted(
  journey: Journey<NextFramePaintedStart>,
  fields: NextFramePaintedFields = {},
): BuiltEvent<'next_frame_painted'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'next_frame_painted',
    {
      ...fields,
      ...journey.stepsOf(NEXT_FRAME_PAINTED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, NEXT_FRAME_PAINTED_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export type PageHiddenFields = Readonly<{
  elapsed_ms?: number | null | undefined;
  interacted?: boolean | null | undefined;
  inp_ms?: number | null | undefined;
  input_delay_ms?: number | null | undefined;
  processing_duration_ms?: number | null | undefined;
  presentation_delay_ms?: number | null | undefined;
  long_animation_frame_script_ms?: number | null | undefined;
}>;
export function buildPageHidden(fields: PageHiddenFields = {}): BuiltEvent<'page_hidden'> {
  return event('page_hidden', fields, undefined);
}

export type ForegroundHourCountedFields = Readonly<{
  max_hang_ms?: number | null | undefined;
}>;
export function buildForegroundHourCounted(
  fields: ForegroundHourCountedFields = {},
): BuiltEvent<'foreground_hour_counted'> {
  return event('foreground_hour_counted', fields, undefined);
}

export type AnimationSampledFields = Readonly<{
  hitch_ms_per_second?: number | null | undefined;
  commit_hitch_ms?: number | null | undefined;
  render_hitch_ms?: number | null | undefined;
  route?: Id<'route'> | null | undefined;
}>;
export function buildAnimationSampled(
  fields: AnimationSampledFields = {},
): BuiltEvent<'animation_sampled'> {
  return event('animation_sampled', fields, undefined);
}

export function beginSessionStarted(env: JourneyEnv): StartedJourney<'session_started'> {
  const journey = new Journey('session_started', env);
  return { journey, event: event('session_started', {}, undefined, journey.correlationId) };
}

export const SESSION_ENDED_CRASH_KIND = ['native', 'js_fatal', 'error_boundary', 'oom'] as const;
type SessionEndedCrashKind = (typeof SESSION_ENDED_CRASH_KIND)[number];
export type SessionEndedFields = Readonly<{
  crashed?: boolean | null | undefined;
  crash_kind?: SessionEndedCrashKind | null | undefined;
}>;
type SessionEndedStart = 'session_started';
export function endSessionEnded(
  journey: Journey<SessionEndedStart>,
  fields: SessionEndedFields = {},
): BuiltEvent<'session_ended'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event('session_ended', fields, undefined, journey.correlationId);
}

export const USER_DAY_ENDED_CRASH_KIND = ['native', 'js_fatal', 'error_boundary', 'oom'] as const;
type UserDayEndedCrashKind = (typeof USER_DAY_ENDED_CRASH_KIND)[number];
export type UserDayEndedFields = Readonly<{
  crashed?: boolean | null | undefined;
  crash_kind?: UserDayEndedCrashKind | null | undefined;
}>;
export function buildUserDayEnded(fields: UserDayEndedFields = {}): BuiltEvent<'user_day_ended'> {
  return event('user_day_ended', fields, undefined);
}

export type PlayRequestedFields = Readonly<{
  saved_offline?: boolean | null | undefined;
  online?: boolean | null | undefined;
}>;
export function beginPlayRequested(
  env: JourneyEnv,
  fields: PlayRequestedFields = {},
): StartedJourney<'play_requested'> {
  const journey = new Journey('play_requested', env);
  return { journey, event: event('play_requested', fields, undefined, journey.correlationId) };
}

export type AudioAudibleFields = Readonly<{
  tap_to_request_ms?: number | null | undefined;
  server_first_byte_ms?: number | null | undefined;
  first_byte_to_audible_ms?: number | null | undefined;
  next_was_prefetched?: boolean | null | undefined;
  index_lookup_ms?: number | null | undefined;
  file_open_ms?: number | null | undefined;
  decode_to_audible_ms?: number | null | undefined;
  version_current?: boolean | null | undefined;
  wrong_track_reported?: boolean | null | undefined;
  version_matched?: boolean | null | undefined;
  redownloaded_on_mismatch?: boolean | null | undefined;
  played_stale?: boolean | null | undefined;
  saved_offline?: boolean | null | undefined;
  online?: boolean | null | undefined;
}>;
type AudioAudibleStart = 'play_requested' | 'track_ended';
const AUDIO_AUDIBLE_ELAPSED_MAX_MS = 86400000;
const AUDIO_AUDIBLE_STEP_LIMITS_MS = {
  tap_to_request_ms: 86400000,
  first_byte_to_audible_ms: 86400000,
  index_lookup_ms: 86400000,
  file_open_ms: 86400000,
  decode_to_audible_ms: 86400000,
} as const;
export function endAudioAudible(
  journey: Journey<AudioAudibleStart>,
  fields: AudioAudibleFields = {},
): BuiltEvent<'audio_audible'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'audio_audible',
    {
      ...fields,
      ...journey.stepsOf(AUDIO_AUDIBLE_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, AUDIO_AUDIBLE_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}
export function beginAudioAudible(
  env: JourneyEnv,
  fields: AudioAudibleFields = {},
): StartedJourney<'audio_audible'> {
  const journey = new Journey('audio_audible', env);
  return { journey, event: event('audio_audible', fields, undefined, journey.correlationId) };
}
export function continueAudioAudible(
  journey: Journey<AudioAudibleStart>,
  env: JourneyEnv,
  fields: AudioAudibleFields = {},
): StartedJourney<'audio_audible'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  const next = new Journey('audio_audible', env, journey.correlationId);
  return {
    journey: next,
    event: event(
      'audio_audible',
      {
        ...fields,
        ...journey.stepsOf(AUDIO_AUDIBLE_STEP_LIMITS_MS, fields),
        elapsed_ms: Math.min(elapsedMs, AUDIO_AUDIBLE_ELAPSED_MAX_MS),
      },
      undefined,
      next.correlationId,
    ),
  };
}

export function beginTrackEnded(env: JourneyEnv): StartedJourney<'track_ended'> {
  const journey = new Journey('track_ended', env);
  return { journey, event: event('track_ended', {}, undefined, journey.correlationId) };
}

export const TRACK_LEFT_STALL_CAUSE = [
  'network',
  'decode',
  'auth',
  'file_read',
  'interruption',
  'other',
] as const;
type TrackLeftStallCause = (typeof TRACK_LEFT_STALL_CAUSE)[number];
export type TrackLeftFields = Readonly<{
  no_error?: boolean | null | undefined;
  stall_ms?: number | null | undefined;
  stall_cause?: TrackLeftStallCause | null | undefined;
  completed?: boolean | null | undefined;
  bytes_ratio?: number | null | undefined;
  bytes_from_network?: number | null | undefined;
  bytes_from_cache?: number | null | undefined;
}>;
type TrackLeftStart = 'audio_audible';
const TRACK_LEFT_ELAPSED_MAX_MS = 86400000;
const TRACK_LEFT_STEP_LIMITS_MS = {
  stall_ms: 86400000,
} as const;
export function endTrackLeft(
  journey: Journey<TrackLeftStart>,
  fields: TrackLeftFields = {},
): BuiltEvent<'track_left'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'track_left',
    {
      ...fields,
      ...journey.stepsOf(TRACK_LEFT_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, TRACK_LEFT_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export type QueueRestoredFields = Readonly<{
  same_track?: boolean | null | undefined;
  position_ms?: number | null | undefined;
  fetch_saved_queue_ms?: number | null | undefined;
  load_tracks_ms?: number | null | undefined;
  seek_to_position_ms?: number | null | undefined;
}>;
type QueueRestoredStart = 'app_opened';
const QUEUE_RESTORED_ELAPSED_MAX_MS = 86400000;
const QUEUE_RESTORED_STEP_LIMITS_MS = {
  position_ms: 86400000,
  fetch_saved_queue_ms: 86400000,
  load_tracks_ms: 86400000,
  seek_to_position_ms: 86400000,
} as const;
export function endQueueRestored(
  journey: Journey<QueueRestoredStart>,
  fields: QueueRestoredFields = {},
): BuiltEvent<'queue_restored'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'queue_restored',
    {
      ...fields,
      ...journey.stepsOf(QUEUE_RESTORED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, QUEUE_RESTORED_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginClearHistoryConfirmed(
  env: JourneyEnv,
): StartedJourney<'clear_history_confirmed'> {
  const journey = new Journey('clear_history_confirmed', env);
  return { journey, event: event('clear_history_confirmed', {}, undefined, journey.correlationId) };
}

export const HISTORY_CLEAR_FINISHED_OUTCOME = ['cleared', 'failed'] as const;
type HistoryClearFinishedOutcome = (typeof HISTORY_CLEAR_FINISHED_OUTCOME)[number];
export const HISTORY_CLEAR_FINISHED_FAILURE_CAUSE = [
  'network',
  'server',
  'session_expired',
] as const;
type HistoryClearFinishedFailureCause = (typeof HISTORY_CLEAR_FINISHED_FAILURE_CAUSE)[number];
export type HistoryClearFinishedFields = Readonly<{
  outcome?: HistoryClearFinishedOutcome | null | undefined;
  failure_cause?: HistoryClearFinishedFailureCause | null | undefined;
  server_delete_ms?: number | null | undefined;
  local_cache_clear_ms?: number | null | undefined;
  repaint_ms?: number | null | undefined;
}>;
type HistoryClearFinishedStart = 'clear_history_confirmed';
const HISTORY_CLEAR_FINISHED_ELAPSED_MAX_MS = 86400000;
const HISTORY_CLEAR_FINISHED_STEP_LIMITS_MS = {
  local_cache_clear_ms: 86400000,
  repaint_ms: 86400000,
} as const;
export function endHistoryClearFinished(
  journey: Journey<HistoryClearFinishedStart>,
  fields: HistoryClearFinishedFields = {},
): BuiltEvent<'history_clear_finished'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'history_clear_finished',
    {
      ...fields,
      ...journey.stepsOf(HISTORY_CLEAR_FINISHED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, HISTORY_CLEAR_FINISHED_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export type SearchHistoryReadFields = Readonly<{
  reappeared?: number | null | undefined;
  after_clear?: boolean | null | undefined;
}>;
export function buildSearchHistoryRead(
  fields: SearchHistoryReadFields = {},
): BuiltEvent<'search_history_read'> {
  return event('search_history_read', fields, undefined);
}

export type BackfillTappedFields = Readonly<{
  rerun?: boolean | null | undefined;
}>;
export function beginBackfillTapped(
  env: JourneyEnv,
  fields: BackfillTappedFields = {},
): StartedJourney<'backfill_tapped'> {
  const journey = new Journey('backfill_tapped', env);
  return { journey, event: event('backfill_tapped', fields, undefined, journey.correlationId) };
}

export const BACKFILL_FINISHED_OUTCOME = ['done', 'failed'] as const;
type BackfillFinishedOutcome = (typeof BACKFILL_FINISHED_OUTCOME)[number];
export type BackfillFinishedFields = Readonly<{
  outcome?: BackfillFinishedOutcome | null | undefined;
  updated?: number | null | undefined;
  scanned?: number | null | undefined;
  candidates?: number | null | undefined;
  scanned_over_candidates?: number | null | undefined;
  server_scan_ms?: number | null | undefined;
  server_resolve_batch_ms?: number | null | undefined;
  repaint_ms?: number | null | undefined;
}>;
type BackfillFinishedStart = 'backfill_tapped';
const BACKFILL_FINISHED_ELAPSED_MAX_MS = 86400000;
const BACKFILL_FINISHED_STEP_LIMITS_MS = {
  repaint_ms: 86400000,
} as const;
export function endBackfillFinished(
  journey: Journey<BackfillFinishedStart>,
  fields: BackfillFinishedFields = {},
): BuiltEvent<'backfill_finished'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'backfill_finished',
    {
      ...fields,
      ...journey.stepsOf(BACKFILL_FINISHED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, BACKFILL_FINISHED_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginRemoveDownloadsConfirmed(
  env: JourneyEnv,
): StartedJourney<'remove_downloads_confirmed'> {
  const journey = new Journey('remove_downloads_confirmed', env);
  return {
    journey,
    event: event('remove_downloads_confirmed', {}, undefined, journey.correlationId),
  };
}

export type RemoveResultShownFields = Readonly<{
  result_matches_usage?: boolean | null | undefined;
  remove_offline_files_ms?: number | null | undefined;
  update_usage_stats_ms?: number | null | undefined;
  repaint_ms?: number | null | undefined;
}>;
type RemoveResultShownStart = 'remove_downloads_confirmed';
const REMOVE_RESULT_SHOWN_ELAPSED_MAX_MS = 86400000;
const REMOVE_RESULT_SHOWN_STEP_LIMITS_MS = {
  remove_offline_files_ms: 86400000,
  update_usage_stats_ms: 86400000,
  repaint_ms: 86400000,
} as const;
export function endRemoveResultShown(
  journey: Journey<RemoveResultShownStart>,
  fields: RemoveResultShownFields = {},
): BuiltEvent<'remove_result_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'remove_result_shown',
    {
      ...fields,
      ...journey.stepsOf(REMOVE_RESULT_SHOWN_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, REMOVE_RESULT_SHOWN_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginTrackSaveRequested(env: JourneyEnv): StartedJourney<'track_save_requested'> {
  const journey = new Journey('track_save_requested', env);
  return { journey, event: event('track_save_requested', {}, undefined, journey.correlationId) };
}

export type TrackPlayableFields = Readonly<{
  queue_wait_ms?: number | null | undefined;
  search_ms?: number | null | undefined;
  select_ms?: number | null | undefined;
  download_ms?: number | null | undefined;
  verify_ms?: number | null | undefined;
  tag_ms?: number | null | undefined;
  store_ms?: number | null | undefined;
  update_track_ms?: number | null | undefined;
}>;
type TrackPlayableStart = 'track_save_requested';
const TRACK_PLAYABLE_ELAPSED_MAX_MS = 86400000;
const TRACK_PLAYABLE_STEP_LIMITS_MS = {
  queue_wait_ms: 86400000,
  search_ms: 86400000,
  select_ms: 86400000,
  download_ms: 86400000,
  verify_ms: 86400000,
  tag_ms: 86400000,
  store_ms: 86400000,
  update_track_ms: 86400000,
} as const;
export function endTrackPlayable(
  journey: Journey<TrackPlayableStart>,
  fields: TrackPlayableFields = {},
): BuiltEvent<'track_playable'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'track_playable',
    {
      ...fields,
      ...journey.stepsOf(TRACK_PLAYABLE_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, TRACK_PLAYABLE_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}
export function beginTrackPlayable(
  env: JourneyEnv,
  fields: TrackPlayableFields = {},
): StartedJourney<'track_playable'> {
  const journey = new Journey('track_playable', env);
  return { journey, event: event('track_playable', fields, undefined, journey.correlationId) };
}
export function continueTrackPlayable(
  journey: Journey<TrackPlayableStart>,
  env: JourneyEnv,
  fields: TrackPlayableFields = {},
): StartedJourney<'track_playable'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  const next = new Journey('track_playable', env, journey.correlationId);
  return {
    journey: next,
    event: event(
      'track_playable',
      {
        ...fields,
        ...journey.stepsOf(TRACK_PLAYABLE_STEP_LIMITS_MS, fields),
        elapsed_ms: Math.min(elapsedMs, TRACK_PLAYABLE_ELAPSED_MAX_MS),
      },
      undefined,
      next.correlationId,
    ),
  };
}

export const ACQUIRE_FINISHED_FAILURE_REASON = [
  'no_source',
  'source_blocked',
  'rejected_all_candidates',
  'timeout',
  'store_error',
  'other',
] as const;
type AcquireFinishedFailureReason = (typeof ACQUIRE_FINISHED_FAILURE_REASON)[number];
export const ACQUIRE_FINISHED_STAGE_WHEN_STUCK = [
  'queue_wait',
  'search',
  'select',
  'download',
  'verify',
  'tag',
  'store',
  'update_track',
] as const;
type AcquireFinishedStageWhenStuck = (typeof ACQUIRE_FINISHED_STAGE_WHEN_STUCK)[number];
export type AcquireFinishedFields = Readonly<{
  playable?: boolean | null | undefined;
  failed?: boolean | null | undefined;
  failure_reason?: AcquireFinishedFailureReason | null | undefined;
  tries?: number | null | undefined;
  settled_ms?: number | null | undefined;
  stage_when_stuck?: AcquireFinishedStageWhenStuck | null | undefined;
  long_wait?: boolean | null | undefined;
  progress_gap_ms?: number | null | undefined;
  percent_present?: boolean | null | undefined;
  interrupt_offered?: boolean | null | undefined;
  failure_shown?: boolean | null | undefined;
  retry_offered?: boolean | null | undefined;
  sources_tried?: number | null | undefined;
  candidates_rejected?: number | null | undefined;
  bytes_downloaded?: number | null | undefined;
  bytes_stored?: number | null | undefined;
  sources_downloaded?: number | null | undefined;
  jobs_per_track?: number | null | undefined;
  duplicate_requests_deduped?: number | null | undefined;
  retries_automatic?: number | null | undefined;
  queue_wait_ms?: number | null | undefined;
  concurrent_jobs?: number | null | undefined;
  stage_changes?: number | null | undefined;
}>;
type AcquireFinishedStart = 'retry_tapped' | 'track_save_requested';
const ACQUIRE_FINISHED_ELAPSED_MAX_MS = 86400000;
const ACQUIRE_FINISHED_STEP_LIMITS_MS = {
  settled_ms: 86400000,
  progress_gap_ms: 86400000,
  queue_wait_ms: 86400000,
} as const;
export function endAcquireFinished(
  journey: Journey<AcquireFinishedStart>,
  fields: AcquireFinishedFields = {},
): BuiltEvent<'acquire_finished'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'acquire_finished',
    {
      ...fields,
      ...journey.stepsOf(ACQUIRE_FINISHED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, ACQUIRE_FINISHED_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export const RETRY_TAPPED_ENTRY_POINT = [
  'library_row',
  'detail',
  'album_row',
  'artist_row',
  'playlist',
  'featuring',
] as const;
type RetryTappedEntryPoint = (typeof RETRY_TAPPED_ENTRY_POINT)[number];
export const RETRY_TAPPED_REASON_BEFORE = [
  'no_source',
  'source_blocked',
  'rejected_all_candidates',
  'timeout',
  'store_error',
  'other',
] as const;
type RetryTappedReasonBefore = (typeof RETRY_TAPPED_REASON_BEFORE)[number];
export type RetryTappedFields = Readonly<{
  entry_point?: RetryTappedEntryPoint | null | undefined;
  reason_before?: RetryTappedReasonBefore | null | undefined;
}>;
export function beginRetryTapped(
  env: JourneyEnv,
  fields: RetryTappedFields = {},
): StartedJourney<'retry_tapped'> {
  const journey = new Journey('retry_tapped', env);
  return { journey, event: event('retry_tapped', fields, undefined, journey.correlationId) };
}

export type DownloadBarShowsTrackNameFields = Readonly<{
  first_progress_ms?: number | null | undefined;
  tap_to_optimistic_row_ms?: number | null | undefined;
  response_to_bar_ms?: number | null | undefined;
}>;
type DownloadBarShowsTrackNameStart = 'track_save_requested';
const DOWNLOAD_BAR_SHOWS_TRACK_NAME_ELAPSED_MAX_MS = 86400000;
const DOWNLOAD_BAR_SHOWS_TRACK_NAME_STEP_LIMITS_MS = {
  first_progress_ms: 86400000,
  tap_to_optimistic_row_ms: 86400000,
  response_to_bar_ms: 86400000,
} as const;
export function endDownloadBarShowsTrackName(
  journey: Journey<DownloadBarShowsTrackNameStart>,
  fields: DownloadBarShowsTrackNameFields = {},
): BuiltEvent<'download_bar_shows_track_name'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'download_bar_shows_track_name',
    {
      ...fields,
      ...journey.stepsOf(DOWNLOAD_BAR_SHOWS_TRACK_NAME_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, DOWNLOAD_BAR_SHOWS_TRACK_NAME_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export const SERVER_STATE_CHANGED_SOURCE = ['sse', 'poll', 'response'] as const;
type ServerStateChangedSource = (typeof SERVER_STATE_CHANGED_SOURCE)[number];
export type ServerStateChangedFields = Readonly<{
  source?: ServerStateChangedSource | null | undefined;
  lag_ms?: number | null | undefined;
}>;
export function beginServerStateChanged(
  env: JourneyEnv,
  fields: ServerStateChangedFields = {},
): StartedJourney<'server_state_changed'> {
  const journey = new Journey('server_state_changed', env);
  return {
    journey,
    event: event('server_state_changed', fields, undefined, journey.correlationId),
  };
}

export type StatusShownFields = Readonly<{
  shown_matches_server?: boolean | null | undefined;
}>;
type StatusShownStart = 'server_state_changed';
const STATUS_SHOWN_ELAPSED_MAX_MS = 86400000;
export function endStatusShown(
  journey: Journey<StatusShownStart>,
  fields: StatusShownFields = {},
): BuiltEvent<'status_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'status_shown',
    { ...fields, elapsed_ms: Math.min(elapsedMs, STATUS_SHOWN_ELAPSED_MAX_MS) },
    undefined,
    journey.correlationId,
  );
}

export const GRADE_WRITTEN_GRADE = ['A', 'B', 'C', 'D', 'F'] as const;
type GradeWrittenGrade = (typeof GRADE_WRITTEN_GRADE)[number];
export const GRADE_WRITTEN_FINGERPRINT_RESULT = ['match', 'mismatch', 'unknown'] as const;
type GradeWrittenFingerprintResult = (typeof GRADE_WRITTEN_FINGERPRINT_RESULT)[number];
export const GRADE_WRITTEN_SOURCE_KIND = ['official_art_track', 'upload', 'other'] as const;
type GradeWrittenSourceKind = (typeof GRADE_WRITTEN_SOURCE_KIND)[number];
export type GradeWrittenFields = Readonly<{
  grade?: GradeWrittenGrade | null | undefined;
  fingerprint_result?: GradeWrittenFingerprintResult | null | undefined;
  source_kind?: GradeWrittenSourceKind | null | undefined;
  measured_seconds?: number | null | undefined;
  target_seconds?: number | null | undefined;
  verified?: boolean | null | undefined;
  contradicted?: boolean | null | undefined;
}>;
type GradeWrittenStart = 'track_playable';
const GRADE_WRITTEN_ELAPSED_MAX_MS = 86400000;
export function endGradeWritten(
  journey: Journey<GradeWrittenStart>,
  fields: GradeWrittenFields = {},
): BuiltEvent<'grade_written'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'grade_written',
    { ...fields, elapsed_ms: Math.min(elapsedMs, GRADE_WRITTEN_ELAPSED_MAX_MS) },
    undefined,
    journey.correlationId,
  );
}

export const VERSION_CHECKED_TITLE_LABEL = [
  'none',
  'live',
  'cover',
  'karaoke',
  'remix',
  'sped_up',
  'slowed',
] as const;
type VersionCheckedTitleLabel = (typeof VERSION_CHECKED_TITLE_LABEL)[number];
export type VersionCheckedFields = Readonly<{
  version_ok?: boolean | null | undefined;
  title_label?: VersionCheckedTitleLabel | null | undefined;
  measured_seconds_vs_target?: number | null | undefined;
  mbid_matches_fixed_id?: boolean | null | undefined;
}>;
type VersionCheckedStart = 'track_playable';
const VERSION_CHECKED_ELAPSED_MAX_MS = 86400000;
export function endVersionChecked(
  journey: Journey<VersionCheckedStart>,
  fields: VersionCheckedFields = {},
): BuiltEvent<'version_checked'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'version_checked',
    { ...fields, elapsed_ms: Math.min(elapsedMs, VERSION_CHECKED_ELAPSED_MAX_MS) },
    undefined,
    journey.correlationId,
  );
}

export type LengthMeasuredFields = Readonly<{
  length_agrees?: boolean | null | undefined;
  target_known?: boolean | null | undefined;
  target_seconds?: number | null | undefined;
  measured_seconds?: number | null | undefined;
  margin_seconds?: number | null | undefined;
}>;
type LengthMeasuredStart = 'track_playable';
const LENGTH_MEASURED_ELAPSED_MAX_MS = 86400000;
export function endLengthMeasured(
  journey: Journey<LengthMeasuredStart>,
  fields: LengthMeasuredFields = {},
): BuiltEvent<'length_measured'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'length_measured',
    { ...fields, elapsed_ms: Math.min(elapsedMs, LENGTH_MEASURED_ELAPSED_MAX_MS) },
    undefined,
    journey.correlationId,
  );
}

export type WrongTrackWindowClosedFields = Readonly<{
  elapsed_ms?: number | null | undefined;
  wrong_track_reported?: boolean | null | undefined;
  played_ms?: number | null | undefined;
  reported_by_track?: boolean | null | undefined;
}>;
export function buildWrongTrackWindowClosed(
  fields: WrongTrackWindowClosedFields = {},
): BuiltEvent<'wrong_track_window_closed'> {
  return event('wrong_track_window_closed', fields, undefined);
}

export const SOURCE_FORMAT_WRITTEN_SOURCE_CODEC = [
  'aac',
  'opus',
  'mp3',
  'vorbis',
  'other',
] as const;
type SourceFormatWrittenSourceCodec = (typeof SOURCE_FORMAT_WRITTEN_SOURCE_CODEC)[number];
export type SourceFormatWrittenFields = Readonly<{
  source_kbps?: number | null | undefined;
  source_codec?: SourceFormatWrittenSourceCodec | null | undefined;
  muxed_fallback?: boolean | null | undefined;
}>;
type SourceFormatWrittenStart = 'track_playable';
const SOURCE_FORMAT_WRITTEN_ELAPSED_MAX_MS = 86400000;
export function endSourceFormatWritten(
  journey: Journey<SourceFormatWrittenStart>,
  fields: SourceFormatWrittenFields = {},
): BuiltEvent<'source_format_written'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'source_format_written',
    { ...fields, elapsed_ms: Math.min(elapsedMs, SOURCE_FORMAT_WRITTEN_ELAPSED_MAX_MS) },
    undefined,
    journey.correlationId,
  );
}

export function beginTrackBelowFloor(env: JourneyEnv): StartedJourney<'track_below_floor'> {
  const journey = new Journey('track_below_floor', env);
  return { journey, event: event('track_below_floor', {}, undefined, journey.correlationId) };
}

export const UPGRADE_STORED_COOLDOWN_REASON = [
  'none',
  'recent_attempt',
  'no_better_source',
  'other',
] as const;
type UpgradeStoredCooldownReason = (typeof UPGRADE_STORED_COOLDOWN_REASON)[number];
export type UpgradeStoredFields = Readonly<{
  better_ms?: number | null | undefined;
  upgrade_attempts?: number | null | undefined;
  cooldown_reason?: UpgradeStoredCooldownReason | null | undefined;
}>;
export function buildUpgradeStored(fields: UpgradeStoredFields = {}): BuiltEvent<'upgrade_stored'> {
  return event('upgrade_stored', fields, undefined);
}
type UpgradeStoredStart = 'track_below_floor';
const UPGRADE_STORED_ELAPSED_MAX_MS = 86400000;
const UPGRADE_STORED_STEP_LIMITS_MS = {
  better_ms: 100000000,
} as const;
export function endUpgradeStored(
  journey: Journey<UpgradeStoredStart>,
  fields: UpgradeStoredFields = {},
): BuiltEvent<'upgrade_stored'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'upgrade_stored',
    {
      ...fields,
      ...journey.stepsOf(UPGRADE_STORED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, UPGRADE_STORED_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginLibraryOpened(env: JourneyEnv): StartedJourney<'library_opened'> {
  const journey = new Journey('library_opened', env);
  return { journey, event: event('library_opened', {}, undefined, journey.correlationId) };
}

export type LibraryFirstPageShownFields = Readonly<{
  cache_read_ms?: number | null | undefined;
  fetch_first_page_ms?: number | null | undefined;
  map_and_render_ms?: number | null | undefined;
  requests?: number | null | undefined;
  repeat_fetch_of_same_page?: boolean | null | undefined;
}>;
type LibraryFirstPageShownStart = 'library_opened';
const LIBRARY_FIRST_PAGE_SHOWN_ELAPSED_MAX_MS = 86400000;
const LIBRARY_FIRST_PAGE_SHOWN_STEP_LIMITS_MS = {
  cache_read_ms: 86400000,
  fetch_first_page_ms: 86400000,
  map_and_render_ms: 86400000,
} as const;
export function endLibraryFirstPageShown(
  journey: Journey<LibraryFirstPageShownStart>,
  fields: LibraryFirstPageShownFields = {},
): BuiltEvent<'library_first_page_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'library_first_page_shown',
    {
      ...fields,
      ...journey.stepsOf(LIBRARY_FIRST_PAGE_SHOWN_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, LIBRARY_FIRST_PAGE_SHOWN_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginListEndNear(env: JourneyEnv): StartedJourney<'list_end_near'> {
  const journey = new Journey('list_end_near', env);
  return { journey, event: event('list_end_near', {}, undefined, journey.correlationId) };
}

export type NextPageShownFields = Readonly<{
  fetch_page_ms?: number | null | undefined;
  append_and_render_ms?: number | null | undefined;
  server_first_byte_ms?: number | null | undefined;
  render_ms?: number | null | undefined;
}>;
type NextPageShownStart = 'list_end_near' | 'scrolled_to_end_of_page';
const NEXT_PAGE_SHOWN_ELAPSED_MAX_MS = 86400000;
const NEXT_PAGE_SHOWN_STEP_LIMITS_MS = {
  fetch_page_ms: 86400000,
  append_and_render_ms: 86400000,
  render_ms: 86400000,
} as const;
export function endNextPageShown(
  journey: Journey<NextPageShownStart>,
  fields: NextPageShownFields = {},
): BuiltEvent<'next_page_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'next_page_shown',
    {
      ...fields,
      ...journey.stepsOf(NEXT_PAGE_SHOWN_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, NEXT_PAGE_SHOWN_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export type TrackRowShownFields = Readonly<{
  tap_to_request_ms?: number | null | undefined;
  server_commit_ms?: number | null | undefined;
  response_to_row_shown_ms?: number | null | undefined;
}>;
type TrackRowShownStart = 'track_save_requested';
const TRACK_ROW_SHOWN_ELAPSED_MAX_MS = 86400000;
const TRACK_ROW_SHOWN_STEP_LIMITS_MS = {
  tap_to_request_ms: 86400000,
  response_to_row_shown_ms: 86400000,
} as const;
export function endTrackRowShown(
  journey: Journey<TrackRowShownStart>,
  fields: TrackRowShownFields = {},
): BuiltEvent<'track_row_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'track_row_shown',
    {
      ...fields,
      ...journey.stepsOf(TRACK_ROW_SHOWN_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, TRACK_ROW_SHOWN_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export const PLAYLIST_CHANGE_REQUESTED_KIND = [
  'create',
  'rename',
  'add',
  'remove',
  'delete',
  'reorder',
] as const;
type PlaylistChangeRequestedKind = (typeof PLAYLIST_CHANGE_REQUESTED_KIND)[number];
export type PlaylistChangeRequestedFields = Readonly<{
  kind?: PlaylistChangeRequestedKind | null | undefined;
}>;
export function beginPlaylistChangeRequested(
  env: JourneyEnv,
  fields: PlaylistChangeRequestedFields = {},
): StartedJourney<'playlist_change_requested'> {
  const journey = new Journey('playlist_change_requested', env);
  return {
    journey,
    event: event('playlist_change_requested', fields, undefined, journey.correlationId),
  };
}

export const PLAYLIST_CHANGE_FINISHED_FAILURE_CODE = [
  'network',
  'validation',
  'not_found',
  'server',
] as const;
type PlaylistChangeFinishedFailureCode = (typeof PLAYLIST_CHANGE_FINISHED_FAILURE_CODE)[number];
export type PlaylistChangeFinishedFields = Readonly<{
  succeeded?: boolean | null | undefined;
  failure_code?: PlaylistChangeFinishedFailureCode | null | undefined;
  tap_to_request_ms?: number | null | undefined;
  server_commit_ms?: number | null | undefined;
  response_to_shown_ms?: number | null | undefined;
}>;
type PlaylistChangeFinishedStart = 'playlist_change_requested';
const PLAYLIST_CHANGE_FINISHED_ELAPSED_MAX_MS = 86400000;
const PLAYLIST_CHANGE_FINISHED_STEP_LIMITS_MS = {
  tap_to_request_ms: 86400000,
  response_to_shown_ms: 86400000,
} as const;
export function endPlaylistChangeFinished(
  journey: Journey<PlaylistChangeFinishedStart>,
  fields: PlaylistChangeFinishedFields = {},
): BuiltEvent<'playlist_change_finished'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'playlist_change_finished',
    {
      ...fields,
      ...journey.stepsOf(PLAYLIST_CHANGE_FINISHED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, PLAYLIST_CHANGE_FINISHED_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export const SELECTION_ACTION_CONFIRMED_KIND = [
  'delete',
  'add_to_playlist',
  'remove_from_playlist',
] as const;
type SelectionActionConfirmedKind = (typeof SELECTION_ACTION_CONFIRMED_KIND)[number];
export type SelectionActionConfirmedFields = Readonly<{
  kind?: SelectionActionConfirmedKind | null | undefined;
  items?: number | null | undefined;
}>;
export function beginSelectionActionConfirmed(
  env: JourneyEnv,
  fields: SelectionActionConfirmedFields = {},
): StartedJourney<'selection_action_confirmed'> {
  const journey = new Journey('selection_action_confirmed', env);
  return {
    journey,
    event: event('selection_action_confirmed', fields, undefined, journey.correlationId),
  };
}

export type SelectionActionFinishedFields = Readonly<{
  all_items_done?: boolean | null | undefined;
  items_requested?: number | null | undefined;
  items_done?: number | null | undefined;
  items_failed?: number | null | undefined;
  run_ms?: number | null | undefined;
  requests_per_item?: number | null | undefined;
  requests_sent?: number | null | undefined;
  retries?: number | null | undefined;
}>;
type SelectionActionFinishedStart = 'selection_action_confirmed';
const SELECTION_ACTION_FINISHED_ELAPSED_MAX_MS = 86400000;
const SELECTION_ACTION_FINISHED_STEP_LIMITS_MS = {
  run_ms: 86400000,
} as const;
export function endSelectionActionFinished(
  journey: Journey<SelectionActionFinishedStart>,
  fields: SelectionActionFinishedFields = {},
): BuiltEvent<'selection_action_finished'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'selection_action_finished',
    {
      ...fields,
      ...journey.stepsOf(SELECTION_ACTION_FINISHED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, SELECTION_ACTION_FINISHED_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export const CHANGE_ACKNOWLEDGED_KIND = [
  'save',
  'playlist_create',
  'rename',
  'add',
  'remove',
  'reorder',
] as const;
type ChangeAcknowledgedKind = (typeof CHANGE_ACKNOWLEDGED_KIND)[number];
export type ChangeAcknowledgedFields = Readonly<{
  kind?: ChangeAcknowledgedKind | null | undefined;
  other_device_online?: boolean | null | undefined;
}>;
export function beginChangeAcknowledged(
  env: JourneyEnv,
  fields: ChangeAcknowledgedFields = {},
): StartedJourney<'change_acknowledged'> {
  const journey = new Journey('change_acknowledged', env);
  return { journey, event: event('change_acknowledged', fields, undefined, journey.correlationId) };
}

export type ChangeVisibleFields = Readonly<{
  server_commit_ms?: number | null | undefined;
  event_push_to_other_device_ms?: number | null | undefined;
  refetch_ms?: number | null | undefined;
  render_ms?: number | null | undefined;
}>;
export function buildChangeVisible(fields: ChangeVisibleFields = {}): BuiltEvent<'change_visible'> {
  return event('change_visible', fields, undefined);
}
type ChangeVisibleStart = 'change_acknowledged';
const CHANGE_VISIBLE_ELAPSED_MAX_MS = 86400000;
const CHANGE_VISIBLE_STEP_LIMITS_MS = {
  event_push_to_other_device_ms: 86400000,
  refetch_ms: 86400000,
  render_ms: 86400000,
} as const;
export function endChangeVisible(
  journey: Journey<ChangeVisibleStart>,
  fields: ChangeVisibleFields = {},
): BuiltEvent<'change_visible'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'change_visible',
    {
      ...fields,
      ...journey.stepsOf(CHANGE_VISIBLE_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, CHANGE_VISIBLE_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export const LIBRARY_RECONCILED_LIST_KIND = ['tracks', 'albums', 'artists', 'playlist'] as const;
type LibraryReconciledListKind = (typeof LIBRARY_RECONCILED_LIST_KIND)[number];
export const LIBRARY_RECONCILED_SORT = ['recent', 'az', 'year'] as const;
type LibraryReconciledSort = (typeof LIBRARY_RECONCILED_SORT)[number];
export const LIBRARY_RECONCILED_REAPPEAR_CAUSE = [
  'none',
  'stale_device',
  'event_replayed',
  'retry_after_delete',
  'unknown',
] as const;
type LibraryReconciledReappearCause = (typeof LIBRARY_RECONCILED_REAPPEAR_CAUSE)[number];
export type LibraryReconciledFields = Readonly<{
  elapsed_ms?: number | null | undefined;
  acked_change_missing?: boolean | null | undefined;
  acked_delete_reappeared?: boolean | null | undefined;
  age_ms?: number | null | undefined;
  order_matches?: boolean | null | undefined;
  list_kind?: LibraryReconciledListKind | null | undefined;
  sort?: LibraryReconciledSort | null | undefined;
  retried_create?: boolean | null | undefined;
  copies?: number | null | undefined;
  attempts_sent?: number | null | undefined;
  reappear_cause?: LibraryReconciledReappearCause | null | undefined;
  checked_delete?: boolean | null | undefined;
}>;
export function buildLibraryReconciled(
  fields: LibraryReconciledFields = {},
): BuiltEvent<'library_reconciled'> {
  return event('library_reconciled', fields, undefined);
}

export function beginChangeRequested(env: JourneyEnv): StartedJourney<'change_requested'> {
  const journey = new Journey('change_requested', env);
  return { journey, event: event('change_requested', {}, undefined, journey.correlationId) };
}

export const CHANGE_OUTCOME_KNOWN_OUTCOME = [
  'acknowledged',
  'failed_shown',
  'still_unknown_after_60s',
] as const;
type ChangeOutcomeKnownOutcome = (typeof CHANGE_OUTCOME_KNOWN_OUTCOME)[number];
export type ChangeOutcomeKnownFields = Readonly<{
  known_outcome_ms?: number | null | undefined;
  outcome?: ChangeOutcomeKnownOutcome | null | undefined;
}>;
export function buildChangeOutcomeKnown(
  fields: ChangeOutcomeKnownFields = {},
): BuiltEvent<'change_outcome_known'> {
  return event('change_outcome_known', fields, undefined);
}
type ChangeOutcomeKnownStart = 'change_requested';
const CHANGE_OUTCOME_KNOWN_ELAPSED_MAX_MS = 86400000;
const CHANGE_OUTCOME_KNOWN_STEP_LIMITS_MS = {
  known_outcome_ms: 100000000,
} as const;
export function endChangeOutcomeKnown(
  journey: Journey<ChangeOutcomeKnownStart>,
  fields: ChangeOutcomeKnownFields = {},
): BuiltEvent<'change_outcome_known'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'change_outcome_known',
    {
      ...fields,
      ...journey.stepsOf(CHANGE_OUTCOME_KNOWN_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, CHANGE_OUTCOME_KNOWN_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export const GROUP_TRACKS_READ_KIND = ['playlist', 'album', 'artist'] as const;
type GroupTracksReadKind = (typeof GROUP_TRACKS_READ_KIND)[number];
export type GroupTracksReadFields = Readonly<{
  count_matches_rows?: boolean | null | undefined;
  kind?: GroupTracksReadKind | null | undefined;
}>;
export function buildGroupTracksRead(
  fields: GroupTracksReadFields = {},
): BuiltEvent<'group_tracks_read'> {
  return event('group_tracks_read', fields, undefined);
}

export function beginGroupOpened(env: JourneyEnv): StartedJourney<'group_opened'> {
  const journey = new Journey('group_opened', env);
  return { journey, event: event('group_opened', {}, undefined, journey.correlationId) };
}

export const GROUP_SESSION_ENDED_GROUP_KIND = ['album', 'artist'] as const;
type GroupSessionEndedGroupKind = (typeof GROUP_SESSION_ENDED_GROUP_KIND)[number];
export const GROUP_SESSION_ENDED_FIX_KIND = [
  'none',
  'rename',
  'regroup',
  'merge',
  'other',
] as const;
type GroupSessionEndedFixKind = (typeof GROUP_SESSION_ENDED_FIX_KIND)[number];
export type GroupSessionEndedFields = Readonly<{
  fixed_by_hand?: boolean | null | undefined;
  group_kind?: GroupSessionEndedGroupKind | null | undefined;
  fix_kind?: GroupSessionEndedFixKind | null | undefined;
}>;
export function buildGroupSessionEnded(
  fields: GroupSessionEndedFields = {},
): BuiltEvent<'group_session_ended'> {
  return event('group_session_ended', fields, undefined);
}
type GroupSessionEndedStart = 'group_opened';
export function endGroupSessionEnded(
  journey: Journey<GroupSessionEndedStart>,
  fields: GroupSessionEndedFields = {},
): BuiltEvent<'group_session_ended'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event('group_session_ended', fields, undefined, journey.correlationId);
}

export const IDLE_MINUTE_COUNTED_POLL_SOURCE = ['timer', 'event_stream', 'focus'] as const;
type IdleMinuteCountedPollSource = (typeof IDLE_MINUTE_COUNTED_POLL_SOURCE)[number];
export type IdleMinuteCountedFields = Readonly<{
  requests?: number | null | undefined;
  poll_source?: IdleMinuteCountedPollSource | null | undefined;
}>;
export function buildIdleMinuteCounted(
  fields: IdleMinuteCountedFields = {},
): BuiltEvent<'idle_minute_counted'> {
  return event('idle_minute_counted', fields, undefined);
}

export const SAVE_REQUESTED_SAVE_SIZE = ['song', 'playlist_up_to_50', 'playlist_over_50'] as const;
type SaveRequestedSaveSize = (typeof SAVE_REQUESTED_SAVE_SIZE)[number];
export type SaveRequestedFields = Readonly<{
  save_size?: SaveRequestedSaveSize | null | undefined;
}>;
export function beginSaveRequested(
  env: JourneyEnv,
  fields: SaveRequestedFields = {},
): StartedJourney<'save_requested'> {
  const journey = new Journey('save_requested', env);
  return { journey, event: event('save_requested', fields, undefined, journey.correlationId) };
}

export type SaveReadyFields = Readonly<{
  queue_wait_ms?: number | null | undefined;
  resolve_signed_url_ms?: number | null | undefined;
  bytes_transfer_ms?: number | null | undefined;
  write_and_verify_ms?: number | null | undefined;
}>;
type SaveReadyStart = 'save_requested';
const SAVE_READY_ELAPSED_MAX_MS = 86400000;
const SAVE_READY_STEP_LIMITS_MS = {
  queue_wait_ms: 86400000,
  resolve_signed_url_ms: 86400000,
  bytes_transfer_ms: 86400000,
  write_and_verify_ms: 86400000,
} as const;
export function endSaveReady(
  journey: Journey<SaveReadyStart>,
  fields: SaveReadyFields = {},
): BuiltEvent<'save_ready'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'save_ready',
    {
      ...fields,
      ...journey.stepsOf(SAVE_READY_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, SAVE_READY_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export const SAVE_FINISHED_FAILURE_CAUSE = [
  'network',
  'signed_url',
  'storage_full',
  'not_acquired_yet',
  'other',
] as const;
type SaveFinishedFailureCause = (typeof SAVE_FINISHED_FAILURE_CAUSE)[number];
export const SAVE_FINISHED_REDOWNLOAD_CAUSE = [
  'none',
  'retry',
  'version_mismatch',
  'lost_file',
] as const;
type SaveFinishedRedownloadCause = (typeof SAVE_FINISHED_REDOWNLOAD_CAUSE)[number];
export type SaveFinishedFields = Readonly<{
  ready?: boolean | null | undefined;
  attempts?: number | null | undefined;
  failure_cause?: SaveFinishedFailureCause | null | undefined;
  bytes_ratio?: number | null | undefined;
  file_size?: number | null | undefined;
  bytes_downloaded?: number | null | undefined;
  first_attempt_failed?: boolean | null | undefined;
  attempts_per_session?: number | null | undefined;
  wait_between_attempts_ms?: number | null | undefined;
  redownload_cause?: SaveFinishedRedownloadCause | null | undefined;
}>;
type SaveFinishedStart = 'save_requested';
const SAVE_FINISHED_ELAPSED_MAX_MS = 86400000;
const SAVE_FINISHED_STEP_LIMITS_MS = {
  wait_between_attempts_ms: 86400000,
} as const;
export function endSaveFinished(
  journey: Journey<SaveFinishedStart>,
  fields: SaveFinishedFields = {},
): BuiltEvent<'save_finished'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'save_finished',
    {
      ...fields,
      ...journey.stepsOf(SAVE_FINISHED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, SAVE_FINISHED_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export const SAVE_STATE_SHOWN_STATE = ['queued', 'downloading', 'refused'] as const;
type SaveStateShownState = (typeof SAVE_STATE_SHOWN_STATE)[number];
export type SaveStateShownFields = Readonly<{
  state_shown_ms?: number | null | undefined;
  state?: SaveStateShownState | null | undefined;
  refused_up_front?: boolean | null | undefined;
  failed_late_for_storage?: boolean | null | undefined;
  saved_bytes?: number | null | undefined;
  free_bytes?: number | null | undefined;
}>;
type SaveStateShownStart = 'save_requested';
const SAVE_STATE_SHOWN_ELAPSED_MAX_MS = 86400000;
const SAVE_STATE_SHOWN_STEP_LIMITS_MS = {
  state_shown_ms: 86400000,
} as const;
export function endSaveStateShown(
  journey: Journey<SaveStateShownStart>,
  fields: SaveStateShownFields = {},
): BuiltEvent<'save_state_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'save_state_shown',
    {
      ...fields,
      ...journey.stepsOf(SAVE_STATE_SHOWN_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, SAVE_STATE_SHOWN_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export type SavedListShownFields = Readonly<{
  index_load_ms?: number | null | undefined;
  file_check_ms?: number | null | undefined;
  render_ms?: number | null | undefined;
}>;
type SavedListShownStart = 'app_opened';
const SAVED_LIST_SHOWN_ELAPSED_MAX_MS = 86400000;
const SAVED_LIST_SHOWN_STEP_LIMITS_MS = {
  index_load_ms: 86400000,
  file_check_ms: 86400000,
  render_ms: 86400000,
} as const;
export function endSavedListShown(
  journey: Journey<SavedListShownStart>,
  fields: SavedListShownFields = {},
): BuiltEvent<'saved_list_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'saved_list_shown',
    {
      ...fields,
      ...journey.stepsOf(SAVED_LIST_SHOWN_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, SAVED_LIST_SHOWN_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export const SAVED_VERIFIED_FAILURE_CAUSE = [
  'file_missing',
  'size_mismatch',
  'unreadable',
] as const;
type SavedVerifiedFailureCause = (typeof SAVED_VERIFIED_FAILURE_CAUSE)[number];
export type SavedVerifiedFields = Readonly<{
  intact?: boolean | null | undefined;
  failure_cause?: SavedVerifiedFailureCause | null | undefined;
  age_ms?: number | null | undefined;
  os_version?: Id<'os_version'> | null | undefined;
  free_space_at_check?: number | null | undefined;
  error_pct?: number | null | undefined;
}>;
type SavedVerifiedStart = 'app_opened' | 'storage_shown';
const SAVED_VERIFIED_ELAPSED_MAX_MS = 86400000;
const SAVED_VERIFIED_STEP_LIMITS_MS = {
  age_ms: 100000000000,
} as const;
export function endSavedVerified(
  journey: Journey<SavedVerifiedStart>,
  fields: SavedVerifiedFields = {},
): BuiltEvent<'saved_verified'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'saved_verified',
    {
      ...fields,
      ...journey.stepsOf(SAVED_VERIFIED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, SAVED_VERIFIED_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginStorageShown(env: JourneyEnv): StartedJourney<'storage_shown'> {
  const journey = new Journey('storage_shown', env);
  return { journey, event: event('storage_shown', {}, undefined, journey.correlationId) };
}

export function beginRemoveRequested(env: JourneyEnv): StartedJourney<'remove_requested'> {
  const journey = new Journey('remove_requested', env);
  return { journey, event: event('remove_requested', {}, undefined, journey.correlationId) };
}

export type RemoveFinishedFields = Readonly<{
  requested?: number | null | undefined;
  removed?: number | null | undefined;
  left_behind?: number | null | undefined;
  run_ms?: number | null | undefined;
}>;
type RemoveFinishedStart = 'remove_requested';
const REMOVE_FINISHED_ELAPSED_MAX_MS = 86400000;
const REMOVE_FINISHED_STEP_LIMITS_MS = {
  run_ms: 86400000,
} as const;
export function endRemoveFinished(
  journey: Journey<RemoveFinishedStart>,
  fields: RemoveFinishedFields = {},
): BuiltEvent<'remove_finished'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'remove_finished',
    {
      ...fields,
      ...journey.stepsOf(REMOVE_FINISHED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, REMOVE_FINISHED_ELAPSED_MAX_MS),
    },
    undefined,
    journey.correlationId,
  );
}

export function beginSearchSubmitted(
  env: JourneyEnv,
  searchId?: string,
): StartedJourney<'search_submitted'> {
  const journey = new Journey('search_submitted', env);
  return { journey, event: event('search_submitted', {}, searchId, journey.correlationId) };
}

export function beginSuggestRequested(
  env: JourneyEnv,
  searchId?: string,
): StartedJourney<'suggest_requested'> {
  const journey = new Journey('suggest_requested', env);
  return { journey, event: event('suggest_requested', {}, searchId, journey.correlationId) };
}

export type SuggestionsShownFields = Readonly<{
  debounce_wait_ms?: number | null | undefined;
  server_first_byte_ms?: number | null | undefined;
  render_ms?: number | null | undefined;
}>;
type SuggestionsShownStart = 'suggest_requested';
const SUGGESTIONS_SHOWN_ELAPSED_MAX_MS = 86400000;
const SUGGESTIONS_SHOWN_STEP_LIMITS_MS = {
  debounce_wait_ms: 86400000,
  render_ms: 86400000,
} as const;
export function endSuggestionsShown(
  journey: Journey<SuggestionsShownStart>,
  fields: SuggestionsShownFields = {},
  searchId?: string,
): BuiltEvent<'suggestions_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'suggestions_shown',
    {
      ...fields,
      ...journey.stepsOf(SUGGESTIONS_SHOWN_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, SUGGESTIONS_SHOWN_ELAPSED_MAX_MS),
    },
    searchId,
    journey.correlationId,
  );
}
export function beginSuggestionsShown(
  env: JourneyEnv,
  fields: SuggestionsShownFields = {},
  searchId?: string,
): StartedJourney<'suggestions_shown'> {
  const journey = new Journey('suggestions_shown', env);
  return { journey, event: event('suggestions_shown', fields, searchId, journey.correlationId) };
}
export function continueSuggestionsShown(
  journey: Journey<SuggestionsShownStart>,
  env: JourneyEnv,
  fields: SuggestionsShownFields = {},
  searchId?: string,
): StartedJourney<'suggestions_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  const next = new Journey('suggestions_shown', env, journey.correlationId);
  return {
    journey: next,
    event: event(
      'suggestions_shown',
      {
        ...fields,
        ...journey.stepsOf(SUGGESTIONS_SHOWN_STEP_LIMITS_MS, fields),
        elapsed_ms: Math.min(elapsedMs, SUGGESTIONS_SHOWN_ELAPSED_MAX_MS),
      },
      searchId,
      next.correlationId,
    ),
  };
}

export type SuggestionPickedFields = Readonly<{
  picked?: boolean | null | undefined;
  picked_position?: number | null | undefined;
}>;
type SuggestionPickedStart = 'suggestions_shown';
const SUGGESTION_PICKED_ELAPSED_MAX_MS = 86400000;
export function endSuggestionPicked(
  journey: Journey<SuggestionPickedStart>,
  fields: SuggestionPickedFields = {},
  searchId?: string,
): BuiltEvent<'suggestion_picked'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'suggestion_picked',
    { ...fields, elapsed_ms: Math.min(elapsedMs, SUGGESTION_PICKED_ELAPSED_MAX_MS) },
    searchId,
    journey.correlationId,
  );
}

export const RESULT_PICKED_KIND = ['track', 'album', 'artist', 'unreleased'] as const;
type ResultPickedKind = (typeof RESULT_PICKED_KIND)[number];
export const RESULT_PICKED_SECTION = ['top', 'tracks', 'albums', 'artists', 'discover'] as const;
type ResultPickedSection = (typeof RESULT_PICKED_SECTION)[number];
export const RESULT_PICKED_VIA = ['click', 'library_add'] as const;
type ResultPickedVia = (typeof RESULT_PICKED_VIA)[number];
export type ResultPickedFields = Readonly<{
  position?: number | null | undefined;
  kind?: ResultPickedKind | null | undefined;
  section?: ResultPickedSection | null | undefined;
  was_top_result?: boolean | null | undefined;
  via?: ResultPickedVia | null | undefined;
}>;
export function buildResultPicked(
  fields: ResultPickedFields = {},
  searchId?: string,
): BuiltEvent<'result_picked'> {
  return event('result_picked', fields, searchId);
}

export type SearchEndedFields = Readonly<{
  refined_ms?: number | null | undefined;
  no_pick?: boolean | null | undefined;
}>;
type SearchEndedStart = 'results_shown';
const SEARCH_ENDED_STEP_LIMITS_MS = {
  refined_ms: 86400000,
} as const;
export function endSearchEnded(
  journey: Journey<SearchEndedStart>,
  fields: SearchEndedFields = {},
  searchId?: string,
): BuiltEvent<'search_ended'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'search_ended',
    { ...fields, ...journey.stepsOf(SEARCH_ENDED_STEP_LIMITS_MS, fields) },
    searchId,
    journey.correlationId,
  );
}

export type CorrectionResolvedFields = Readonly<{
  kept_corrected?: boolean | null | undefined;
}>;
type CorrectionResolvedStart = 'results_shown';
export function endCorrectionResolved(
  journey: Journey<CorrectionResolvedStart>,
  fields: CorrectionResolvedFields = {},
  searchId?: string,
): BuiltEvent<'correction_resolved'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event('correction_resolved', fields, searchId, journey.correlationId);
}

export function beginScrolledToEndOfPage(
  env: JourneyEnv,
  searchId?: string,
): StartedJourney<'scrolled_to_end_of_page'> {
  const journey = new Journey('scrolled_to_end_of_page', env);
  return { journey, event: event('scrolled_to_end_of_page', {}, searchId, journey.correlationId) };
}

export function beginResultTapped(
  env: JourneyEnv,
  searchId?: string,
): StartedJourney<'result_tapped'> {
  const journey = new Journey('result_tapped', env);
  return { journey, event: event('result_tapped', {}, searchId, journey.correlationId) };
}

export const DETAIL_SHOWN_KIND = ['track', 'album', 'artist', 'unreleased'] as const;
type DetailShownKind = (typeof DETAIL_SHOWN_KIND)[number];
export type DetailShownFields = Readonly<{
  kind?: DetailShownKind | null | undefined;
  handoff_render_ms?: number | null | undefined;
  content_fetch_ms?: number | null | undefined;
  enrichment_fetch_ms?: number | null | undefined;
  artwork_ms?: number | null | undefined;
}>;
type DetailShownStart = 'result_tapped';
const DETAIL_SHOWN_ELAPSED_MAX_MS = 86400000;
const DETAIL_SHOWN_STEP_LIMITS_MS = {
  handoff_render_ms: 86400000,
  content_fetch_ms: 86400000,
  enrichment_fetch_ms: 86400000,
  artwork_ms: 86400000,
} as const;
export function endDetailShown(
  journey: Journey<DetailShownStart>,
  fields: DetailShownFields = {},
  searchId?: string,
): BuiltEvent<'detail_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'detail_shown',
    {
      ...fields,
      ...journey.stepsOf(DETAIL_SHOWN_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, DETAIL_SHOWN_ELAPSED_MAX_MS),
    },
    searchId,
    journey.correlationId,
  );
}
export function beginDetailShown(
  env: JourneyEnv,
  fields: DetailShownFields = {},
  searchId?: string,
): StartedJourney<'detail_shown'> {
  const journey = new Journey('detail_shown', env);
  return { journey, event: event('detail_shown', fields, searchId, journey.correlationId) };
}
export function continueDetailShown(
  journey: Journey<DetailShownStart>,
  env: JourneyEnv,
  fields: DetailShownFields = {},
  searchId?: string,
): StartedJourney<'detail_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  const next = new Journey('detail_shown', env, journey.correlationId);
  return {
    journey: next,
    event: event(
      'detail_shown',
      {
        ...fields,
        ...journey.stepsOf(DETAIL_SHOWN_STEP_LIMITS_MS, fields),
        elapsed_ms: Math.min(elapsedMs, DETAIL_SHOWN_ELAPSED_MAX_MS),
      },
      searchId,
      next.correlationId,
    ),
  };
}

export const DETAIL_SETTLED_CONTENT_STATUS = ['ok', 'empty', 'failed'] as const;
type DetailSettledContentStatus = (typeof DETAIL_SETTLED_CONTENT_STATUS)[number];
export const DETAIL_SETTLED_CONTENT_KIND = [
  'album_tracks',
  'artist_content',
  'related_tracks',
] as const;
type DetailSettledContentKind = (typeof DETAIL_SETTLED_CONTENT_KIND)[number];
export type DetailSettledFields = Readonly<{
  content_status?: DetailSettledContentStatus | null | undefined;
  complete?: boolean | null | undefined;
  content_kind?: DetailSettledContentKind | null | undefined;
  expected_count?: number | null | undefined;
  shown_count?: number | null | undefined;
}>;
type DetailSettledStart = 'detail_shown';
const DETAIL_SETTLED_ELAPSED_MAX_MS = 86400000;
export function endDetailSettled(
  journey: Journey<DetailSettledStart>,
  fields: DetailSettledFields = {},
  searchId?: string,
): BuiltEvent<'detail_settled'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'detail_settled',
    { ...fields, elapsed_ms: Math.min(elapsedMs, DETAIL_SETTLED_ELAPSED_MAX_MS) },
    searchId,
    journey.correlationId,
  );
}

export type DetailLeftFields = Readonly<{
  wrong_album_reported?: boolean | null | undefined;
  mbid_present?: boolean | null | undefined;
}>;
type DetailLeftStart = 'detail_shown';
export function endDetailLeft(
  journey: Journey<DetailLeftStart>,
  fields: DetailLeftFields = {},
  searchId?: string,
): BuiltEvent<'detail_left'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event('detail_left', fields, searchId, journey.correlationId);
}

export function beginDiscoverOpened(
  env: JourneyEnv,
  searchId?: string,
): StartedJourney<'discover_opened'> {
  const journey = new Journey('discover_opened', env);
  return { journey, event: event('discover_opened', {}, searchId, journey.correlationId) };
}

export type DiscoverShownFields = Readonly<{
  cache_hit?: boolean | null | undefined;
  server_first_byte_ms?: number | null | undefined;
  render_ms?: number | null | undefined;
}>;
export function buildDiscoverShown(
  fields: DiscoverShownFields = {},
  searchId?: string,
): BuiltEvent<'discover_shown'> {
  return event('discover_shown', fields, searchId);
}
type DiscoverShownStart = 'discover_opened';
const DISCOVER_SHOWN_ELAPSED_MAX_MS = 86400000;
const DISCOVER_SHOWN_STEP_LIMITS_MS = {
  render_ms: 86400000,
} as const;
export function endDiscoverShown(
  journey: Journey<DiscoverShownStart>,
  fields: DiscoverShownFields = {},
  searchId?: string,
): BuiltEvent<'discover_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'discover_shown',
    {
      ...fields,
      ...journey.stepsOf(DISCOVER_SHOWN_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, DISCOVER_SHOWN_ELAPSED_MAX_MS),
    },
    searchId,
    journey.correlationId,
  );
}
export function beginDiscoverShown(
  env: JourneyEnv,
  fields: DiscoverShownFields = {},
  searchId?: string,
): StartedJourney<'discover_shown'> {
  const journey = new Journey('discover_shown', env);
  return { journey, event: event('discover_shown', fields, searchId, journey.correlationId) };
}
export function continueDiscoverShown(
  journey: Journey<DiscoverShownStart>,
  env: JourneyEnv,
  fields: DiscoverShownFields = {},
  searchId?: string,
): StartedJourney<'discover_shown'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  const next = new Journey('discover_shown', env, journey.correlationId);
  return {
    journey: next,
    event: event(
      'discover_shown',
      {
        ...fields,
        ...journey.stepsOf(DISCOVER_SHOWN_STEP_LIMITS_MS, fields),
        elapsed_ms: Math.min(elapsedMs, DISCOVER_SHOWN_ELAPSED_MAX_MS),
      },
      searchId,
      next.correlationId,
    ),
  };
}

export const DISCOVER_LEFT_SECTION = ['top', 'tracks', 'albums', 'artists', 'discover'] as const;
type DiscoverLeftSection = (typeof DISCOVER_LEFT_SECTION)[number];
export type DiscoverLeftFields = Readonly<{
  viewed_ms?: number | null | undefined;
  picked?: boolean | null | undefined;
  section?: DiscoverLeftSection | null | undefined;
  position?: number | null | undefined;
}>;
export function buildDiscoverLeft(
  fields: DiscoverLeftFields = {},
  searchId?: string,
): BuiltEvent<'discover_left'> {
  return event('discover_left', fields, searchId);
}
type DiscoverLeftStart = 'discover_shown';
const DISCOVER_LEFT_STEP_LIMITS_MS = {
  viewed_ms: 86400000,
} as const;
export function endDiscoverLeft(
  journey: Journey<DiscoverLeftStart>,
  fields: DiscoverLeftFields = {},
  searchId?: string,
): BuiltEvent<'discover_left'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'discover_left',
    { ...fields, ...journey.stepsOf(DISCOVER_LEFT_STEP_LIMITS_MS, fields) },
    searchId,
    journey.correlationId,
  );
}

export function beginAddTapped(env: JourneyEnv, searchId?: string): StartedJourney<'add_tapped'> {
  const journey = new Journey('add_tapped', env);
  return { journey, event: event('add_tapped', {}, searchId, journey.correlationId) };
}

export type RowShowsAddedFields = Readonly<{
  tap_to_state_ms?: number | null | undefined;
}>;
type RowShowsAddedStart = 'add_tapped';
const ROW_SHOWS_ADDED_ELAPSED_MAX_MS = 86400000;
const ROW_SHOWS_ADDED_STEP_LIMITS_MS = {
  tap_to_state_ms: 86400000,
} as const;
export function endRowShowsAdded(
  journey: Journey<RowShowsAddedStart>,
  fields: RowShowsAddedFields = {},
  searchId?: string,
): BuiltEvent<'row_shows_added'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'row_shows_added',
    {
      ...fields,
      ...journey.stepsOf(ROW_SHOWS_ADDED_STEP_LIMITS_MS, fields),
      elapsed_ms: Math.min(elapsedMs, ROW_SHOWS_ADDED_ELAPSED_MAX_MS),
    },
    searchId,
    journey.correlationId,
  );
}

export const TRACK_CREATED_RESPONSE_ROLLBACK_REASON = [
  'none',
  'network',
  'server',
  'rejected',
] as const;
type TrackCreatedResponseRollbackReason = (typeof TRACK_CREATED_RESPONSE_ROLLBACK_REASON)[number];
export type TrackCreatedResponseFields = Readonly<{
  confirmed?: boolean | null | undefined;
  server_first_byte_ms?: number | null | undefined;
  rollback_reason?: TrackCreatedResponseRollbackReason | null | undefined;
  identity_pinned?: boolean | null | undefined;
  mbid_present?: boolean | null | undefined;
  catalog_sources_count?: number | null | undefined;
  isrc_present?: boolean | null | undefined;
}>;
type TrackCreatedResponseStart = 'add_tapped';
const TRACK_CREATED_RESPONSE_ELAPSED_MAX_MS = 86400000;
export function endTrackCreatedResponse(
  journey: Journey<TrackCreatedResponseStart>,
  fields: TrackCreatedResponseFields = {},
  searchId?: string,
): BuiltEvent<'track_created_response'> | undefined {
  const elapsedMs = journey.finish();
  if (elapsedMs === undefined) return undefined;
  return event(
    'track_created_response',
    { ...fields, elapsed_ms: Math.min(elapsedMs, TRACK_CREATED_RESPONSE_ELAPSED_MAX_MS) },
    searchId,
    journey.correlationId,
  );
}

export type ActionPerformedFields = Readonly<{
  action: ActionName;
}>;
export function buildActionPerformed(
  fields: ActionPerformedFields,
): BuiltEvent<'action_performed'> {
  return event('action_performed', fields, undefined);
}
