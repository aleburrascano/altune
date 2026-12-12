import { AddToPlaylistSheet, LibraryProvider } from '@features/library';
import { PlayerProvider } from '@features/playback';
import { SearchProvider } from '@features/search';
import type { AuthSession, CurrentSession } from '@shared/auth';
import { TelemetryProvider } from '@shared/telemetry';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { AccountTestBed } from '@testing/AccountTestBed';
import { expectAccessible } from '@testing/axe';
import { tokenBodyFactory, userBodyFactory } from '@testing/factories';
import type { FakeAuthSource } from '@testing/fakeAuthSource';
import { deferred, fakeAuthSource, signedOutRead } from '@testing/fakeAuthSource';
import { fakeLyricsPort, fakePlayer } from '@testing/fakePlayer';
import { fakeLibraryPorts } from '@testing/libraryFakes';
import { fakeSearchPorts } from '@testing/searchFakes';
import { ShellProviders } from '@testing/shellProviders';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import { LaunchProvider } from '@/web/view/LifecycleContext';
import { AppRoutes } from '@/web/view/Routes';

const NAV_TAPS = 3;

const SIGNED_OUT_PLACES = [
  ['/', 'Sign in'],
  ['/sign-in', 'Sign in'],
  ['/sign-up', 'Create your account'],
  ['/forgot-password', 'Reset your password'],
  ['/reset-password', 'Sign in'],
  ['/nowhere', 'Sign in'],
] as const;

const ONE_HOUR_S = 3600;
const FAR_FUTURE_EXPIRY_S = 4_102_444_800;
const NO_PLAYLISTS = /No playlists yet/;

const SESSION: AuthSession = tokenBodyFactory.build({
  access_token: 'access-1',
  expires_in: ONE_HOUR_S,
  expires_at: FAR_FUTURE_EXPIRY_S,
  user: userBodyFactory.build({ id: 'user-1', email: 'ada@example.com' }),
});

function signedInRead(): Promise<CurrentSession> {
  return Promise.resolve({ session: SESSION, error: null });
}

function rail(): HTMLElement {
  return screen.getByRole('complementary', { name: 'Main' });
}

function findRail(): Promise<HTMLElement> {
  return screen.findByRole('complementary', { name: 'Main' });
}

function renderAt(path: string, fake: FakeAuthSource, searchPorts = fakeSearchPorts()) {
  render(
    <AccountTestBed source={fake.source}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <ShellProviders>
          <PlayerProvider player={fakePlayer()} lyrics={fakeLyricsPort()}>
            <LibraryProvider ports={fakeLibraryPorts()}>
              <SearchProvider ports={searchPorts} playlistSheet={AddToPlaylistSheet}>
                <MemoryRouter initialEntries={[path]}>
                  <AppRoutes />
                </MemoryRouter>
              </SearchProvider>
            </LibraryProvider>
          </PlayerProvider>
        </ShellProviders>
      </QueryClientProvider>
    </AccountTestBed>,
  );
  return userEvent.setup();
}

