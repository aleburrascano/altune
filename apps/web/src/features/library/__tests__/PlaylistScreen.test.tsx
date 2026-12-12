import type { PlaylistDetail } from '@features/library';
import { portsWith, renderLibrary } from '@features/library/__tests__/libraryHarness';
import { ApiError, NetworkFailure } from '@shared/failure';
import { expectAccessible } from '@testing/axe';
import { deferred } from '@testing/fakeAuthSource';
import {
  playlistDetailOf,
  recordingLibraryPlayback,
  trackOf,
  trackPageOf,
} from '@testing/libraryFakes';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { screen, waitFor, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const ATTEMPTS = 2;
const NOT_FOUND = 404;
const SERVER_ERROR = 500;
const PATH = '/library/playlists/playlist-1';
const PLAYER_NOTICE = 'Player coming soon';
const ADD_TWO = /Add 2 songs/;
const FIRST_LIGHT = /First Light/;
const THIRD_SONG = /Third Song/;
const FOURTH_SONG = /Fourth Song/;
const REMOVE_FIRST_LIGHT = /^Remove First Light/;
const EMPTY_PLAYLIST = /This playlist is empty/;

function morning(): PlaylistDetail {
  return playlistDetailOf({
    name: 'Morning',
    trackCount: 2,
    tracks: [
      trackOf({ id: 'a', title: 'First Light' }),
      trackOf({ id: 'b', title: 'Slow Tide', status: 'pending' }),
    ],
  });
}

function rowOf(title: string): HTMLElement {
  const row = screen.getByText(title).closest('li');
  if (row === null) throw new Error(`no row for ${title}`);
  return row;
}

describe('the playlist page controls', () => {
  async function openPlaylist() {
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({ playlists: { detail: () => Promise.resolve(morning()) } }),
      PATH,
      null,
      recorded.telemetry,
    );
    await screen.findByRole('heading', { name: 'Morning' });
    return { user, recorded };
  }

  it('[playlists.add-tracks.open] [playlists.add-tracks.cancel] opening and cancelling add songs are recorded', async () => {
    const { user, recorded } = await openPlaylist();

    await user.click(screen.getByRole('button', { name: 'Add songs' }));
    await user.click(await screen.findByRole('button', { name: 'Cancel' }));

    expect(performedActions(recorded)).toEqual([
      { action: 'playlists.add-tracks.open' },
      { action: 'playlists.add-tracks.cancel' },
    ]);
  });

  it('[playlists.rename.open] opening the rename dialog is recorded', async () => {
    const { user, recorded } = await openPlaylist();

    await user.click(screen.getByRole('button', { name: 'Rename' }));

    expect(performedActions(recorded)).toEqual([{ action: 'playlists.rename.open' }]);
  });

  it('[playlists.delete.open] opening the delete dialog is recorded', async () => {
    const { user, recorded } = await openPlaylist();

    await user.click(screen.getByRole('button', { name: 'Delete playlist' }));

    expect(performedActions(recorded)).toEqual([{ action: 'playlists.delete.open' }]);
  });

  it('[playlists.track-remove.open] asking to remove a track from the playlist is recorded', async () => {
    const { user, recorded } = await openPlaylist();

    await user.click(screen.getByRole('button', { name: REMOVE_FIRST_LIGHT }));

    expect(performedActions(recorded)).toEqual([{ action: 'playlists.track-remove.open' }]);
  });
});

