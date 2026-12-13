import { SignInScreen } from '@features/account';
import { AddToPlaylistSheet, LibraryProvider } from '@features/library';
import type { MediaSource, PlayerSnapshot, QueueTrack } from '@features/playback';
import { PlayerProvider } from '@features/playback';
import type { SearchPorts } from '@features/search';
import { SearchProvider } from '@features/search';
import type { AuthSource } from '@shared/auth';
import { TelemetryProvider } from '@shared/telemetry';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { AccountTestBed } from '@testing/AccountTestBed';
import { expectAccessible } from '@testing/axe';
import { tokenBodyFactory } from '@testing/factories';
import { fakeAuthSource, signedOutRead } from '@testing/fakeAuthSource';
import { fakeLyricsPort, fakePlayer, IDLE_SNAPSHOT } from '@testing/fakePlayer';
import { fakeLibraryPorts } from '@testing/libraryFakes';
import { DRAWER_PX, fakeMedia, PHONE_PX, WIDE_PX } from '@testing/screenWidth';
import { fakeSearchPorts } from '@testing/searchFakes';
import { ShellProviders } from '@testing/shellProviders';
import type { RecordingTelemetry } from '@testing/telemetryFakes';
import { performedActions, recordingTelemetry, typesOf } from '@testing/telemetryFakes';
import { act, render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { ReactNode } from 'react';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import { AppFrame } from '@/web/view/AppFrame';

const RAIL_AND_TAB_BAR = 2;
const SETTINGS_LINKS = 3;

function Where() {
  const { pathname, search } = useLocation();
  return <p data-testid="where">{`${pathname}${search}`}</p>;
}

const PLAYING_TRACK: QueueTrack = {
  key: 'k-a',
  trackId: 't-a',
  title: 'Title a',
  artist: 'Ada Artist',
  artworkUrl: null,
  durationSeconds: 200,
  previewUrl: null,
  searchId: null,
  resultSignature: null,
};

const PLAYING: PlayerSnapshot = {
  ...IDLE_SNAPSHOT,
  current: PLAYING_TRACK,
  phase: 'playing',
  durationMs: 200_000,
  queue: [PLAYING_TRACK],
};

interface FrameOptions {
  readonly recorded?: RecordingTelemetry;
  readonly searchPorts?: SearchPorts;
  readonly snapshot?: PlayerSnapshot;
  readonly media?: MediaSource;
  readonly source?: AuthSource;
  readonly page?: ReactNode;
}

function renderFrame(path: string, options: FrameOptions = {}) {
  const {
    recorded = recordingTelemetry(),
    searchPorts = fakeSearchPorts(),
    snapshot = IDLE_SNAPSHOT,
    media,
    source = fakeAuthSource({ session: signedOutRead() }).source,
    page = <h1>Screen</h1>,
  } = options;
  render(
    <AccountTestBed source={source}>
      <TelemetryProvider telemetry={recorded.telemetry}>
        <QueryClientProvider
          client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
        >
          <ShellProviders>
            <PlayerProvider player={fakePlayer(snapshot)} lyrics={fakeLyricsPort()}>
              <LibraryProvider ports={fakeLibraryPorts()}>
                <SearchProvider ports={searchPorts} playlistSheet={AddToPlaylistSheet}>
                  <MemoryRouter initialEntries={[path]}>
                    <Routes>
                      <Route element={<AppFrame email="ada@example.com" media={media} />}>
                        <Route
                          path="*"
                          element={
                            <>
                              {page}
                              <Where />
                            </>
                          }
                        />
                      </Route>
                    </Routes>
                  </MemoryRouter>
                </SearchProvider>
              </LibraryProvider>
            </PlayerProvider>
          </ShellProviders>
        </QueryClientProvider>
      </TelemetryProvider>
    </AccountTestBed>,
  );
  return userEvent.setup();
}

function searchPortsRecording(recordedQueries: string[]): SearchPorts {
  const base = fakeSearchPorts();
  return fakeSearchPorts({
    search: {
      ...base.search,
      recordHistory: (query) => {
        recordedQueries.push(query);
        return Promise.resolve();
      },
    },
  });
}

describe('AppFrame', () => {
  it('holds the weak-password notice inside the frame, so the shell keeps its height', async () => {
    const session = tokenBodyFactory.build();
    const fake = fakeAuthSource({
      session: Promise.resolve({ session, error: null }),
      signIn: () => Promise.resolve({ ok: true, session, weakPassword: true }),
    });
    const user = renderFrame('/library', { source: fake.source, page: <SignInScreen /> });
    await user.type(await screen.findByLabelText('Email'), 'ada@example.com');
    await user.type(screen.getByLabelText('Password'), 'correct horse');

    await user.click(screen.getByRole('button', { name: 'Sign in' }));

    const notice = await screen.findByText('Your password is weak');
    expect(document.querySelector('.app-root')).toContainElement(notice);
  });

  it('a11y: the frame around a screen has no axe violations', async () => {
    renderFrame('/library');
    await screen.findByRole('heading', { name: 'Screen' });

    await expectAccessible();
  });

  it('a11y: the frame with the account menu open has no axe violations', async () => {
    const user = renderFrame('/library');
    await user.click(await screen.findByRole('button', { name: 'Account' }));

    await expectAccessible();
  });

  it('names the four places, Search first, and marks the one the person is on', async () => {
    renderFrame('/library');

    const rail = await screen.findByRole('complementary', { name: 'Main' });
    const links = within(within(rail).getByRole('navigation', { name: 'Sections' })).getAllByRole(
      'link',
    );
    expect(links.map((link) => link.textContent)).toEqual([
      'Search',
      'Library',
      'Favourites',
      'Settings',
    ]);
    expect(within(rail).getByRole('link', { name: 'Library' })).toHaveAttribute(
      'aria-current',
      'page',
    );
    expect(within(rail).queryByRole('link', { name: 'Discover' })).not.toBeInTheDocument();
  });

  it('repeats the four places in the phone tab bar', async () => {
    renderFrame('/library');
    await screen.findByRole('heading', { name: 'Screen' });

    expect(screen.getAllByRole('navigation', { name: 'Sections' })).toHaveLength(RAIL_AND_TAB_BAR);
  });

  it('[discover.query.submit] opens the search screen with what was typed in the top bar, as a search_submitted that lands in the recent searches', async () => {
    const recorded = recordingTelemetry();
    const saved: string[] = [];
    const user = renderFrame('/library', { recorded, searchPorts: searchPortsRecording(saved) });

    await user.type(await screen.findByRole('searchbox'), '  in   rainbows {Enter}');

    expect(screen.getByTestId('where')).toHaveTextContent('/search?q=in+rainbows');
    await waitFor(() => {
      expect(saved).toEqual(['in rainbows']);
    });
    expect(typesOf(recorded.events)).toContain('search_submitted');
    expect(typesOf(recorded.events)).not.toContain('action_performed');
  });

  it('does not search for nothing', async () => {
    const recorded = recordingTelemetry();
    const saved: string[] = [];
    const user = renderFrame('/library', { recorded, searchPorts: searchPortsRecording(saved) });

    await user.type(await screen.findByRole('searchbox'), '   {Enter}');

    expect(screen.getByTestId('where')).toHaveTextContent('/library');
    expect(saved).toEqual([]);
    expect(typesOf(recorded.events)).not.toContain('search_submitted');
  });

  it('treats a query that is too short as the Search screen does: it says so and sends nothing', async () => {
    const recorded = recordingTelemetry();
    const saved: string[] = [];
    const user = renderFrame('/library', { recorded, searchPorts: searchPortsRecording(saved) });

    await user.type(await screen.findByRole('searchbox'), 'a{Enter}');

    expect(screen.getByTestId('where')).toHaveTextContent('/library');
    const form = screen.getByRole('searchbox').closest('form');
    if (form === null) throw new Error('the top bar search has no form');
    expect(within(form).getByRole('status')).toHaveTextContent('at least 2 characters');
    expect(saved).toEqual([]);
    expect(typesOf(recorded.events)).not.toContain('search_submitted');
  });

  it.each(['/search', '/'])('leaves the search box to the screen at %s', async (path) => {
    renderFrame(path);
    await screen.findByRole('heading', { name: 'Screen' });

    expect(screen.queryByRole('searchbox')).not.toBeInTheDocument();
  });

  it('[app-shell.account-menu.open] opens the account menu with the email, Settings and Sign out', async () => {
    const user = renderFrame('/library');
    const button = await screen.findByRole('button', { name: 'Account' });
    expect(button).toHaveAttribute('aria-expanded', 'false');

    await user.click(button);

    expect(button).toHaveAttribute('aria-expanded', 'true');
    expect(screen.getByText('ada@example.com')).toBeInTheDocument();
    expect(screen.getAllByRole('link', { name: 'Settings' })).toHaveLength(SETTINGS_LINKS);
    expect(screen.getByRole('button', { name: 'Sign out' })).toBeInTheDocument();
  });

  it('closes the account menu on Escape and gives the focus back to its button', async () => {
    const user = renderFrame('/library');
    const button = await screen.findByRole('button', { name: 'Account' });
    await user.click(button);

    await user.keyboard('{Escape}');

    expect(screen.queryByText('ada@example.com')).not.toBeInTheDocument();
    expect(button).toHaveFocus();
  });

  it('closes the account menu on a click elsewhere', async () => {
    const user = renderFrame('/library');
    await user.click(await screen.findByRole('button', { name: 'Account' }));

    await user.click(screen.getByRole('heading', { name: 'Screen' }));

    expect(screen.queryByText('ada@example.com')).not.toBeInTheDocument();
  });

  it('[app-shell.tab.select] starts the same nav_tapped journey from the Settings link as the tabs do, and ends it once Settings is drawn', async () => {
    const recorded = recordingTelemetry();
    const user = renderFrame('/library', { recorded });
    await user.click(await screen.findByRole('button', { name: 'Account' }));
    const menu = screen.getByText('ada@example.com').parentElement;
    if (menu === null) throw new Error('the account menu has no container');

    await user.click(within(menu).getByRole('link', { name: 'Settings' }));

    await waitFor(() => {
      expect(typesOf(recorded.events)).toContain('screen_content_visible');
    });
    const tapped = recorded.events.find((event) => event.type === 'nav_tapped');
    const visible = recorded.events.find((event) => event.type === 'screen_content_visible');
    expect(tapped?.payload).toMatchObject({ revisit: false });
    expect(visible?.correlation_id).toBe(tapped?.correlation_id);
    expect(performedActions(recorded)).not.toContainEqual({ action: 'app-shell.tab.select' });
  });

  it('goes to Settings from the account menu and closes it', async () => {
    const user = renderFrame('/library');
    await user.click(await screen.findByRole('button', { name: 'Account' }));
    const menu = screen.getByText('ada@example.com').parentElement;
    if (menu === null) throw new Error('the account menu has no container');

    await user.click(within(menu).getByRole('link', { name: 'Settings' }));

    expect(screen.getByTestId('where')).toHaveTextContent('/settings');
    expect(screen.queryByText('ada@example.com')).not.toBeInTheDocument();
  });
});

function isInert(element: HTMLElement): boolean {
  return element.closest('[inert]') !== null;
}

const NOW_PLAYING_TITLE_A = /^Now playing: Title a/;
const OPEN_PLAYER = { name: NOW_PLAYING_TITLE_A };

describe('AppFrame while the now playing panel covers the page', () => {
  it.each([
    ['a drawer', DRAWER_PX],
    ['the whole screen', PHONE_PX],
  ])('makes the page under %s inert and keeps the panel reachable', async (_name, width) => {
    const user = renderFrame('/library', { snapshot: PLAYING, media: fakeMedia(width) });
    await user.click(await screen.findByRole('button', OPEN_PLAYER));

    const panel = screen.getByRole('complementary', { name: 'Now playing' });
    expect(panel).toHaveFocus();
    expect(isInert(panel)).toBe(false);
    expect(isInert(screen.getByRole('heading', { name: 'Screen' }))).toBe(true);
    expect(isInert(screen.getByRole('complementary', { name: 'Main' }))).toBe(true);
    for (const nav of screen.getAllByRole('navigation', { name: 'Sections' })) {
      expect(isInert(nav)).toBe(true);
    }
  });

  it('keeps the player bar usable beside a drawer', async () => {
    const user = renderFrame('/library', { snapshot: PLAYING, media: fakeMedia(DRAWER_PX) });
    await user.click(await screen.findByRole('button', OPEN_PLAYER));

    expect(isInert(screen.getByRole('region', { name: 'Player' }))).toBe(false);
  });

  it('makes the bar inert too when the panel takes the whole screen', async () => {
    const user = renderFrame('/library', { snapshot: PLAYING, media: fakeMedia(PHONE_PX) });
    await user.click(await screen.findByRole('button', OPEN_PLAYER));

    expect(isInert(screen.getByRole('region', { name: 'Player' }))).toBe(true);
  });

  it('leaves everything live while the panel is a column beside the page', async () => {
    renderFrame('/library', { snapshot: PLAYING, media: fakeMedia(WIDE_PX) });

    expect(await screen.findByRole('complementary', { name: 'Now playing' })).toBeVisible();
    expect(document.querySelector('[inert]')).toBeNull();
  });

  it('moves focus into the open panel when the window narrows until it covers the page', async () => {
    const media = fakeMedia(WIDE_PX);
    const user = renderFrame('/library', { snapshot: PLAYING, media });
    const panel = await screen.findByRole('complementary', { name: 'Now playing' });
    await user.click(screen.getByRole('button', { name: 'Account' }));
    expect(screen.getByRole('button', { name: 'Account' })).toHaveFocus();

    act(() => {
      media.setWidth(DRAWER_PX);
    });

    expect(isInert(screen.getByRole('heading', { name: 'Screen' }))).toBe(true);
    expect(panel).toHaveFocus();
  });

  it('gives the page back once the panel closes, and focus to the opener', async () => {
    const user = renderFrame('/library', { snapshot: PLAYING, media: fakeMedia(DRAWER_PX) });
    await user.click(await screen.findByRole('button', OPEN_PLAYER));

    await user.keyboard('{Escape}');

    expect(document.querySelector('[inert]')).toBeNull();
    expect(screen.getByRole('button', OPEN_PLAYER)).toHaveFocus();
  });

  it('a11y: the frame with the panel as a drawer has no axe violations', async () => {
    const user = renderFrame('/library', { snapshot: PLAYING, media: fakeMedia(DRAWER_PX) });
    await user.click(await screen.findByRole('button', OPEN_PLAYER));

    await expectAccessible();
  });
});
