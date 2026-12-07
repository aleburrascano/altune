import { render, screen } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import { AuthProvider } from '@shared/auth';
import type { CurrentSession } from '@shared/auth';
import { AddToPlaylistSheet, LibraryProvider } from '@features/library';
import { PlayerProvider } from '@features/playback';
import { SearchProvider } from '@features/search';
import { AppRoutes } from '@/web/view/AppRoutes';
import { tokenBodyFactory } from '@testing/factories';
import { fakeAuthSource, signedOutRead } from '@testing/fakeAuthSource';
import type { FakeAuthSource } from '@testing/fakeAuthSource';
import { fakeLibraryPorts } from '@testing/libraryFakes';
import { fakePlayer } from '@testing/fakePlayer';
import { fakeSearchPorts } from '@testing/searchFakes';
import { ShellProviders } from '@testing/shellProviders';

function signedInRead(): Promise<CurrentSession> {
  return Promise.resolve({ session: tokenBodyFactory.build(), error: null });
}

function renderAt(path: string, fake: FakeAuthSource) {
  render(
    <AuthProvider source={fake.source}>
      <QueryClientProvider client={new QueryClient()}>
        <ShellProviders>
          <PlayerProvider player={fakePlayer()}>
            <LibraryProvider ports={fakeLibraryPorts()}>
              <SearchProvider ports={fakeSearchPorts()} playlistSheet={AddToPlaylistSheet}>
                <MemoryRouter initialEntries={[path]}>
                  <AppRoutes />
                </MemoryRouter>
              </SearchProvider>
            </LibraryProvider>
          </PlayerProvider>
        </ShellProviders>
      </QueryClientProvider>
    </AuthProvider>,
  );
}

describe('the account routes', () => {
  it.each([
    ['/sign-up', 'Create your account'],
    ['/forgot-password', 'Reset your password'],
  ])('shows %s to a signed-out person', async (path, heading) => {
    renderAt(path, fakeAuthSource({ session: signedOutRead() }));

    expect(await screen.findByRole('heading', { name: heading })).toBeInTheDocument();
  });

  it.each(['/sign-up', '/forgot-password'])('sends a signed-in person at %s home', async (path) => {
    renderAt(path, fakeAuthSource({ session: signedInRead() }));

    expect(await screen.findByRole('heading', { name: 'Home' })).toBeInTheDocument();
  });

  it('sends a signed-out person at the reset page to sign in', async () => {
    renderAt('/reset-password', fakeAuthSource({ session: signedOutRead() }));

    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
  });

  it('refuses the reset page to a signed-in person who did not come from a reset link', async () => {
    renderAt('/reset-password', fakeAuthSource({ session: signedInRead() }));

    expect(
      await screen.findByRole('heading', { name: "This link isn't valid" }),
    ).toBeInTheDocument();
  });

  it.each(['/auth/callback', '/auth/confirm', '/auth/recovery'])(
    'shows %s to a signed-out person, who is not sent to sign in before the link is spent',
    async (path) => {
      renderAt(path, fakeAuthSource({ session: signedOutRead() }));

      expect(
        await screen.findByRole('heading', { name: "This link didn't work" }),
      ).toBeInTheDocument();
    },
  );
});