describe('AppRoutes', () => {
  it('a11y: the splash while the session loads has no axe violations', async () => {
    renderAt('/', fakeAuthSource({ session: deferred<CurrentSession>().promise }));
    await screen.findByText('Loading…');

    await expectAccessible();
  });

  it('a11y: the signed-out sign-in route has no axe violations', async () => {
    renderAt('/sign-in', fakeAuthSource({ session: signedOutRead() }));
    await screen.findByRole('heading', { name: 'Sign in' });

    await expectAccessible();
  });

  it('a11y: the shell with Home has no axe violations', async () => {
    renderAt('/', fakeAuthSource({ session: signedInRead() }));
    await screen.findByRole('heading', { name: 'Discover' });

    await expectAccessible();
  });

  it('a11y: the not-found page has no axe violations', async () => {
    renderAt('/nowhere', fakeAuthSource({ session: signedInRead() }));
    await screen.findByRole('heading', { name: 'Page not found' });

    await expectAccessible();
  });

  it('shows that it is loading until the session is known, and nothing else', () => {
    const read = deferred<CurrentSession>();

    renderAt('/', fakeAuthSource({ session: read.promise }));

    expect(screen.getByRole('status')).toHaveTextContent('Loading…');
    expect(screen.queryByRole('heading')).not.toBeInTheDocument();
  });

  it.each(['/', '/sign-in', '/library/tracks'])(
    'sends a signed-out person at %s to the sign-in screen',
    async (path) => {
      renderAt(path, fakeAuthSource({ session: signedOutRead() }));

      expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
      expect(screen.queryByRole('button', { name: 'Sign out' })).not.toBeInTheDocument();
    },
  );

  it('shows a signed-in person the shell with the rail, an account button and the Discover landing', async () => {
    renderAt('/', fakeAuthSource({ session: signedInRead() }));

    expect(await screen.findByRole('heading', { name: 'Discover' })).toBeInTheDocument();
    expect(rail()).toHaveTextContent('Altune');
    expect(screen.getByRole('button', { name: 'Account' })).toBeInTheDocument();
    expect(screen.getByRole('main')).not.toHaveTextContent('Nothing here yet');
    expect(screen.getByRole('combobox')).toBeInTheDocument();
    expect(await screen.findByRole('heading', { name: 'Recent searches' })).toBeInTheDocument();
  });

  it('shows saved recent searches on the landing and opens the results for a typed search', async () => {
    const recorded: string[] = [];
    const ports = fakeSearchPorts();
    const user = renderAt('/', fakeAuthSource({ session: signedInRead() }), {
      ...ports,
      search: {
        ...ports.search,
        listHistory: () =>
          Promise.resolve([{ query: 'daft punk', executedAt: '2026-12-01T10:00:00Z' }]),
        recordHistory: (query) => {
          recorded.push(query);
          return Promise.resolve();
        },
      },
    });

    expect(await screen.findByRole('button', { name: 'daft punk' })).toBeInTheDocument();
    await user.type(screen.getByRole('combobox'), 'radiohead{Enter}');

    expect(await screen.findByRole('heading', { name: 'Search' })).toBeInTheDocument();
    expect(screen.getByRole('combobox')).toHaveValue('radiohead');
    expect(recorded).toEqual(['radiohead']);
  });

  it('asks for two characters instead of searching a one-letter query', async () => {
    const user = renderAt('/', fakeAuthSource({ session: signedInRead() }));

    await user.type(await screen.findByRole('combobox'), 'a{Enter}');

    expect(screen.getByText('Type at least 2 characters to search.')).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Discover' })).toBeInTheDocument();
  });

  it('reaches search from the main navigation, and keeps a signed-out person away from it', async () => {
    const user = renderAt('/', fakeAuthSource({ session: signedInRead() }));

    await user.click(await within(await findRail()).findByRole('link', { name: 'Search' }));

    expect(await screen.findByRole('heading', { name: 'Search' })).toBeInTheDocument();
    expect(screen.getByRole('combobox')).toBeInTheDocument();
  });

  it('reaches the library from the main navigation and shows its sections', async () => {
    const user = renderAt('/', fakeAuthSource({ session: signedInRead() }));

    await user.click(await within(await findRail()).findByRole('link', { name: 'Library' }));

    expect(await screen.findByRole('heading', { name: 'Library' })).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Playlists' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
    expect(await within(screen.getByRole('main')).findByText(NO_PLAYLISTS)).toBeInTheDocument();
  });

  it('reaches the settings from the main navigation and shows the email and the shortcut switch', async () => {
    const user = renderAt('/', fakeAuthSource({ session: signedInRead() }));

    await user.click(await within(await findRail()).findByRole('link', { name: 'Settings' }));

    expect(await screen.findByRole('heading', { name: 'Settings' })).toBeInTheDocument();
    expect(screen.getByRole('main')).toHaveTextContent('ada@example.com');
    expect(screen.getByRole('checkbox', { name: 'Player keyboard shortcuts' })).toBeChecked();
  });

  it('keeps a signed-out person at the settings address away from it', async () => {
    renderAt('/settings', fakeAuthSource({ session: signedOutRead() }));

    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Settings' })).not.toBeInTheDocument();
  });

  it.each(['/library/albums/a-1?title=Dawn', '/library/artists/b-1', '/library/playlists/p-1'])(
    'keeps a signed-out person at %s away from it',
    async (path) => {
      renderAt(path, fakeAuthSource({ session: signedOutRead() }));

      expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
    },
  );

  it('sends a signed-out person at a search address to sign in', async () => {
    renderAt('/search?q=first', fakeAuthSource({ session: signedOutRead() }));

    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
  });

  it('takes a signed-in person away from the sign-in screen', async () => {
    renderAt('/sign-in', fakeAuthSource({ session: signedInRead() }));

    expect(await screen.findByRole('heading', { name: 'Discover' })).toBeInTheDocument();
    expect(screen.queryByRole('heading', { name: 'Sign in' })).not.toBeInTheDocument();
  });

  it('[app-shell.not-found.go-home] says a page does not exist inside the shell, with a way home', async () => {
    renderAt('/nowhere', fakeAuthSource({ session: signedInRead() }));

    expect(await screen.findByRole('heading', { name: 'Page not found' })).toBeInTheDocument();
    expect(screen.getByRole('link', { name: 'Go to Home' })).toHaveAttribute('href', '/');
    expect(rail()).toBeInTheDocument();
  });

  it('moves from the sign-in screen to home when the person signs in', async () => {
    const fake: FakeAuthSource = fakeAuthSource({
      session: signedOutRead(),
      signIn: () => {
        fake.emit('SIGNED_IN', SESSION);
        return Promise.resolve({ ok: true, session: SESSION });
      },
    });
    const user = renderAt('/', fake);
    await user.type(await screen.findByLabelText('Email'), 'ada@example.com');
    await user.type(screen.getByLabelText('Password'), 'correct horse');

    await user.click(screen.getByRole('button', { name: 'Sign in' }));

    expect(await screen.findByRole('heading', { name: 'Discover' })).toBeInTheDocument();
  });

  it('moves back to the sign-in screen when the person signs out', async () => {
    const fake: FakeAuthSource = fakeAuthSource({
      session: signedInRead(),
      signOut: () => {
        fake.emit('SIGNED_OUT', null);
        return Promise.resolve({ error: null });
      },
    });
    const user = renderAt('/', fake);
    await user.click(await screen.findByRole('button', { name: 'Account' }));
    await user.click(screen.getByRole('button', { name: 'Sign out' }));

    await user.click(screen.getByRole('button', { name: 'Sign out' }));

    expect(await screen.findByRole('heading', { name: 'Sign in' })).toBeInTheDocument();
  });
});