describe('the playlist page', () => {
  it('a11y: the playlist page has no axe violations', async () => {
    renderLibrary(portsWith({ playlists: { detail: () => Promise.resolve(morning()) } }), PATH);
    await screen.findByRole('heading', { name: 'Morning' });

    await expectAccessible();
  });

  it('shows the name, the size and the tracks in the order the server sent, and plays from one', async () => {
    const playback = recordingLibraryPlayback(PLAYER_NOTICE);
    const reply = deferred<PlaylistDetail>();
    const user = renderLibrary(
      portsWith({ playback: playback.port, playlists: { detail: () => reply.promise } }),
      PATH,
    );

    expect(await screen.findByText('Loading the playlist…')).toBeInTheDocument();
    reply.resolve(morning());

    expect(await screen.findByRole('heading', { name: 'Morning' })).toBeInTheDocument();
    expect(screen.getByText('2 songs · 10 min')).toBeInTheDocument();
    expect(
      screen
        .getAllByRole('listitem')
        .map((item) => item.querySelector('.result-title')?.textContent),
    ).toEqual(['First Light', 'Slow Tide']);
    await user.click(screen.getByRole('button', { name: 'Play First Light' }));
    expect(playback.requests[0]?.tracks.map((track) => track.trackId)).toEqual(['a']);
    expect(screen.getByText(PLAYER_NOTICE)).toBeInTheDocument();
  });

  it('plays only the ready tracks in order with Play all, and shuffles them with Shuffle', async () => {
    const playback = recordingLibraryPlayback(null);
    const user = renderLibrary(
      portsWith({
        playback: playback.port,
        playlists: { detail: () => Promise.resolve(morning()) },
      }),
      PATH,
    );
    await screen.findByRole('heading', { name: 'Morning' });

    await user.click(screen.getByRole('button', { name: 'Play all' }));
    await user.click(screen.getByRole('button', { name: 'Shuffle' }));

    expect(playback.requests[0]?.tracks.map((track) => track.trackId)).toEqual(['a']);
    expect(playback.shuffles[0]?.tracks.map((track) => track.trackId)).toEqual(['a']);
  });

  it('says the playlist is empty and what to do', async () => {
    renderLibrary(
      portsWith({ playlists: { detail: () => Promise.resolve(playlistDetailOf({ tracks: [] })) } }),
      PATH,
    );

    expect(await screen.findByText(EMPTY_PLAYLIST)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Add songs' })).toBeInTheDocument();
  });

  it('says a missing playlist no longer exists, with a way back', async () => {
    renderLibrary(
      portsWith({
        playlists: { detail: () => Promise.reject(new ApiError(NOT_FOUND, 'no', undefined)) },
      }),
      PATH,
    );

    expect(await screen.findByRole('alert')).toHaveTextContent('This playlist no longer exists.');
    expect(screen.getByRole('link', { name: 'Back to library' })).toHaveAttribute(
      'href',
      '/library',
    );
  });

  it('[playlists.load.retry] says it could not load, and retries', async () => {
    let calls = 0;
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        playlists: {
          detail: () => {
            calls += 1;
            return calls === 1
              ? Promise.reject(new NetworkFailure('timeout', 'slow'))
              : Promise.resolve(morning());
          },
        },
      }),
      PATH,
      null,
      recorded.telemetry,
    );

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't load the playlist. The server took too long to answer. Try again.",
    );
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('heading', { name: 'Morning' })).toBeInTheDocument();
    expect(performedActions(recorded)).toEqual([{ action: 'playlists.load.retry' }]);
  });
});

describe('renaming a playlist', () => {
  function renamingPorts(rename: (name: string) => Promise<void>) {
    let name = 'Morning';
    return portsWith({
      playlists: {
        detail: () => Promise.resolve(playlistDetailOf({ name, tracks: [] })),
        rename: async (id, next) => {
          await rename(next);
          name = next;
          return playlistDetailOf({ id, name });
        },
      },
    });
  }

  it('[playlists.rename] starts from the current name, refuses an unchanged one, and shows the new name', async () => {
    const renamed: string[] = [];
    const user = renderLibrary(
      renamingPorts((next) => {
        renamed.push(next);
        return Promise.resolve();
      }),
      PATH,
    );

    await user.click(await screen.findByRole('button', { name: 'Rename' }));
    const dialog = screen.getByRole('dialog', { name: 'Rename playlist' });
    const field = within(dialog).getByLabelText('Playlist name');
    expect(field).toHaveValue('Morning');
    await user.click(within(dialog).getByRole('button', { name: 'Rename' }));
    expect(within(dialog).getByRole('alert')).toHaveTextContent('That is already its name.');
    await user.clear(field);
    await user.type(field, ' Night {Enter}');

    expect(await screen.findByRole('heading', { name: 'Night' })).toBeInTheDocument();
    expect(renamed).toEqual(['Night']);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('keeps the dialog and the typed name when renaming fails', async () => {
    const user = renderLibrary(
      renamingPorts(() => Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined))),
      PATH,
    );
    await user.click(await screen.findByRole('button', { name: 'Rename' }));
    const dialog = screen.getByRole('dialog');
    const field = within(dialog).getByLabelText('Playlist name');
    await user.clear(field);
    await user.type(field, 'Night{Enter}');

    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      "Couldn't rename the playlist. The server had a problem. Try again.",
    );
    expect(field).toHaveValue('Night');
    expect(screen.getByRole('heading', { name: 'Morning' })).toBeInTheDocument();
  });
});

