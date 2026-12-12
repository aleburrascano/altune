import { AuthLinkScreen } from '@features/account';
import { renderAccount } from '@features/account/__tests__/renderAccount';
import type { LinkKind } from '@features/account/core/authLink';
import type { LinkReply } from '@shared/auth';
import { AccountTestBed } from '@testing/AccountTestBed';
import { expectAccessible } from '@testing/axe';
import { tokenBodyFactory } from '@testing/factories';
import type { FakeAuthSource } from '@testing/fakeAuthSource';
import { deferred, fakeAuthSource } from '@testing/fakeAuthSource';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { render, screen } from '@testing-library/react';
import { StrictMode } from 'react';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';
import { describe, expect, it } from 'vitest';

const RESET_PAGE_OPENED_NOW = /\/reset-password\|\{"recovery":true,"openedAt":\d+\}/;
const LANDED: LinkReply = { ok: true, session: tokenBodyFactory.build() };

function Where() {
  const location = useLocation();
  return <p data-testid="where">{`${location.pathname}|${JSON.stringify(location.state)}`}</p>;
}

function renderLink(fake: FakeAuthSource, kind: LinkKind, entry: string) {
  render(
    <StrictMode>
      <AccountTestBed source={fake.source}>
        <MemoryRouter initialEntries={[entry]}>
          <Routes>
            <Route path="/link" element={<AuthLinkScreen kind={kind} />} />
            <Route path="*" element={<Where />} />
          </Routes>
        </MemoryRouter>
      </AccountTestBed>
    </StrictMode>,
  );
}

