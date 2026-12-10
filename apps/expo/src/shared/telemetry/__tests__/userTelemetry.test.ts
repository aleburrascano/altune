import { signInTestUser } from '@testing/signInTestUser';
import { asTrackId } from '@shared/catalog';
import type { WireSchemas } from '@shared/wire';

import { testTelemetry } from '@testing/test/services';
import { flushPromises } from '@testing/flushPromises';
import { EVENT_ROUTES } from '@testing/eventRoutes';
import { secureStoreDouble } from '@testing/fakes/secureStoreDouble';
import { parseJson } from '@testing/typedDoubles';

const { __http } = require('@testing/doubles/fetch.js');

const { recordFailureShown, recordUserAction } = testTelemetry;

type SentBody = Pick<WireSchemas['ClientEventRequest'], 'correlation_id'> & {
  type: string;
  payload: Record<string, unknown>;
};

function sentBody(): SentBody {
  return parseJson<SentBody>(__http.last().body);
}

async function settle(): Promise<void> {
  await flushPromises();
}

beforeEach(async () => {
  await signInTestUser();
});

const MAX_MESSAGE_LENGTH = 300;
const OVERSIZED_LENGTH = 400;
const JUST_UNDER_LIMIT = 299;
const HEAD_FILLER = 296;
const TAIL_FILLER = 100;
const EMOJI_ROOM_LENGTH = 290;
const PAIR_STARTS_AT_LENGTH = 298;
const TRAILING_FILLER = 50;
const ASTRAL_CODE_POINT = 0x10000;
const EXPECTED_REQUESTS = 2;
const LONE_SURROGATE = /[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/;

interface UnhandledCollector {
  reasons: unknown[];
  stop: () => void;
}

describe('recordUserAction()', () => {
  it('POSTs a user_action event carrying the action, outcome and track id', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });

    recordUserAction({ action: 'library.retry', outcome: 'tapped', trackId: asTrackId('t-1') });
    await settle();

    const body = sentBody();
    expect(body.type).toBe('user_action');
    expect(body.payload).toMatchObject({
      action: 'library.retry',
      outcome: 'tapped',
      track_id: asTrackId('t-1'),
    });
  });

  it('carries the status and correlation id on a failed outcome', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });

    recordUserAction({
      action: 'search.detail.save',
      outcome: 'failed',
      status: 500,
      correlationId: 'corr-1',
    });
    await settle();

    expect(sentBody().payload).toMatchObject({ status: 500 });
    expect(sentBody().correlation_id).toBe('corr-1');
  });

  it('trims an error message longer than 300 characters', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });

    recordUserAction({
      action: 'search.detail.save',
      outcome: 'failed',
      error: 'x'.repeat(OVERSIZED_LENGTH),
    });
    await settle();

    expect(String(sentBody().payload.error).length).toBe(MAX_MESSAGE_LENGTH);
  });

  it('never throws when the request rejects', async () => {
    __http.fail(EVENT_ROUTES, __http.transportError());
    const unhandled: unknown[] = [];
    function onUnhandled(reason: unknown): void {
      unhandled.push(reason);
    }
    process.on('unhandledRejection', onUnhandled);

    expect(() => recordUserAction({ action: 'library.retry', outcome: 'tapped' })).not.toThrow();
    await settle();
    await flushPromises();

    process.off('unhandledRejection', onUnhandled);
    expect(unhandled).toEqual([]);
  });
});

describe('recordFailureShown()', () => {
  it('POSTs a failure_shown event carrying the surface, message and track id', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });

    recordFailureShown({
      surface: 'alert.delete_track',
      message: 'could not delete',
      trackId: asTrackId('t-2'),
    });
    await settle();

    const body = sentBody();
    expect(body.type).toBe('failure_shown');
    expect(body.payload).toMatchObject({
      surface: 'alert.delete_track',
      message: 'could not delete',
      track_id: asTrackId('t-2'),
    });
  });

  it('trims a message longer than 300 characters', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });

    recordFailureShown({ surface: 'banner.track_status', message: 'y'.repeat(OVERSIZED_LENGTH) });
    await settle();

    expect(String(sentBody().payload.message).length).toBe(MAX_MESSAGE_LENGTH);
  });

  it('never throws when the request rejects', async () => {
    __http.fail(EVENT_ROUTES, __http.transportError());
    const unhandled: unknown[] = [];
    function onUnhandled(reason: unknown): void {
      unhandled.push(reason);
    }
    process.on('unhandledRejection', onUnhandled);

    expect(() =>
      recordFailureShown({ surface: 'banner.track_status', message: 'boom' }),
    ).not.toThrow();
    await settle();
    await flushPromises();

    process.off('unhandledRejection', onUnhandled);
    expect(unhandled).toEqual([]);
  });
});

