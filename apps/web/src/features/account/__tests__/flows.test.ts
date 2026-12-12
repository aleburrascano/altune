import type { OAuthJourneyStore, PendingOAuth } from '@features/account';
import { createAccountFlows } from '@features/account';
import type { LinkRun } from '@features/account/ports/accountFlows';
import type { AuthSource, SignInReply } from '@shared/auth';
import { AuthApiError } from '@shared/auth';
import {
  beginOauthStarted,
  beginPasswordSubmitted,
  beginRecoverSubmitted,
  beginSigninSubmitted,
  beginSignupSubmitted,
} from '@shared/telemetry';
import { tokenBodyFactory } from '@testing/factories';
import { deferred, fakeAuthSource } from '@testing/fakeAuthSource';
import type { RecordingTelemetry } from '@testing/telemetryFakes';
import { eventTypes, recordingTelemetry } from '@testing/telemetryFakes';
import { describe, expect, it, vi } from 'vitest';

const SIGN_OUT_WAIT_MS = 2000;
const STATUS_SERVER_ERROR = 500;

const ONE_HOUR_S = 3600;
const FAR_FUTURE_EXPIRY_S = 4_102_444_800;
const SIGNED_IN: SignInReply = {
  ok: true,
  session: tokenBodyFactory.build({
    access_token: 'access-1',
    expires_in: ONE_HOUR_S,
    expires_at: FAR_FUTURE_EXPIRY_S,
  }),
};
const CREDENTIALS = { email: 'a@altune.test', password: 'Pw1!pw1!' };

function memoryStore(): OAuthJourneyStore {
  let held: PendingOAuth | null = null;
  return {
    save: (pending) => {
      held = pending;
      return Promise.resolve();
    },
    take: () => {
      const taken = held;
      held = null;
      return Promise.resolve(taken);
    },
  };
}

function rig(script: Parameters<typeof fakeAuthSource>[0] = {}, source?: AuthSource) {
  const recorded = recordingTelemetry();
  const fake = fakeAuthSource(script);
  const flows = createAccountFlows(
    { source: source ?? fake.source, telemetry: recorded.telemetry },
    memoryStore(),
  );
  return { recorded, fake, flows };
}

function payloadOf(recorded: RecordingTelemetry, type: string): unknown {
  return recorded.events.find((event) => event.type === type)?.payload;
}

describe('the events of the sign-in flow', () => {
  it('[sign-in.form.submit] ends the journey with session_established on one correlation id', async () => {
    const { recorded, flows } = rig({ signIn: () => Promise.resolve(SIGNED_IN) });
    const started = beginSigninSubmitted(recorded.telemetry.journeyEnv);
    recorded.telemetry.record(started.event);

    const answer = await flows.signIn(started.journey, CREDENTIALS);

    expect(answer.ok).toBe(true);
    expect(eventTypes(recorded)).toEqual(['signin_submitted', 'session_established']);
    expect(payloadOf(recorded, 'session_established')).toHaveProperty('token_request_ms');
    expect(new Set(recorded.events.map((event) => event.correlation_id)).size).toBe(1);
  });

  it('shows a wrong password as failure_shown with its cause and sends no session', async () => {
    const { recorded, flows } = rig({
      signIn: () => Promise.resolve({ ok: false, reason: 'invalid_credentials' }),
    });
    const started = beginSigninSubmitted(recorded.telemetry.journeyEnv);

    const answer = await flows.signIn(started.journey, CREDENTIALS);

    expect(answer.ok).toBe(false);
    expect(eventTypes(recorded)).toEqual(['failure_shown']);
    expect(payloadOf(recorded, 'failure_shown')).toMatchObject({
      area: 'signin',
      cause: 'invalid_credentials',
      reason_matches_cause: true,
    });
  });
});