describe('deleting a playlist', () => {
  it('[playlists.delete.cancel] asks first, and leaves everything alone when the person cancels', async () => {
    const removed: string[] = [];
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        playlists: {
          detail: () => Promise.resolve(morning()),
          remove: (id) => {
            removed.push(id);
            return Promise.resolve();
          },
        },
      }),
      PATH,
      null,
      recorded.telemetry,
    );

    await user.click(await screen.findByRole('button', { name: 'Delete playlist' }));
    const dialog = screen.getByRole('dialog', { name: 'Delete playlist' });
    expect(dialog).toHaveTextContent('Delete Morning? The songs stay in your library.');
    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }));

    expect(removed).toEqual([]);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(performedActions(recorded)).toContainEqual({ action: 'playlists.delete.cancel' });
  });

  it('[playlists.delete] deletes once the person confirms, and goes back to the library', async () => {
    const removed: string[] = [];
    const user = renderLibrary(
      portsWith({
        playlists: {
          detail: () => Promise.resolve(morning()),
          remove: (id) => {
            removed.push(id);
            return Promise.resolve();
          },
        },
      }),
      PATH,
    );

    await user.click(await screen.findByRole('button', { name: 'Delete playlist' }));
    await user.click(
      within(screen.getByRole('dialog')).getByRole('button', { name: 'Delete playlist' }),
    );

    expect(await screen.findByRole('heading', { name: 'Library' })).toBeInTheDocument();
    expect(removed).toEqual(['playlist-1']);
    expect(screen.getByTestId('location')).toHaveTextContent('/library');
  });

  it('keeps the dialog and says what failed', async () => {
    const user = renderLibrary(
      portsWith({
        playlists: {
          detail: () => Promise.resolve(morning()),
          remove: () => Promise.reject(new NetworkFailure('unreachable', 'down')),
        },
      }),
      PATH,
    );
    await user.click(await screen.findByRole('button', { name: 'Delete playlist' }));
    const dialog = screen.getByRole('dialog');

    await user.click(within(dialog).getByRole('button', { name: 'Delete playlist' }));

    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      "Couldn't delete the playlist. You seem to be offline. Try again.",
    );
    expect(screen.getByRole('heading', { name: 'Morning' })).toBeInTheDocument();
  });
});

