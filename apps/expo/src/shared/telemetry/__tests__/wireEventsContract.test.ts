import * as fs from 'fs';
import * as path from 'path';

import type { WireComponents } from '@shared/wire';
import type { ClientEventType } from '@shared/telemetry';
import { testTelemetry } from '@testing/test/services';
import { signInTestUser } from '@testing/signInTestUser';
import { schemaEnum, schemaPropertyTypes } from '@testing/wireSpec';
import { EVENT_ROUTES } from '@testing/eventRoutes';
import { fieldOf, parseJson } from '@testing/typedDoubles';

const { __http } = require('@testing/doubles/fetch.js');

const { getSessionId, recordEvent } = testTelemetry;

const CLIENT_EVENT_TYPES: Record<ClientEventType, true> = {
  results_shown: true,
  result_clicked: true,
  play: true,
  skip: true,
  completed: true,
  library_add: true,
  wrong_album: true,
  search_failed: true,
  search_degraded: true,
  playback_health: true,
  search_detail_health: true,
  download_ui: true,
  client_error: true,
  user_action: true,
  failure_shown: true,
  sse_reconnect: true,
  outbox_flush_failed: true,
  download_failed: true,
  screen_view: true,
  play_start: true,
  action_performed: true,
  search_submitted: true,
  suggest_requested: true,
  suggestions_shown: true,
  suggestion_picked: true,
  result_picked: true,
  search_ended: true,
  scrolled_to_end_of_page: true,
  result_tapped: true,
  detail_shown: true,
  detail_settled: true,
  detail_left: true,
  add_tapped: true,
  row_shows_added: true,
  track_created_response: true,
  library_opened: true,
  library_first_page_shown: true,
  list_end_near: true,
  next_page_shown: true,
  track_row_shown: true,
  playlist_change_requested: true,
  playlist_change_finished: true,
  selection_action_confirmed: true,
  selection_action_finished: true,
  track_save_requested: true,
  track_playable: true,
  acquire_finished: true,
  retry_tapped: true,
  download_bar_shows_track_name: true,
  server_state_changed: true,
  status_shown: true,
  clear_history_confirmed: true,
  history_clear_finished: true,
  search_history_read: true,
  backfill_tapped: true,
  backfill_finished: true,
  remove_downloads_confirmed: true,
  remove_result_shown: true,
  save_requested: true,
  remove_requested: true,
  remove_finished: true,
  signin_submitted: true,
  session_established: true,
  oauth_started: true,
  oauth_returned: true,
  oauth_finished: true,
  signup_submitted: true,
  signup_result: true,
  mail_request_sent: true,
  mail_handoff_reported: true,
  recover_submitted: true,
  check_email_notice_shown: true,
  auth_link_opened: true,
  link_outcome_shown: true,
  password_submitted: true,
  password_updated: true,
  others_revoke_finished: true,
  app_opened: true,
  session_resolved: true,
  refresh_started: true,
  refresh_done: true,
  refresh_failed: true,
  session_state: true,
  signout_confirmed: true,
  signed_out_screen_shown: true,
  signout_finished: true,
  process_started: true,
  app_usable: true,
  first_frame: true,
  app_foregrounded: true,
  app_backgrounded: true,
  nav_tapped: true,
  screen_content_visible: true,
  page_hidden: true,
  foreground_hour_counted: true,
  animation_sampled: true,
  session_started: true,
  session_ended: true,
  user_day_ended: true,
  play_requested: true,
  audio_audible: true,
  track_ended: true,
  track_left: true,
  queue_restored: true,
  save_ready: true,
  save_finished: true,
  save_state_shown: true,
  storage_shown: true,
  saved_list_shown: true,
  saved_verified: true,
};

const clientTypes = Object.keys(CLIENT_EVENT_TYPES).sort();
const submittableTypes = schemaEnum('EventTypeName');
const payloadTypes = schemaPropertyTypes('EventPayloadDTO');

const CLIENT_SRC = path.join(__dirname, '..', '..', '..');

const TYPESCRIPT_FILE = /\.tsx?$/;
const SKIPPED_DIRECTORIES = new Set(['__tests__', 'node_modules']);

function clientSourceFiles(dir: string): string[] {
  const files: string[] = [];
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      if (!SKIPPED_DIRECTORIES.has(entry.name)) files.push(...clientSourceFiles(full));
    } else if (TYPESCRIPT_FILE.test(entry.name) && !entry.name.endsWith('.d.ts')) {
      files.push(full);
    }
  }
  return files;
}

beforeEach(async () => {
  await signInTestUser();
});

describe('event types: the spec enum against the ClientEventType the client declares', () => {
  it('every type the client declares is one the server accepts at POST /v1/discovery/events', () => {
    expect(clientTypes.filter((name) => !submittableTypes.includes(name))).toEqual([]);
  });

  it('every type the server accepts from a client is one the client declares, or an old name it maps to one', () => {
    const undeclared = submittableTypes.filter((name) => !clientTypes.includes(name));
    expect(undeclared.sort()).toEqual(['acquisition_ui', 'detail_health']);
  });
});

type EventEnvelope = WireComponents['schemas']['DiscoveryEventRequest'];

const ENVELOPE_KEYS: Record<keyof EventEnvelope, true> = {
  client_occurred_at: true,
  correlation_id: true,
  event_id: true,
  payload: true,
  query_norm: true,
  search_id: true,
  type: true,
};

describe('request envelope: the keys the client sends against the generated DiscoveryEventRequest', () => {
  it('sends only keys the server request schema has, and every envelope key the event sets', async () => {
    __http.reply(EVENT_ROUTES, { status: 204 });
    const fixtureKeys = Object.keys(ENVELOPE_KEYS)
      .filter((key) => !['correlation_id', 'query_norm'].includes(key))
      .sort();

    await recordEvent({
      type: 'play',
      search_id: 'search-1',
      event_id: 'evt-1',
      client_occurred_at: '2026-07-31T00:00:00.000Z',
    });

    expect(Object.keys(parseJson<object>(__http.last().body)).sort()).toEqual(fixtureKeys);
  });
});

describe('payload value types: what the server fixture says each key accepts', () => {
  it('accepts a string for session_id and refuses a number, a boolean and null', () => {
    expect(payloadTypes['session_id']).toEqual(['string']);
  });

  it('the session_id recordEvent stamps is of a type the server accepts', async () => {
    __http.reply(EVENT_ROUTES, { status: 204 });

    await recordEvent({ type: 'play' });

    const stamped = fieldOf(fieldOf(parseJson(__http.last().body), 'payload'), 'session_id');
    expect(payloadTypes['session_id']).toContain(typeof stamped);
    expect(stamped).toBe(getSessionId());
  });

  it('no client source assigns null to a payload key the server refuses as null', () => {
    const refusingNull = Object.entries(payloadTypes)
      .filter(([, accepted]) => !accepted.includes('null'))
      .map(([key]) => key);
    const offenders: string[] = [];

    for (const file of clientSourceFiles(CLIENT_SRC)) {
      const source = fs.readFileSync(file, 'utf8');
      for (const key of refusingNull) {
        if (new RegExp(`\\b${key}\\s*:\\s*[^,;\\n}]*\\bnull\\b`).test(source)) {
          offenders.push(`${path.relative(CLIENT_SRC, file)}:${key}`);
        }
      }
    }

    expect(refusingNull.length).toBeGreaterThan(0);
    expect(offenders).toEqual([]);
  });
});