describe('the events of the sign-up flow', () => {
  it('reports the mail handed over and the result', async () => {
    const { recorded, flows } = rig({
      signUp: () => Promise.resolve({ ok: true, outcome: 'awaiting-confirmation' }),
    });
    const started = beginSignupSubmitted(recorded.telemetry.journeyEnv);

    await flows.signUp(started.journey, CREDENTIALS);

    expect(eventTypes(recorded)).toEqual([
      'mail_request_sent',
      'mail_handoff_reported',
      'signup_result',
    ]);
    expect(payloadOf(recorded, 'mail_handoff_reported')).toMatchObject({ accepted: true });
  });

  it('says the mail was not accepted when the network failed, and shows the failure', async () => {
    const { recorded, flows } = rig({
      signUp: () => Promise.resolve({ ok: false, reason: 'network' }),
    });
    const started = beginSignupSubmitted(recorded.telemetry.journeyEnv);

    await flows.signUp(started.journey, CREDENTIALS);

    expect(eventTypes(recorded)).toEqual([
      'mail_request_sent',
      'mail_handoff_reported',
      'failure_shown',
    ]);
    expect(payloadOf(recorded, 'mail_handoff_reported')).toMatchObject({ accepted: false });
    expect(payloadOf(recorded, 'failure_shown')).toMatchObject({ area: 'signup' });
  });
});

describe('the events of the password recovery flow', () => {
  it('reports the mail and the check-email notice', async () => {
    const { recorded, flows } = rig({ reset: () => Promise.resolve({ ok: true }) });
    const started = beginRecoverSubmitted(recorded.telemetry.journeyEnv);

    await flows.recover(started.journey, 'a@altune.test');

    expect(eventTypes(recorded)).toEqual([
      'mail_request_sent',
      'mail_handoff_reported',
      'check_email_notice_shown',
    ]);
  });

  it('shows a recover failure when the request is refused', async () => {
    const { recorded, flows } = rig({
      reset: () => Promise.resolve({ ok: false, reason: 'unknown' }),
    });
    const started = beginRecoverSubmitted(recorded.telemetry.journeyEnv);

    await flows.recover(started.journey, 'a@altune.test');

    expect(eventTypes(recorded)).toEqual([
      'mail_request_sent',
      'mail_handoff_reported',
      'failure_shown',
    ]);
    expect(payloadOf(recorded, 'failure_shown')).toMatchObject({ area: 'recover' });
  });

  it('ends the reset with session_established, then reports the other sessions ended', async () => {
    const { recorded, flows } = rig({ updatePassword: () => Promise.resolve({ ok: true }) });
    const started = beginPasswordSubmitted(recorded.telemetry.journeyEnv);

    const answer = await flows.resetPassword(started.journey, 'Pw1!pw1!');

    expect(answer).toEqual({ ok: true, done: true });
    expect(eventTypes(recorded)).toEqual([
      'session_established',
      'password_updated',
      'others_revoke_finished',
    ]);
    expect(payloadOf(recorded, 'others_revoke_finished')).toMatchObject({ others_revoked: true });
  });
});

