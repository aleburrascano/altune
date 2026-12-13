import type { LibraryPorts } from '@features/library';
import { LibraryProvider, RailPlaylists } from '@features/library';
import { portsWith } from '@features/library/__tests__/libraryHarness';
import { ApiError } from '@shared/failure';
import { TelemetryProvider } from '@shared/telemetry';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { expectAccessible } from '@testing/axe';
import { playlistOf } from '@testing/libraryFakes';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom';
import { describe, expect, it } from 'vitest';

const SERVER_ERROR = 500;
const NO_PLAYLISTS = /No playlists yet/;

function Where() {
  const location = useLocation();
  return <p data-testid="where">{location.pathname}</p>;
}

function renderRail(ports: LibraryPorts, path = '/library') {
  const queries = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  render(
    <TelemetryProvider telemetry={recordingTelemetry().telemetry}>
      <QueryClientProvider client={queries}>
        <LibraryProvider ports={ports}>
          <MemoryRouter initialEntries={[path]}>
            <RailPlaylists />
            <Routes>
              <Route path="*" element={<Where />} />
            </Routes>
          </MemoryRouter>
        </LibraryProvider>
      </QueryClientProvider>
    </TelemetryProvider>,
  );
  return userEvent.setup();
}

function twoPlaylists(): LibraryPorts {
  return portsWith({
    playlists: {
      list: () =>
        Promise.resolve({
          items: [
            playlistOf({ id: 'p1', name: 'Morning' }),
            playlistOf({ id: 'p2', name: 'Road trip' }),
          ],
          total: 2,
        }),
    },
  });
}

describe('RailPlaylists', () => {
  it('a11y: the playlists group has no axe violations', async () => {
    renderRail(twoPlaylists());
    await screen.findByRole('link', { name: 'Morning' });

    await expectAccessible();
  });

  it('lists the playlists as links to their pages', async () => {
    renderRail(twoPlaylists());

    expect(await screen.findByRole('link', { name: 'Morning' })).toHaveAttribute(
      'href',
      '/library/playlists/p1',
    );
    expect(screen.getByRole('link', { name: 'Road trip' })).toBeInTheDocument();
    expect(screen.getByRole('heading', { name: 'Playlists' })).toBeInTheDocument();
  });

  it('marks the playlist that is open as the current page', async () => {
    renderRail(twoPlaylists(), '/library/playlists/p2');

    expect(await screen.findByRole('link', { name: 'Road trip' })).toHaveAttribute(
      'aria-current',
      'page',
    );
    expect(screen.getByRole('link', { name: 'Morning' })).not.toHaveAttribute('aria-current');
  });

  it('says there are no playlists yet', async () => {
    renderRail(portsWith({}));

    expect(await screen.findByText(NO_PLAYLISTS)).toBeInTheDocument();
  });

  it('[library-browse.playlists.retry] shows why the list failed and loads it again on Try again', async () => {
    let attempts = 0;
    const user = renderRail(
      portsWith({
        playlists: {
          list: () => {
            attempts += 1;
            return attempts === 1
              ? Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined))
              : Promise.resolve({ items: [playlistOf({ id: 'p1', name: 'Morning' })], total: 1 });
          },
        },
      }),
    );

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load your playlists.");
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('link', { name: 'Morning' })).toBeInTheDocument();
  });

  it('[playlists.new.open] creates a playlist from the plus button and opens it', async () => {
    const created: string[] = [];
    const user = renderRail(
      portsWith({
        playlists: {
          create: (name) => {
            created.push(name);
            return Promise.resolve(playlistOf({ id: 'new-1', name }));
          },
        },
      }),
    );

    await user.click(await screen.findByRole('button', { name: 'New playlist' }));
    const dialog = screen.getByRole('dialog', { name: 'New playlist' });
    await user.type(within(dialog).getByLabelText('Playlist name'), 'Late night{Enter}');

    expect(await screen.findByText('/library/playlists/new-1')).toBeInTheDocument();
    expect(created).toEqual(['Late night']);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });
});
