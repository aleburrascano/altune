import { describe, expect, it } from 'vitest';
import { AuthApiError } from '@shared/auth';
import type { LinkReply } from '@shared/auth';
import type { LinkIntent } from '@features/account/core/authLink';
import { createLinkCompleter } from '@features/account/core/linkCompleter';
import { tokenBodyFactory } from '@testing/factories';
import { deferred, fakeAuthSource } from '@testing/fakeAuthSource';
import type { CurrentSession } from '@shared/auth';

const RECOVERY: LinkIntent = {
  kind: 'hash',
  flow: 'recovery',
  type: 'recovery',
  tokenHash: 'hash-1',
};
const CONFIRM: LinkIntent = { kind: 'hash', flow: 'confirm', type: 'signup', tokenHash: 'hash-2' };
const OAUTH: LinkIntent = { kind: 'code', flow: 'oauth', code: 'code-1' };
const RECOVERY_CODE: LinkIntent = { kind: 'code', flow: 'recovery', code: 'code-2' };
const CONFIRM_CODE: LinkIntent = { kind: 'code', flow: 'confirm', code: 'code-3' };
const LANDED: LinkReply = { ok: true, session: tokenBodyFactory.build() };
const SIGNED_IN_READ: CurrentSession = { session: tokenBodyFactory.build(), error: null };

