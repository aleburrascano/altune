import { LibraryProvider } from '@features/library';
import { PlayerProvider } from '@features/playback';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { AccountTestBed } from '@testing/AccountTestBed';
import { expectAccessible } from '@testing/axe';
import { fakeAuthSource, signedOutRead } from '@testing/fakeAuthSource';
import { fakeLyricsPort, fakePlayer } from '@testing/fakePlayer';
import { fakeLibraryPorts } from '@testing/libraryFakes';
import { ShellProviders } from '@testing/shellProviders';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';
import { describe, expect, it } from 'vitest';
import { AppFrame } from '@/web/view/AppFrame';

const RAIL_AND_TAB_BAR = 2;
const SETTINGS_LINKS = 3;

function Where() {
  const { pathname, search } = useLocation();
  return <p data-testid="where">{`${pathname}${search}`}</p>;
}

function renderFrame(path: string) {
  render(
    <AccountTestBed source={fakeAuthSource({ session: signedOutRead() }).source}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <ShellProviders>
          <PlayerProvider player={fakePlayer()} lyrics={fakeLyricsPort()}>
            <LibraryProvider ports={fakeLibraryPorts()}>
              <MemoryRouter initialEntries={[path]}>
                <Routes>
                  <Route element={<AppFrame email="ada@example.com" />}>
                    <Route
                      path="*"
                      element={
                        <>
                          <h1>Screen</h1>
                          <Where />
                        </>
                      }
                    />
                  </Route>
                </Routes>
              </MemoryRouter>
            </LibraryProvider>
          </PlayerProvider>
        </ShellProviders>
      </QueryClientProvider>
    </AccountTestBed>,
  );
  return userEvent.setup();
}

describe('AppFrame', () => {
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

  it('names the three places, Search first, and marks the one the person is on', async () => {
    renderFrame('/library');

    const rail = await screen.findByRole('complementary', { name: 'Main' });
    const links = within(within(rail).getByRole('navigation', { name: 'Sections' })).getAllByRole(
      'link',
    );
    expect(links.map((link) => link.textContent)).toEqual(['Search', 'Library', 'Settings']);
    expect(within(rail).getByRole('link', { name: 'Library' })).toHaveAttribute(
      'aria-current',
      'page',
    );
    expect(within(rail).queryByRole('link', { name: 'Discover' })).not.toBeInTheDocument();
  });

  it('repeats the three places in the phone tab bar', async () => {
    renderFrame('/library');
    await screen.findByRole('heading', { name: 'Screen' });

    expect(screen.getAllByRole('navigation', { name: 'Sections' })).toHaveLength(RAIL_AND_TAB_BAR);
  });

  it('opens the search screen with what was typed in the top bar', async () => {
    const user = renderFrame('/library');

    await user.type(await screen.findByRole('searchbox'), 'in rainbows{Enter}');

    expect(screen.getByTestId('where')).toHaveTextContent('/search?q=in+rainbows');
  });

  it('does not search for nothing', async () => {
    const user = renderFrame('/library');

    await user.type(await screen.findByRole('searchbox'), '   {Enter}');

    expect(screen.getByTestId('where')).toHaveTextContent('/library');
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