describe('user telemetry: trim boundaries (message / error trimmed to 300 chars)', () => {
  it('sends a 300-character failure message unchanged', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });
    const exactly300 = 'm'.repeat(MAX_MESSAGE_LENGTH);

    recordFailureShown({ surface: 'banner.track_status', message: exactly300 });
    await settle();

    expect(sentBody().payload.message).toBe(exactly300);
  });

  it('cuts a 301-character failure message to its first 300 characters', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });

    recordFailureShown({
      surface: 'banner.track_status',
      message: `${'a'.repeat(MAX_MESSAGE_LENGTH)}Z`,
    });
    await settle();

    expect(sentBody().payload.message).toBe('a'.repeat(MAX_MESSAGE_LENGTH));
  });

  it('sends a 299-character error unchanged', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });
    const just299 = 'e'.repeat(JUST_UNDER_LIMIT);

    recordUserAction({ action: 'search.detail.save', outcome: 'failed', error: just299 });
    await settle();

    expect(sentBody().payload.error).toBe(just299);
  });

  it('keeps the start of a long error, not its end', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });

    recordUserAction({
      action: 'search.detail.save',
      outcome: 'failed',
      error: `HEAD${'-'.repeat(HEAD_FILLER)}TAIL${'-'.repeat(TAIL_FILLER)}`,
    });
    await settle();

    expect(sentBody().payload.error).toBe(`HEAD${'-'.repeat(HEAD_FILLER)}`);
  });

  it('sends an empty failure message as an empty string', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });

    recordFailureShown({ surface: 'banner.track_status', message: '' });
    await settle();

    expect(sentBody().payload.message).toBe('');
  });

  it('keeps a 300-character accented message (single code units) whole', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });
    const accented = 'é'.repeat(MAX_MESSAGE_LENGTH);

    recordFailureShown({ surface: 'banner.track_status', message: accented });
    await settle();

    expect(sentBody().payload.message).toBe(accented);
  });

  it('keeps an emoji wholly inside the limit intact', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });
    const message = `${'a'.repeat(EMOJI_ROOM_LENGTH)}😀`;

    recordFailureShown({ surface: 'banner.track_status', message });
    await settle();

    expect(sentBody().payload.message).toBe(message);
  });

  it('keeps a complete surrogate pair sitting exactly at units 298-299 whole', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });
    const complete = `${'a'.repeat(PAIR_STARTS_AT_LENGTH)}😀`;

    recordFailureShown({
      surface: 'banner.track_status',
      message: `${complete}${'z'.repeat(TRAILING_FILLER)}`,
    });
    await settle();

    expect(sentBody().payload.message).toBe(complete);
  });

  it('still drops a lone high surrogate when its unit value is exactly 0xD800', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });
    const message = `${'a'.repeat(JUST_UNDER_LIMIT)}${String.fromCodePoint(ASTRAL_CODE_POINT)}${'z'.repeat(TRAILING_FILLER)}`;

    recordFailureShown({ surface: 'banner.track_status', message });
    await settle();

    const sent = String(sentBody().payload.message);
    expect(sent).toBe('a'.repeat(JUST_UNDER_LIMIT));
    expect(LONE_SURROGATE.test(sent)).toBe(false);
  });

  it('never cuts an emoji in half when a long message is trimmed', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });

    recordFailureShown({
      surface: 'banner.track_status',
      message: 'a'.repeat(JUST_UNDER_LIMIT) + '😀😀😀',
    });
    await settle();

    const sent = String(sentBody().payload.message);
    expect(sent.startsWith('a'.repeat(JUST_UNDER_LIMIT))).toBe(true);
    expect(LONE_SURROGATE.test(sent)).toBe(false);
  });

  it('never cuts an emoji in half when a long error is trimmed', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });

    recordUserAction({
      action: 'search.detail.save',
      outcome: 'failed',
      error: 'a'.repeat(JUST_UNDER_LIMIT) + '🎵🎵🎵',
    });
    await settle();

    const sent = String(sentBody().payload.error);
    expect(sent.startsWith('a'.repeat(JUST_UNDER_LIMIT))).toBe(true);
    expect(LONE_SURROGATE.test(sent)).toBe(false);
  });
});