describe('createLinkCompleter', () => {
  it('spends a recovery link once and lands', async () => {
    const fake = fakeAuthSource({ verify: () => Promise.resolve(LANDED) });

    const outcome = await createLinkCompleter(fake.source).complete(RECOVERY);

    expect(outcome).toBe('landed');
    expect(fake.verifies).toEqual([{ type: 'recovery', tokenHash: 'hash-1' }]);
  });

  it('exchanges an OAuth code and does not need to read the session first', async () => {
    const fake = fakeAuthSource({ exchange: () => Promise.resolve(LANDED) });

    expect(await createLinkCompleter(fake.source).complete(OAUTH)).toBe('landed');
    expect(fake.exchanges).toEqual(['code-1']);
  });

  it.each([
    ['recovery', RECOVERY_CODE, 'code-2'],
    ['confirm', CONFIRM_CODE, 'code-3'],
  ] as const)(
    'exchanges the auth code of a %s link with the stored verifier',
    async (_kind, intent, code) => {
      const fake = fakeAuthSource({ exchange: () => Promise.resolve(LANDED) });

      expect(await createLinkCompleter(fake.source).complete(intent)).toBe('landed');
      expect(fake.exchanges).toEqual([code]);
      expect(fake.verifies).toHaveLength(0);
    },
  );

  it.each([
    ['a spent code', { ok: false, reason: 'unknown' }, 'refused'],
    ['a rate limit', { ok: false, reason: 'too_many_attempts' }, 'refused'],
    ['no network', { ok: false, reason: 'network' }, 'unreachable'],
  ] as const)('words %s on a recovery code as %s', async (_label, reply, expected) => {
    const fake = fakeAuthSource({ exchange: () => Promise.resolve(reply) });

    expect(await createLinkCompleter(fake.source).complete(RECOVERY_CODE)).toBe(expected);
  });

  it('does not spend a recovery or confirm code for someone who is already signed in', async () => {
    const fake = fakeAuthSource({ session: Promise.resolve(SIGNED_IN_READ) });
    const completer = createLinkCompleter(fake.source);

    expect(await completer.complete(RECOVERY_CODE)).toBe('refused');
    expect(await completer.complete(CONFIRM_CODE)).toBe('refused');
    expect(fake.exchanges).toHaveLength(0);
  });

  it('spends a recovery code once when it is delivered twice, and does not fail the second', async () => {
    const reply = deferred<LinkReply>();
    const fake = fakeAuthSource({ exchange: () => reply.promise });
    const completer = createLinkCompleter(fake.source);

    const first = completer.complete(RECOVERY_CODE);
    const second = completer.complete(RECOVERY_CODE);
    reply.resolve(LANDED);

    expect(await Promise.all([first, second])).toEqual(['landed', 'landed']);
    expect(await completer.complete(RECOVERY_CODE)).toBe('landed');
    expect(fake.exchanges).toHaveLength(1);
  });

  it('refuses a link the server redirected with an error, without calling the server', async () => {
    const fake = fakeAuthSource();

    const outcome = await createLinkCompleter(fake.source).complete({
      kind: 'refused',
      errorCode: 'access_denied',
      description: null,
    });

    expect(outcome).toBe('refused');
    expect(fake.exchanges).toHaveLength(0);
  });

  it('does not spend a confirm link for someone who is already signed in', async () => {
    const fake = fakeAuthSource({ session: Promise.resolve(SIGNED_IN_READ) });

    expect(await createLinkCompleter(fake.source).complete(CONFIRM)).toBe('refused');
    expect(fake.verifies).toHaveLength(0);
  });

  it.each([
    ['a spent link', { ok: false, reason: 'unknown' }, 'refused'],
    ['a rate limit', { ok: false, reason: 'too_many_attempts' }, 'refused'],
    ['no network', { ok: false, reason: 'network' }, 'unreachable'],
  ] as const)('words %s as %s', async (_label, reply, expected) => {
    const fake = fakeAuthSource({ verify: () => Promise.resolve(reply) });

    expect(await createLinkCompleter(fake.source).complete(RECOVERY)).toBe(expected);
  });

  it('says unreachable when the session read itself could not reach the server', async () => {
    const fake = fakeAuthSource({
      session: Promise.resolve({
        session: null,
        error: new AuthApiError('AuthRetryableFetchError', 'Failed to fetch', 0, undefined),
      }),
    });

    expect(await createLinkCompleter(fake.source).complete(RECOVERY)).toBe('unreachable');
  });

  it('refuses a link with nothing to spend without calling the server', async () => {
    const fake = fakeAuthSource();

    const outcome = await createLinkCompleter(fake.source).complete({
      kind: 'invalid',
      cause: 'no_spendable_credential',
    });

    expect(outcome).toBe('refused');
    expect(fake.exchanges).toHaveLength(0);
  });

  it('refuses, and does not throw, when the server call throws', async () => {
    const fake = fakeAuthSource({ exchange: () => Promise.reject(new Error('boom')) });

    expect(await createLinkCompleter(fake.source).complete(OAUTH)).toBe('refused');
  });

  it('spends a credential once when it is delivered twice at the same time', async () => {
    const reply = deferred<LinkReply>();
    const fake = fakeAuthSource({ verify: () => reply.promise });
    const completer = createLinkCompleter(fake.source);

    const first = completer.complete(RECOVERY);
    const second = completer.complete(RECOVERY);
    reply.resolve(LANDED);

    expect(await Promise.all([first, second])).toEqual(['landed', 'landed']);
    expect(fake.verifies).toHaveLength(1);
  });

  it('does not show a false failure when a spent link is delivered again after it worked', async () => {
    const fake = fakeAuthSource({ verify: () => Promise.resolve(LANDED) });
    const completer = createLinkCompleter(fake.source);
    await completer.complete(RECOVERY);

    expect(await completer.complete(RECOVERY)).toBe('landed');
    expect(fake.verifies).toHaveLength(1);
  });

  it('lets a link that failed be tried again', async () => {
    let calls = 0;
    const fake = fakeAuthSource({
      verify: () => {
        calls += 1;
        return Promise.resolve<LinkReply>(calls === 1 ? { ok: false, reason: 'network' } : LANDED);
      },
    });
    const completer = createLinkCompleter(fake.source);

    expect(await completer.complete(RECOVERY)).toBe('unreachable');
    expect(await completer.complete(RECOVERY)).toBe('landed');
  });
});