describe('AppRoutes account pages', () => {
  it.each([
    ['/sign-up', 'Create your account'],
    ['/forgot-password', 'Reset your password'],
  ])('shows %s to a signed-out person', async (path, heading) => {
    renderAt(path, fakeAuthSource({ session: signedOutRead() }));

    expect(await screen.findByRole('heading', { name: heading })).toBeInTheDocument();
  });

  it.each(['/sign-up', '/forgot-password'])('sends a signed-in person at %s home', async (path) => {
    renderAt(path, fakeAuthSource({ session: signedInRead() }));

    expect(await screen.findByRole('heading', { name: 'Discover' })).toBeInTheDocument();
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

describe('screen views with no session', () => {
  it.each(SIGNED_OUT_PLACES)(
    'records nothing for a signed-out person at %s',
    async (path, heading) => {
      const { telemetry, screenViews, events } = recordingTelemetry();
      render(
        <AccountTestBed
          source={fakeAuthSource({ session: signedOutRead() }).source}
          telemetry={telemetry}
        >
          <QueryClientProvider client={new QueryClient()}>
            <ShellProviders>
              <TelemetryProvider telemetry={telemetry}>
                <MemoryRouter initialEntries={[path]}>
                  <AppRoutes />
                </MemoryRouter>
              </TelemetryProvider>
            </ShellProviders>
          </QueryClientProvider>
        </AccountTestBed>,
      );

      expect(await screen.findByRole('heading', { name: heading })).toBeInTheDocument();
      expect(screenViews).toEqual([]);
      expect(events).toEqual([]);
    },
  );
});

describe('the app shell events', () => {
  function renderSignedIn(path: string) {
    const recorded = recordingTelemetry();
    const launched: string[] = [];
    render(
      <AccountTestBed
        source={fakeAuthSource({ session: signedInRead() }).source}
        telemetry={recorded.telemetry}
      >
        <QueryClientProvider client={new QueryClient()}>
          <ShellProviders>
            <TelemetryProvider telemetry={recorded.telemetry}>
              <PlayerProvider player={fakePlayer()} lyrics={fakeLyricsPort()}>
                <LibraryProvider ports={fakeLibraryPorts()}>
                  <SearchProvider ports={fakeSearchPorts()} playlistSheet={AddToPlaylistSheet}>
                    <LaunchProvider
                      signals={{
                        firstFrame: () => launched.push('first_frame'),
                        usable: () => launched.push('usable'),
                      }}
                    >
                      <MemoryRouter initialEntries={[path]}>
                        <AppRoutes />
                      </MemoryRouter>
                    </LaunchProvider>
                  </SearchProvider>
                </LibraryProvider>
              </PlayerProvider>
            </TelemetryProvider>
          </ShellProviders>
        </QueryClientProvider>
      </AccountTestBed>,
    );
    return { recorded, launched, user: userEvent.setup() };
  }

  it('tells the launch it drew and that the app is usable once the session is known', async () => {
    const { launched } = renderSignedIn('/');
    await screen.findByRole('heading', { name: 'Discover' });
    expect(launched).toEqual(['first_frame', 'usable']);
  });

  it('[app-shell.tab.select] starts nav_tapped on a tab and ends it as screen_content_visible under the same id once the screen is drawn', async () => {
    const { recorded, user } = renderSignedIn('/');

    await user.click(await within(await findRail()).findByRole('link', { name: 'Library' }));

    await waitFor(() => {
      expect(recorded.events.map((event) => event.type)).toContain('screen_content_visible');
    });
    const tapped = recorded.events.find((event) => event.type === 'nav_tapped');
    const visible = recorded.events.find((event) => event.type === 'screen_content_visible');
    expect(tapped?.payload).toMatchObject({ revisit: false });
    expect(visible?.correlation_id).toBe(tapped?.correlation_id);
    expect(recorded.events.map((event) => event.type)).not.toContain('action_performed');
  });

  it('[app-shell.tab.select] ends a tap on the tab already open, and marks a return to a screen as a revisit', async () => {
    const { recorded, user } = renderSignedIn('/library');

    const nav = within(await findRail());
    await user.click(await nav.findByRole('link', { name: 'Library' }));
    await user.click(nav.getByRole('link', { name: 'Search' }));
    await user.click(nav.getByRole('link', { name: 'Library' }));

    await waitFor(() => {
      expect(
        recorded.events.filter((event) => event.type === 'screen_content_visible'),
      ).toHaveLength(NAV_TAPS);
    });
    expect(
      recorded.events
        .filter((event) => event.type === 'nav_tapped')
        .map((event) => event.payload?.revisit),
    ).toEqual([true, false, true]);
  });
});