describe('AuthLinkScreen', () => {
  it('a11y: the pending link page has no axe violations', async () => {
    const reply = deferred<LinkReply>();
    renderLink(
      fakeAuthSource({ exchange: () => reply.promise }),
      'recovery',
      '/link?code=fixture-code',
    );
    await screen.findByText('Checking your reset link…');

    await expectAccessible();
  });

  it('a11y: the failed link page has no axe violations', async () => {
    renderLink(
      fakeAuthSource({ exchange: () => Promise.resolve({ ok: false, reason: 'unknown' }) }),
      'recovery',
      '/link?code=spent',
    );
    await screen.findByRole('heading', { name: "This link didn't work" });

    await expectAccessible();
  });

  it('shows that it is working while the link is spent', () => {
    const reply = deferred<LinkReply>();
    renderLink(
      fakeAuthSource({ verify: () => reply.promise }),
      'recovery',
      '/link?token_hash=h1&type=recovery',
    );

    expect(screen.getByRole('status')).toHaveTextContent('Checking your reset link…');
  });

  it('spends a recovery link once, even when the page draws twice, and opens the reset page', async () => {
    const fake = fakeAuthSource({ verify: () => Promise.resolve(LANDED) });

    renderLink(fake, 'recovery', '/link?token_hash=h1&type=recovery');

    expect(await screen.findByTestId('where')).toHaveTextContent(RESET_PAGE_OPENED_NOW);
    expect(fake.verifies).toEqual([{ type: 'recovery', tokenHash: 'h1' }]);
  });

  it('spends the auth code on a recovery link once, even when the page draws twice, and opens the reset page', async () => {
    const fake = fakeAuthSource({ exchange: () => Promise.resolve(LANDED) });

    renderLink(fake, 'recovery', '/link?code=rc1');

    expect(await screen.findByTestId('where')).toHaveTextContent(RESET_PAGE_OPENED_NOW);
    expect(fake.exchanges).toEqual(['rc1']);
    expect(fake.verifies).toHaveLength(0);
  });

  it('spends the auth code on a confirm link and goes home', async () => {
    const fake = fakeAuthSource({ exchange: () => Promise.resolve(LANDED) });

    renderLink(fake, 'confirm', '/link?code=cc1');

    expect(await screen.findByTestId('where')).toHaveTextContent('/|null');
    expect(fake.exchanges).toEqual(['cc1']);
  });

  it.each(['recovery', 'confirm'] as const)(
    'says a spent %s code did not work and does not open the next page',
    async (kind) => {
      const fake = fakeAuthSource({
        exchange: () => Promise.resolve({ ok: false, reason: 'unknown' }),
      });

      renderLink(fake, kind, '/link?code=spent');

      expect(
        await screen.findByRole('heading', { name: "This link didn't work" }),
      ).toBeInTheDocument();
      expect(screen.getByRole('alert')).toHaveTextContent('expired or already been used');
      expect(screen.queryByTestId('where')).not.toBeInTheDocument();
    },
  );

  it('says the server could not be reached when the code exchange had no network', async () => {
    const fake = fakeAuthSource({
      exchange: () => Promise.resolve({ ok: false, reason: 'network' }),
    });

    renderLink(fake, 'recovery', '/link?code=rc1');

    expect(await screen.findByRole('alert')).toHaveTextContent('could not reach the server');
  });

  it('shows the cause the server redirected an OAuth callback with, as plain text', async () => {
    const fake = fakeAuthSource();

    renderLink(
      fake,
      'oauth',
      '/link?error=access_denied&error_code=bad_oauth_state&error_description=%3Cb%3Ebad%3C%2Fb%3E+state',
    );

    expect(await screen.findByRole('alert')).toHaveTextContent('<b>bad</b> state');
    expect(screen.getByRole('alert').querySelector('b')).toBeNull();
    expect(fake.exchanges).toHaveLength(0);
  });

  it('words a closed sign-up on the callback', async () => {
    renderLink(
      fakeAuthSource(),
      'oauth',
      '/link?error=access_denied&error_code=signup_disabled&error_description=Signups+not+allowed',
    );

    expect(await screen.findByRole('alert')).toHaveTextContent('Sign-ups are closed right now.');
  });

  it('confirms an email read from the fragment and goes home', async () => {
    const fake = fakeAuthSource({ verify: () => Promise.resolve(LANDED) });

    renderLink(fake, 'confirm', '/link#token_hash=h2&type=signup');

    expect(await screen.findByTestId('where')).toHaveTextContent('/|null');
    expect(fake.verifies).toEqual([{ type: 'signup', tokenHash: 'h2' }]);
  });

  it('exchanges an OAuth code once and goes home', async () => {
    const fake = fakeAuthSource({ exchange: () => Promise.resolve(LANDED) });

    renderLink(fake, 'oauth', '/link?code=c1');

    expect(await screen.findByTestId('where')).toHaveTextContent('/|null');
    expect(fake.exchanges).toEqual(['c1']);
  });

  it('removes the credential from the address bar', async () => {
    const fake = fakeAuthSource({ exchange: () => Promise.resolve(LANDED) });
    window.history.replaceState(null, '', '/link?code=c1');

    renderLink(fake, 'oauth', '/link?code=c1');
    await screen.findByTestId('where');

    expect(window.location.search).toBe('');
  });

  it.each([
    [
      'a spent or expired link',
      { ok: false, reason: 'unknown' },
      'It may have expired or already been used.',
    ],
    [
      'a rate limit',
      { ok: false, reason: 'too_many_attempts' },
      'It may have expired or already been used.',
    ],
    ['no network', { ok: false, reason: 'network' }, 'We could not reach the server.'],
  ] as const)('says honestly what happened for %s', async (_label, reply, text) => {
    renderLink(
      fakeAuthSource({ verify: () => Promise.resolve(reply) }),
      'recovery',
      '/link?token_hash=h1&type=recovery',
    );

    expect(
      await screen.findByRole('heading', { name: "This link didn't work" }),
    ).toBeInTheDocument();
    expect(screen.getByRole('alert')).toHaveTextContent(text);
    expect(screen.getByRole('link', { name: 'Back to sign in' })).toHaveAttribute(
      'href',
      '/sign-in',
    );
  });

  it('says the link did not work when it carries nothing to spend, without calling the server', async () => {
    const fake = fakeAuthSource();

    renderLink(fake, 'oauth', '/link');

    expect(
      await screen.findByRole('heading', { name: "This link didn't work" }),
    ).toBeInTheDocument();
    expect(fake.exchanges).toHaveLength(0);
  });

  it('says the link did not work when the server call throws', async () => {
    const fake = fakeAuthSource({ exchange: () => Promise.reject(new Error('boom')) });

    renderLink(fake, 'oauth', '/link?code=c1');

    expect(
      await screen.findByRole('heading', { name: "This link didn't work" }),
    ).toBeInTheDocument();
  });

  it('[auth-links.failure.leave] records the action when the person leaves a failed link', async () => {
    const recorded = recordingTelemetry();
    const user = renderAccount(
      fakeAuthSource({ exchange: () => Promise.resolve({ ok: false, reason: 'unknown' }) }),
      <AuthLinkScreen kind="recovery" />,
      '/screen?code=spent',
      recorded.telemetry,
    );

    await user.click(await screen.findByRole('link', { name: 'Back to sign in' }));

    expect(performedActions(recorded)).toEqual([{ action: 'auth-links.failure.leave' }]);
  });
});
