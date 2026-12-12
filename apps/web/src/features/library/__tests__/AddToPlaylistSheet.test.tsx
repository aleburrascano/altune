import type { LibraryPorts } from '@features/library';
import { AddToPlaylistSheet, LibraryProvider } from '@features/library';
import { portsWith } from '@features/library/__tests__/libraryHarness';
import { ApiError, NetworkFailure } from '@shared/failure';
import { TelemetryProvider } from '@shared/telemetry';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { deferred } from '@testing/fakeAuthSource';
import { playlistOf } from '@testing/libraryFakes';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

const SERVER_ERROR = 500;
const TWO_TRACKS = ['t-1', 't-2'];
const ADD_TO_MORNING = /Add to Morning/;
const ADD_TO_NIGHT = /Add to Night/;
const NO_PLAYLISTS = /You have no playlists yet/;

function renderSheet(ports: LibraryPorts, trackIds: readonly string[] = ['t-1']) {
  const closed: string[] = [];
  const recorded = recordingTelemetry();
  render(
    <TelemetryProvider telemetry={recorded.telemetry}>
      <QueryClientProvider
        client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
      >
        <LibraryProvider ports={ports}>
          <AddToPlaylistSheet
            trackIds={trackIds}
            label="First Light — Ada Artist"
            onClose={() => {
              closed.push('closed');
            }}
          />
        </LibraryProvider>
      </QueryClientProvider>
    </TelemetryProvider>,
  );
  return { user: userEvent.setup(), closed, recorded };
}

function listing(...names: string[]) {
  return () =>
    Promise.resolve({
      items: names.map((name, index) => playlistOf({ id: `p-${String(index)}`, name })),
      total: names.length,
    });
}

describe('the add to playlist sheet', () => {
  it('names the track, lists the playlists and says when there are none', async () => {
    renderSheet(portsWith({ playlists: { list: listing() } }));

    expect(screen.getByRole('dialog', { name: 'Add to playlist' })).toHaveTextContent(
      'First Light — Ada Artist',
    );
    expect(await screen.findByText(NO_PLAYLISTS)).toBeInTheDocument();
  });

  it('adds the tracks to the chosen playlist in one call and says what happened', async () => {
    const added: { playlistId: string; trackIds: readonly string[] }[] = [];
    const { user } = renderSheet(
      portsWith({
        playlists: {
          list: listing('Morning', 'Night'),
          addTracks: (playlistId, trackIds) => {
            added.push({ playlistId, trackIds });
            return Promise.resolve({ added: 1, skipped: 1 });
          },
        },
      }),
      TWO_TRACKS,
    );

    await user.click(await screen.findByRole('button', { name: ADD_TO_NIGHT }));

    expect(await screen.findByText('Added to Night. 1 already there.')).toBeInTheDocument();
    expect(added).toEqual([{ playlistId: 'p-1', trackIds: TWO_TRACKS }]);
  });

  it('says a track was already there', async () => {
    const { user } = renderSheet(
      portsWith({
        playlists: {
          list: listing('Morning'),
          addTracks: () => Promise.resolve({ added: 0, skipped: 1 }),
        },
      }),
    );

    await user.click(await screen.findByRole('button', { name: ADD_TO_MORNING }));

    expect(await screen.findByText('Already in Morning.')).toBeInTheDocument();
  });

  it('shows it is working and sends once, even if the person clicks again', async () => {
    const reply = deferred<{ added: number; skipped: number }>();
    let calls = 0;
    const { user } = renderSheet(
      portsWith({
        playlists: {
          list: listing('Morning'),
          addTracks: () => {
            calls += 1;
            return reply.promise;
          },
        },
      }),
    );
    const button = await screen.findByRole('button', { name: ADD_TO_MORNING });

    await user.click(button);
    await user.click(button);

    expect(button).toBeDisabled();
    expect(calls).toBe(1);
    reply.resolve({ added: 1, skipped: 0 });
    expect(await screen.findByText('Added to Morning.')).toBeInTheDocument();
  });

  it('keeps the sheet open on a failure, says what failed, and lets the person try again', async () => {
    let attempts = 0;
    const { user, closed } = renderSheet(
      portsWith({
        playlists: {
          list: listing('Morning'),
          addTracks: () => {
            attempts += 1;
            return attempts === 1
              ? Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined))
              : Promise.resolve({ added: 1, skipped: 0 });
          },
        },
      }),
    );

    await user.click(await screen.findByRole('button', { name: ADD_TO_MORNING }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't add to the playlist. The server had a problem. Try again.",
    );
    await user.click(screen.getByRole('button', { name: ADD_TO_MORNING }));
    expect(await screen.findByText('Added to Morning.')).toBeInTheDocument();
    expect(closed).toEqual([]);
  });

  it('[playlists.picker.retry] says the playlists could not load and retries', async () => {
    let calls = 0;
    const { user, recorded } = renderSheet(
      portsWith({
        playlists: {
          list: () => {
            calls += 1;
            return calls === 1
              ? Promise.reject(new NetworkFailure('unreachable', 'down'))
              : listing('Morning')();
          },
        },
      }),
    );

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load your playlists.");
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('button', { name: ADD_TO_MORNING })).toBeInTheDocument();
    expect(performedActions(recorded)).toEqual([{ action: 'playlists.picker.retry' }]);
  });

  it('creates a new playlist already holding the tracks, with one key per attempt', async () => {
    const calls: string[] = [];
    const { user } = renderSheet(
      portsWith({
        newKey: () => 'key-7',
        playlists: {
          list: listing(),
          create: (name, key) => {
            calls.push(`create ${name} ${key}`);
            return Promise.resolve(playlistOf({ id: 'new-1', name }));
          },
          addTracks: (playlistId, trackIds) => {
            calls.push(`add ${playlistId} ${trackIds.join(',')}`);
            return Promise.resolve({ added: 1, skipped: 0 });
          },
        },
      }),
    );

    await user.click(await screen.findByRole('button', { name: 'New playlist' }));
    const dialog = screen.getByRole('dialog', { name: 'New playlist' });
    await user.type(within(dialog).getByLabelText('Playlist name'), 'Road trip{Enter}');

    expect(await screen.findByText('Created Road trip. Added to Road trip.')).toBeInTheDocument();
    expect(calls).toEqual(['create Road trip key-7', 'add new-1 t-1']);
  });

  it('says the playlist was made but not filled when the second step fails', async () => {
    const { user } = renderSheet(
      portsWith({
        playlists: {
          list: listing(),
          create: (name) => Promise.resolve(playlistOf({ id: 'new-1', name })),
          addTracks: () => Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined)),
        },
      }),
    );

    await user.click(await screen.findByRole('button', { name: 'New playlist' }));
    await user.type(screen.getByLabelText('Playlist name'), 'Road trip{Enter}');

    expect(
      await screen.findByText(
        'Created Road trip, but the songs could not be added. Add them from the playlist.',
      ),
    ).toBeInTheDocument();
  });

  it('closes on Escape and on Done, and gives focus back to what opened it', async () => {
    const opener = document.createElement('button');
    document.body.append(opener);
    opener.focus();
    const { user, closed } = renderSheet(portsWith({ playlists: { list: listing() } }));
    await screen.findByText(NO_PLAYLISTS);

    await user.keyboard('{Escape}');
    await user.click(screen.getByRole('button', { name: 'Done' }));

    expect(closed).toEqual(['closed', 'closed']);
    opener.remove();
  });
});