describe('removing a track from a playlist', () => {
  function removingPorts(removeTracks: (ids: readonly string[]) => Promise<void>) {
    let removed = false;
    return portsWith({
      playlists: {
        detail: () =>
          Promise.resolve(
            removed
              ? playlistDetailOf({
                  name: 'Morning',
                  trackCount: 1,
                  tracks: [morning().tracks[1] ?? trackOf()],
                })
              : morning(),
          ),
        removeTracks: async (_id, ids) => {
          await removeTracks(ids);
          removed = true;
        },
      },
    });
  }

  it('[playlists.track.remove] asks first, then removes just that track in one call', async () => {
    const calls: (readonly string[])[] = [];
    const user = renderLibrary(
      removingPorts((ids) => {
        calls.push(ids);
        return Promise.resolve();
      }),
      PATH,
    );
    await screen.findByText('First Light');

    await user.click(
      within(rowOf('First Light')).getByRole('button', { name: 'Remove First Light' }),
    );
    const dialog = screen.getByRole('dialog', { name: 'Remove from playlist' });
    expect(dialog).toHaveTextContent('Remove First Light — Ada Artist from Morning?');
    await user.click(within(dialog).getByRole('button', { name: 'Remove' }));

    expect(await screen.findByText('1 song · 10 min')).toBeInTheDocument();
    expect(screen.queryByText('First Light')).not.toBeInTheDocument();
    expect(calls).toEqual([['a']]);
  });

  it('[playlists.track-remove.cancel] keeps the track when the person cancels the removal', async () => {
    const calls: (readonly string[])[] = [];
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      removingPorts((ids) => {
        calls.push(ids);
        return Promise.resolve();
      }),
      PATH,
      null,
      recorded.telemetry,
    );
    await screen.findByText('First Light');

    await user.click(
      within(rowOf('First Light')).getByRole('button', { name: 'Remove First Light' }),
    );
    await user.click(
      within(screen.getByRole('dialog', { name: 'Remove from playlist' })).getByRole('button', {
        name: 'Cancel',
      }),
    );

    expect(calls).toEqual([]);
    expect(screen.getByText('First Light')).toBeInTheDocument();
    expect(performedActions(recorded)).toContainEqual({ action: 'playlists.track-remove.cancel' });
  });

  it('keeps the track and says what failed when the removal fails', async () => {
    const user = renderLibrary(
      removingPorts(() => Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined))),
      PATH,
    );
    await screen.findByText('First Light');
    await user.click(
      within(rowOf('First Light')).getByRole('button', { name: 'Remove First Light' }),
    );
    const dialog = screen.getByRole('dialog');

    await user.click(within(dialog).getByRole('button', { name: 'Remove' }));

    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      "Couldn't remove the song. The server had a problem. Try again.",
    );
    expect(screen.getByText('First Light')).toBeInTheDocument();
  });
});

describe('adding library tracks to a playlist', () => {
  it('[playlists.track.add] lists the library, marks what is already in, and adds the picked tracks in one batch', async () => {
    const added: { id: string; ids: readonly string[] }[] = [];
    const asked: string[] = [];
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: (request) => {
            asked.push(request.q);
            return Promise.resolve(
              trackPageOf([
                trackOf({ id: 'a', title: 'First Light' }),
                trackOf({ id: 'c', title: 'Third Song' }),
                trackOf({ id: 'd', title: 'Fourth Song' }),
              ]),
            );
          },
        },
        playlists: {
          detail: () => Promise.resolve(morning()),
          addTracks: (id, ids) => {
            added.push({ id, ids });
            return Promise.resolve({ added: 2, skipped: 0 });
          },
        },
      }),
      PATH,
    );

    await user.click(await screen.findByRole('button', { name: 'Add songs' }));
    const dialog = screen.getByRole('dialog', { name: 'Add songs to Morning' });
    expect(await within(dialog).findByLabelText(FIRST_LIGHT)).toBeDisabled();
    expect(within(dialog).getByLabelText(FIRST_LIGHT)).toBeChecked();
    expect(dialog).toHaveTextContent('In playlist');
    expect(within(dialog).getByRole('button', { name: 'Add 0 songs' })).toBeDisabled();
    await user.click(within(dialog).getByLabelText(THIRD_SONG));
    await user.click(within(dialog).getByLabelText(FOURTH_SONG));
    await user.click(within(dialog).getByRole('button', { name: ADD_TWO }));

    await screen.findByRole('heading', { name: 'Morning' });
    expect(added).toEqual([{ id: 'playlist-1', ids: ['c', 'd'] }]);
    expect(asked[0]).toBe('');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('[playlists.add-tracks.retry] retries the library list inside the add dialog', async () => {
    let calls = 0;
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () => {
            calls += 1;
            return calls === 1
              ? Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined))
              : Promise.resolve(trackPageOf([trackOf({ id: 'c', title: 'Third Song' })]));
          },
        },
        playlists: { detail: () => Promise.resolve(morning()) },
      }),
      PATH,
      null,
      recorded.telemetry,
    );

    await user.click(await screen.findByRole('button', { name: 'Add songs' }));
    const dialog = screen.getByRole('dialog', { name: 'Add songs to Morning' });
    await user.click(await within(dialog).findByRole('button', { name: 'Try again' }));

    expect(await within(dialog).findByLabelText(THIRD_SONG)).toBeInTheDocument();
    expect(performedActions(recorded)).toContainEqual({ action: 'playlists.add-tracks.retry' });
  });

  it('keeps the picks and says what failed when adding fails', async () => {
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () => Promise.resolve(trackPageOf([trackOf({ id: 'c', title: 'Third Song' })])),
        },
        playlists: {
          detail: () => Promise.resolve(morning()),
          addTracks: () => Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined)),
        },
      }),
      PATH,
    );
    await user.click(await screen.findByRole('button', { name: 'Add songs' }));
    const dialog = screen.getByRole('dialog');
    await user.click(await within(dialog).findByLabelText(THIRD_SONG));

    await user.click(within(dialog).getByRole('button', { name: 'Add 1 song' }));

    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      "Couldn't add to the playlist. The server had a problem. Try again.",
    );
    expect(within(dialog).getByLabelText(THIRD_SONG)).toBeChecked();
  });
});