describe('user telemetry: envelope and privacy (small flat payloads, session_id added by recordEvent)', () => {
  it('POSTs a user_action carrying only the fields the caller gave plus session_id', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });

    recordUserAction({ action: 'library.retry', outcome: 'succeeded' });
    await settle();

    const request = __http.last();
    expect(request.method).toBe('POST');
    expect(request.path).toBe('/v1/telemetry/events');
    const body = sentBody();
    expect(Object.keys(body.payload).sort()).toEqual(['action', 'outcome', 'session_id']);
    expect(typeof body.payload.session_id).toBe('string');
  });

  it('POSTs a failure_shown carrying only surface, message and session_id when no track is named', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });

    recordFailureShown({ surface: 'alert.delete_track', message: 'could not delete' });
    await settle();

    const body = sentBody();
    expect(body.type).toBe('failure_shown');
    expect(Object.keys(body.payload).sort()).toEqual(['message', 'session_id', 'surface']);
  });

  it('sends a failed user_action with every optional field populated and flat', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });

    recordUserAction({
      action: 'search.detail.save',
      outcome: 'failed',
      trackId: asTrackId('t-9'),
      status: 503,
      correlationId: 'corr-9',
      error: 'service unavailable',
    });
    await settle();

    const body = sentBody();
    expect(body.type).toBe('user_action');
    expect(body.payload).toEqual({
      action: 'search.detail.save',
      outcome: 'failed',
      track_id: asTrackId('t-9'),
      status: 503,
      error: 'service unavailable',
      session_id: expect.any(String),
    });
    expect(body.correlation_id).toBe('corr-9');
  });
});

describe('user telemetry: errors are swallowed (fire-and-forget, never throws)', () => {
  function collectUnhandled(): UnhandledCollector {
    const reasons: unknown[] = [];
    function onUnhandled(reason: unknown): void {
      reasons.push(reason);
    }
    process.on('unhandledRejection', onUnhandled);
    return { reasons, stop: () => process.off('unhandledRejection', onUnhandled) };
  }

  async function flushMacrotasks(): Promise<void> {
    await settle();
    await flushPromises();
    await flushPromises();
  }

  it('does not throw when reading the stored session fails', async () => {
    secureStoreDouble.failNext('get', new Error('session store exploded'));
    const unhandled = collectUnhandled();

    expect(() => recordUserAction({ action: 'library.retry', outcome: 'tapped' })).not.toThrow();
    expect(() =>
      recordFailureShown({ surface: 'banner.track_status', message: 'boom' }),
    ).not.toThrow();
    await flushMacrotasks();

    unhandled.stop();
    expect(unhandled.reasons).toEqual([]);
  });

  it('leaves no unhandled rejection when the request fails at the transport', async () => {
    __http.fail(EVENT_ROUTES, __http.transportError());
    const unhandled = collectUnhandled();

    recordUserAction({ action: 'library.retry', outcome: 'tapped' });
    recordFailureShown({ surface: 'banner.track_status', message: 'boom' });
    await flushMacrotasks();

    unhandled.stop();
    expect(unhandled.reasons).toEqual([]);
  });

  it('leaves no unhandled rejection when the server answers 500', async () => {
    __http.reply(EVENT_ROUTES, { status: 500 });
    const unhandled = collectUnhandled();

    recordUserAction({ action: 'search.detail.save', outcome: 'failed', status: 500 });
    recordFailureShown({ surface: 'alert.delete_track', message: 'boom' });
    await flushMacrotasks();

    unhandled.stop();
    expect(unhandled.reasons).toEqual([]);
    expect(__http.requests.length).toBe(EXPECTED_REQUESTS);
  });
});