describe('the events of the OAuth and emailed link flows', () => {
  it('finishes an OAuth start that the browser could not open', async () => {
    const { recorded, flows } = rig({
      oauth: () => Promise.resolve({ ok: false, reason: 'unknown' }),
    });
    const started = beginOauthStarted(recorded.telemetry.journeyEnv);

    await flows.startOAuth(started.journey, 'signin');

    expect(eventTypes(recorded)).toEqual(['oauth_finished', 'failure_shown']);
    expect(payloadOf(recorded, 'oauth_finished')).toMatchObject({
      signed_in: false,
      failure_cause: 'browser_unavailable',
    });
  });

  it('reports a landed emailed link as opened and shown', async () => {
    const { recorded, flows } = rig();
    const run: LinkRun = {
      kind: 'confirm',
      intent: { kind: 'code', flow: 'confirm', code: 'c1' },
      completer: { complete: () => Promise.resolve('landed') },
      parseMs: 3,
    };

    await flows.openLink(run);

    expect(eventTypes(recorded)).toEqual(['auth_link_opened', 'link_outcome_shown']);
    expect(payloadOf(recorded, 'link_outcome_shown')).toMatchObject({
      outcome: 'signed_in',
      parse_link_ms: 3,
    });
  });

  it('reports a landed OAuth return with its session and the finished journey', async () => {
    const { recorded, flows } = rig();
    const run: LinkRun = {
      kind: 'oauth',
      intent: { kind: 'code', flow: 'oauth', code: 'c1' },
      completer: { complete: () => Promise.resolve('landed') },
      parseMs: 3,
    };

    await flows.openLink(run);

    expect(eventTypes(recorded)).toEqual([
      'auth_link_opened',
      'oauth_returned',
      'link_outcome_shown',
      'session_established',
    ]);
  });

  it('shows a refused link as a link failure', async () => {
    const { recorded, flows } = rig();
    const run: LinkRun = {
      kind: 'recovery',
      intent: { kind: 'refused', errorCode: 'otp_expired', description: null },
      completer: { complete: () => Promise.resolve('refused') },
      parseMs: 1,
    };

    await flows.openLink(run);

    expect(eventTypes(recorded)).toEqual([
      'auth_link_opened',
      'failure_shown',
      'link_outcome_shown',
    ]);
    expect(payloadOf(recorded, 'link_outcome_shown')).toMatchObject({
      outcome: 'failed',
      failure_shown: true,
    });
  });
});

describe('the events of signing out', () => {
  it('sends signout_confirmed at the prompt and flushes signout_finished before the local session ends', async () => {
    const recorded = recordingTelemetry();
    const order: string[] = [];
    const fake = fakeAuthSource();
    const source: AuthSource = {
      ...fake.source,
      signOut: async (options) => {
        await options?.beforeLocalEnd?.();
        order.push('local session ended');
        return { error: null };
      },
    };
    const flushing = {
      ...recorded.telemetry,
      flush: () => {
        order.push(`flushed after ${eventTypes(recorded).join(',')}`);
        return Promise.resolve();
      },
    };
    const flows = createAccountFlows({ source, telemetry: flushing }, memoryStore());

    const journeys = flows.beginSignOut();
    const done = await flows.signOut(journeys);

    expect(done).toBe(true);
    expect(eventTypes(recorded)).toEqual([
      'signout_confirmed',
      'signout_finished',
      'signed_out_screen_shown',
    ]);
    expect(order).toEqual([
      'flushed after signout_confirmed',
      'flushed after signout_confirmed,signout_finished',
      'local session ended',
    ]);
    expect(payloadOf(recorded, 'signout_finished')).toMatchObject({ signed_out: true });
  });

  it('signs out anyway when the outbox cannot be sent in time', async () => {
    vi.useFakeTimers();
    const recorded = recordingTelemetry();
    const ended: string[] = [];
    const fake = fakeAuthSource();
    const source: AuthSource = {
      ...fake.source,
      signOut: async (options) => {
        await options?.beforeLocalEnd?.();
        ended.push('local session ended');
        return { error: null };
      },
    };
    const stuck = deferred<void>();
    const flows = createAccountFlows(
      { source, telemetry: { ...recorded.telemetry, flush: () => stuck.promise } },
      memoryStore(),
    );

    const done = flows.signOut(flows.beginSignOut());
    await vi.advanceTimersByTimeAsync(SIGN_OUT_WAIT_MS);

    expect(await done).toBe(true);
    expect(ended).toEqual(['local session ended']);
    vi.useRealTimers();
  });

  it('finishes a refused sign-out as not signed out and sends no signed-out screen', async () => {
    const { recorded, flows } = rig({
      signOut: () =>
        Promise.resolve({
          error: new AuthApiError('AuthApiError', 'refused', STATUS_SERVER_ERROR, undefined),
        }),
    });

    const journeys = flows.beginSignOut();
    const done = await flows.signOut(journeys);

    expect(done).toBe(false);
    expect(eventTypes(recorded)).toEqual(['signout_confirmed', 'signout_finished']);
    expect(payloadOf(recorded, 'signout_finished')).toMatchObject({ signed_out: false });
  });
});