describe('reordering a playlist', () => {
  function morning() {
    return playlistDetailOf({
      name: 'Morning',
      trackCount: 3,
      tracks: [
        trackOf({ id: 'a', title: 'First Light' }),
        trackOf({ id: 'b', title: 'Slow Tide' }),
        trackOf({ id: 'c', title: 'Third Song' }),
      ],
    });
  }

  it('[playlists.track.reorder] sends the whole new order when a track moves down, and greys the ends', async () => {
    const sent: (readonly string[])[] = [];
    const user = renderLibrary(
      portsWith({
        playlists: {
          detail: () => Promise.resolve(morning()),
          reorder: (_playlistId, trackIds) => {
            sent.push(trackIds);
            return Promise.resolve();
          },
        },
      }),
      PATH,
    );
    await screen.findByText('First Light');
    expect(within(rowOf('First Light')).getByRole('button', { name: 'Move up' })).toBeDisabled();
    expect(within(rowOf('Third Song')).getByRole('button', { name: 'Move down' })).toBeDisabled();

    await user.click(within(rowOf('First Light')).getByRole('button', { name: 'Move down' }));

    await waitFor(() => {
      expect(sent).toEqual([['b', 'a', 'c']]);
    });
  });

  it('cannot send a second move while one is running', async () => {
    const running = deferred<undefined>();
    const sent: (readonly string[])[] = [];
    const user = renderLibrary(
      portsWith({
        playlists: {
          detail: () => Promise.resolve(morning()),
          reorder: async (_playlistId, trackIds) => {
            sent.push(trackIds);
            await running.promise;
          },
        },
      }),
      PATH,
    );
    await screen.findByText('First Light');

    await user.click(within(rowOf('Slow Tide')).getByRole('button', { name: 'Move up' }));

    await waitFor(() => {
      expect(within(rowOf('Third Song')).getByRole('button', { name: 'Move up' })).toBeDisabled();
    });
    running.resolve(undefined);
    await waitFor(() => {
      expect(within(rowOf('Third Song')).getByRole('button', { name: 'Move up' })).toBeEnabled();
    });
    expect(sent).toEqual([['b', 'a', 'c']]);
  });

  it('says it failed and lets the person try the same move again', async () => {
    let calls = 0;
    const user = renderLibrary(
      portsWith({
        playlists: {
          detail: () => Promise.resolve(morning()),
          reorder: () => {
            calls += 1;
            return calls === 1
              ? Promise.reject(new NetworkFailure('timeout', 'slow'))
              : Promise.resolve();
          },
        },
      }),
      PATH,
    );
    await screen.findByText('First Light');

    await user.click(within(rowOf('Slow Tide')).getByRole('button', { name: 'Move down' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't reorder Morning. The server took too long to answer. Try again.",
    );
    await user.click(within(rowOf('Slow Tide')).getByRole('button', { name: 'Move down' }));
    await waitFor(() => {
      expect(calls).toBe(ATTEMPTS);
    });
  });
});
