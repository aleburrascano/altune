import { StrictMode } from 'react';
import { render, screen } from '@testing-library/react';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import { AuthLinkScreen } from '@features/account';
import type { LinkKind } from '@features/account/core/authLink';
import { AuthProvider } from '@shared/auth';
import type { LinkReply } from '@shared/auth';
import { tokenBodyFactory } from '@testing/factories';
import { deferred, fakeAuthSource } from '@testing/fakeAuthSource';
import type { FakeAuthSource } from '@testing/fakeAuthSource';

const LANDED: LinkReply = { ok: true, session: tokenBodyFactory.build() };

function Where() {
  const location = useLocation();
  return <p data-testid="where">{`${location.pathname}|${JSON.stringify(location.state)}`}</p>;
}

function renderLink(fake: FakeAuthSource, kind: LinkKind, entry: string) {
  render(
    <StrictMode>
      <AuthProvider source={fake.source}>
        <MemoryRouter initialEntries={[entry]}>
          <Routes>
            <Route path="/link" element={<AuthLinkScreen kind={kind} />} />
            <Route path="*" element={<Where />} />
          </Routes>
        </MemoryRouter>
      </AuthProvider>
    </StrictMode>,
  );
}

describe('AuthLinkScreen', () => {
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

    expect(await screen.findByTestId('where')).toHaveTextContent(
      '/reset-password|{"recovery":true}',
    );
    expect(fake.verifies).toEqual([{ type: 'recovery', tokenHash: 'h1' }]);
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
});
