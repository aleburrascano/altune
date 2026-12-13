import {
  chooseRowAction,
  openRowMenu,
  portsWith,
  renderLibrary,
} from '@features/library/__tests__/libraryHarness';
import type { PageRequest, TrackRequest } from '@features/library/ports/libraryPorts';
import { ApiError, NetworkFailure } from '@shared/failure';
import { expectAccessible } from '@testing/axe';
import { deferred } from '@testing/fakeAuthSource';
import {
  albumOf,
  artistOf,
  playlistOf,
  recordingLibraryPlayback,
  trackOf,
  trackPageOf,
  UPDATED_AT,
} from '@testing/libraryFakes';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

const TRACKS = '/library?view=tracks';
const NOT_FOUND = 404;
const SERVER_ERROR = 500;
const TOTAL_TRACKS = 60;
const PAGE_SIZE = 50;
const SERVER_PLAYLISTS = 12;
const TWO_ALBUMS = 2;
const PLAYER_NOTICE = 'Player coming soon';
const HEADER_AND_EMPTY = 2;
const NO_PLAYLISTS = /No playlists yet/;
const NO_TRACKS = /No songs yet/;
const NO_ALBUMS = /No albums yet/;
const NO_ARTISTS = /No artists yet/;
const PLAY_BUTTON = /Play/;
const PARTIAL_LOAD = /so only 1 song loaded so far will play/;
const PARTIAL_LOAD_ANY = /loaded so far will play/;

function rowOf(title: string): HTMLElement {
  const row = (
    screen.queryByRole('link', { name: title }) ?? screen.getByText(title)
  ).closest<HTMLElement>('tr, .card');
  if (row === null) throw new Error(`no row for ${title}`);
  return row;
}

function locationText(): string | null {
  return screen.getByTestId('location').textContent;
}

describe('the library playlists', () => {
  it('a11y: the playlists section has no axe violations', async () => {
    renderLibrary(
      portsWith({
        playlists: { list: () => Promise.resolve({ items: [playlistOf()], total: 1 }) },
      }),
    );
    await screen.findByRole('link', { name: 'Morning' });

    await expectAccessible();
  });

  it('a11y: the tracks section with ready, pending and failed tracks has no axe violations', async () => {
    renderLibrary(
      portsWith({
        library: {
          tracks: () =>
            Promise.resolve(
              trackPageOf([
                trackOf(),
                trackOf({ id: 'track-2', title: 'Second Wind', status: 'pending' }),
                trackOf({ id: 'track-3', title: 'Third Rail', status: 'failed' }),
              ]),
            ),
        },
      }),
      '/library?view=tracks',
    );
    await screen.findByText('Third Rail');

    await expectAccessible();
  });

  it('a11y: the albums and artists sections have no axe violations', async () => {
    renderLibrary(
      portsWith({
        library: {
          albums: () => Promise.resolve({ items: [albumOf()], total: 1 }),
          artists: () => Promise.resolve({ items: [artistOf()], total: 1 }),
        },
      }),
      '/library?view=albums',
    );
    await screen.findByRole('link', { name: 'Dawn' });
    await expectAccessible();

    await userEvent.click(screen.getByRole('button', { name: 'Artists' }));
    await screen.findByRole('link', { name: 'Ada Artist' });
    await expectAccessible();
  });

  it('shows a loading state, then the playlists as links, most recent first', async () => {
    const reply = deferred<{ items: ReturnType<typeof playlistOf>[]; total: number }>();
    const asked: string[] = [];
    renderLibrary(
      portsWith({
        playlists: {
          list: (request) => {
            asked.push(request.sort);
            return reply.promise;
          },
        },
      }),
    );

    expect(await screen.findByText('Loading your playlists…')).toBeInTheDocument();
    reply.resolve({ items: [playlistOf({ id: 'p 1', name: 'Morning' })], total: 1 });

    const link = await screen.findByRole('link', { name: 'Morning' });
    expect(link).toHaveAttribute('href', '/library/playlists/p%201');
    expect(rowOf('Morning')).toHaveTextContent('2 songs');
    expect(asked).toEqual(['recent']);
    expect(screen.getByRole('searchbox')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Playlists' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
  });

  it('shows how many playlists the server counted, and when each was last updated', async () => {
    renderLibrary(
      portsWith({
        playlists: {
          list: () =>
            Promise.resolve({
              items: [playlistOf({ name: 'Morning', trackCount: 2, updatedAt: UPDATED_AT })],
              total: SERVER_PLAYLISTS,
            }),
        },
      }),
    );

    expect(await screen.findByText('12 playlists')).toBeVisible();
    expect(rowOf('Morning')).toHaveTextContent('2 songs · Updated Apr 9, 2026');
  });

  it('asks the server for A to Z when the person picks it, and keeps the pick in the address', async () => {
    const asked: string[] = [];
    const user = renderLibrary(
      portsWith({
        playlists: {
          list: (request) => {
            asked.push(request.sort);
            return Promise.resolve({ items: [playlistOf()], total: 1 });
          },
        },
      }),
    );
    await screen.findByRole('link', { name: 'Morning' });

    await user.selectOptions(screen.getByLabelText('Sort by'), 'A–Z');

    await screen.findByRole('link', { name: 'Morning' });
    expect(asked).toEqual(['recent', 'az']);
    expect(locationText()).toBe('/library?sort=az');
  });

  it('says why it is empty and what to do', async () => {
    renderLibrary(portsWith({}));

    expect(await screen.findByText(NO_PLAYLISTS)).toBeInTheDocument();
    expect(screen.getAllByRole('button', { name: 'New playlist' })).toHaveLength(HEADER_AND_EMPTY);
  });

  it('[library-browse.playlists.retry] says what failed and retries on request', async () => {
    let calls = 0;
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        playlists: {
          list: () => {
            calls += 1;
            return calls === 1
              ? Promise.reject(new NetworkFailure('unreachable', 'down'))
              : Promise.resolve({ items: [playlistOf()], total: 1 });
          },
        },
      }),
      undefined,
      null,
      recorded.telemetry,
    );

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't load your playlists. You seem to be offline. Try again.",
    );
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('link', { name: 'Morning' })).toBeInTheDocument();
    expect(performedActions(recorded)).toEqual([{ action: 'library-browse.playlists.retry' }]);
  });

  it('[library-browse.albums.retry] retries the albums list and records the act', async () => {
    let calls = 0;
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        library: {
          albums: () => {
            calls += 1;
            return calls === 1
              ? Promise.reject(new NetworkFailure('unreachable', 'down'))
              : Promise.resolve({ items: [albumOf()], total: 1 });
          },
        },
      }),
      '/library?view=albums',
      null,
      recorded.telemetry,
    );

    await user.click(await screen.findByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('link', { name: albumOf().album })).toBeInTheDocument();
    expect(performedActions(recorded)).toEqual([{ action: 'library-browse.albums.retry' }]);
  });

  it('[library-browse.artists.retry] retries the artists list and records the act', async () => {
    let calls = 0;
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        library: {
          artists: () => {
            calls += 1;
            return calls === 1
              ? Promise.reject(new NetworkFailure('unreachable', 'down'))
              : Promise.resolve({ items: [artistOf()], total: 1 });
          },
        },
      }),
      '/library?view=artists',
      null,
      recorded.telemetry,
    );

    await user.click(await screen.findByRole('button', { name: 'Try again' }));

    expect(await screen.findByText(artistOf().artist)).toBeInTheDocument();
    expect(performedActions(recorded)).toEqual([{ action: 'library-browse.artists.retry' }]);
  });

  it('[playlists.create] creates a playlist from the dialog and opens it', async () => {
    const created: string[] = [];
    const user = renderLibrary(
      portsWith({
        playlists: {
          create: (name) => {
            created.push(name);
            return Promise.resolve(playlistOf({ id: 'new-1', name }));
          },
          detail: () => Promise.reject(new ApiError(NOT_FOUND, 'later', undefined)),
        },
      }),
    );

    await user.click(await screen.findByRole('button', { name: 'New playlist' }));
    const dialog = screen.getByRole('dialog', { name: 'New playlist' });
    await user.click(within(dialog).getByRole('button', { name: 'Create' }));

    expect(within(dialog).getByRole('alert')).toHaveTextContent('Give the playlist a name.');
    await user.type(within(dialog).getByLabelText('Playlist name'), '  Road trip {Enter}');

    expect(await screen.findByText('This playlist no longer exists.')).toBeInTheDocument();
    expect(created).toEqual(['Road trip']);
    expect(locationText()).toBe('/library/playlists/new-1');
  });

  it('keeps the name and the key when creating fails, so a retry makes one playlist', async () => {
    const keys: string[] = [];
    let attempts = 0;
    const user = renderLibrary(
      portsWith({
        newKey: () => `key-${String(keys.length + 1)}`,
        playlists: {
          create: (name, key) => {
            keys.push(key);
            attempts += 1;
            return attempts === 1
              ? Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined))
              : Promise.resolve(playlistOf({ id: 'new-1', name }));
          },
          detail: () => Promise.reject(new ApiError(NOT_FOUND, 'later', undefined)),
        },
      }),
    );
    await user.click(await screen.findByRole('button', { name: 'New playlist' }));
    const dialog = screen.getByRole('dialog', { name: 'New playlist' });
    await user.type(within(dialog).getByLabelText('Playlist name'), 'Road trip');

    await user.click(within(dialog).getByRole('button', { name: 'Create' }));

    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      "Couldn't create the playlist. The server had a problem. Try again.",
    );
    expect(within(dialog).getByLabelText('Playlist name')).toHaveValue('Road trip');
    await user.click(within(dialog).getByRole('button', { name: 'Create' }));

    await screen.findByText('This playlist no longer exists.');
    expect(keys).toEqual(['key-1', 'key-1']);
  });
});

describe('the library tracks', () => {
  it('lists tracks with their length and status, and asks for the section, sort and search in the address', async () => {
    const asked: TrackRequest[] = [];
    renderLibrary(
      portsWith({
        library: {
          tracks: (request) => {
            asked.push(request);
            return Promise.resolve(
              trackPageOf([
                trackOf({ id: 'a', title: 'First Light' }),
                trackOf({ id: 'b', title: 'Slow Tide', status: 'pending', durationSeconds: null }),
                trackOf({ id: 'c', title: 'Odd One', status: 'unknown' }),
              ]),
            );
          },
        },
      }),
      '/library?view=tracks&sort=year&q=light',
    );

    expect(await screen.findByText('First Light')).toBeInTheDocument();
    expect(asked[0]).toMatchObject({ scope: { by: 'all' }, q: 'light', sort: 'year', offset: 0 });
    expect(rowOf('First Light')).toHaveTextContent('3:35');
    expect(rowOf('First Light')).toHaveTextContent('In library');
    expect(rowOf('Slow Tide')).toHaveTextContent('Downloading…');
    expect(rowOf('Odd One')).toHaveTextContent('In library');
    expect(screen.getByText('3 songs')).toBeInTheDocument();
    expect(screen.getByLabelText('Sort by')).toHaveValue('year');
  });

  it('[library-browse.query.submit] sends a typed search to the server on submit and keeps it in the address', async () => {
    const asked: string[] = [];
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: (request) => {
            asked.push(request.q);
            return Promise.resolve(trackPageOf([trackOf()]));
          },
        },
      }),
      TRACKS,
    );
    await screen.findByText('First Light');

    await user.type(screen.getByRole('searchbox', { name: 'Search your library' }), 'dawn{Enter}');

    expect(await screen.findByText('First Light')).toBeInTheDocument();
    expect(asked).toEqual(['', 'dawn']);
    expect(locationText()).toBe('/library?view=tracks&q=dawn');
  });

  it('does not search for one letter and says why', async () => {
    const asked: string[] = [];
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: (request) => {
            asked.push(request.q);
            return Promise.resolve(trackPageOf([trackOf()]));
          },
        },
      }),
      TRACKS,
    );
    await screen.findByText('First Light');

    await user.type(screen.getByRole('searchbox'), 'd{Enter}');

    expect(screen.getByText('Type at least 2 characters to search.')).toBeInTheDocument();
    expect(asked).toEqual(['']);
  });

  it('says nothing matched a search, and offers the whole library back', async () => {
    const user = renderLibrary(portsWith({}), '/library?view=tracks&q=zzz');

    expect(await screen.findByText('No songs match.')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Clear' }));

    expect(await screen.findByText(NO_TRACKS)).toBeInTheDocument();
    expect(locationText()).toBe('/library?view=tracks');
  });

  it('says no albums matched a search, and not that there are none', async () => {
    renderLibrary(portsWith({}), '/library?view=albums&q=zzz');

    expect(await screen.findByText('No albums match.')).toBeInTheDocument();
    expect(screen.queryByText(NO_ALBUMS)).not.toBeInTheDocument();
  });

  it('says no artists matched a search, and not that there are none', async () => {
    renderLibrary(portsWith({}), '/library?view=artists&q=zzz');

    expect(await screen.findByText('No artists match.')).toBeInTheDocument();
    expect(screen.queryByText(NO_ARTISTS)).not.toBeInTheDocument();
  });

  it('says there are no albums or artists yet when nothing was searched for', async () => {
    renderLibrary(portsWith({}), '/library?view=albums');
    expect(await screen.findByText(NO_ALBUMS)).toBeInTheDocument();

    await userEvent.click(screen.getByRole('button', { name: 'Artists' }));
    expect(await screen.findByText(NO_ARTISTS)).toBeInTheDocument();
  });

  it('loads the next page from where the last one ended and keeps the first', async () => {
    const offsets: number[] = [];
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: (request) => {
            offsets.push(request.offset);
            return Promise.resolve(
              request.offset === 0
                ? trackPageOf([trackOf({ id: 'a', title: 'First Light' })], {
                    total: TOTAL_TRACKS,
                    hasMore: true,
                  })
                : trackPageOf([trackOf({ id: 'b', title: 'Late Page' })], {
                    total: TOTAL_TRACKS,
                    offset: PAGE_SIZE,
                  }),
            );
          },
        },
      }),
      TRACKS,
    );

    await user.click(await screen.findByRole('button', { name: 'Load more' }));

    expect(await screen.findByText('Late Page')).toBeInTheDocument();
    expect(screen.getByText('First Light')).toBeInTheDocument();
    expect(offsets).toEqual([0, 1]);
    expect(screen.queryByRole('button', { name: 'Load more' })).not.toBeInTheDocument();
  });

  it('says it could not load, and shows a failed next page without losing the first', async () => {
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: (request) =>
            request.offset === 0
              ? Promise.resolve(trackPageOf([trackOf()], { hasMore: true }))
              : Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined)),
        },
      }),
      TRACKS,
    );

    await user.click(await screen.findByRole('button', { name: 'Load more' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't load your songs. The server had a problem. Try again.",
    );
    expect(screen.getByText('First Light')).toBeInTheDocument();
  });

  it('plays from the chosen track onwards, skipping what has not downloaded, and shows the player notice', async () => {
    const playback = recordingLibraryPlayback(PLAYER_NOTICE);
    const user = renderLibrary(
      portsWith({
        playback: playback.port,
        library: {
          tracks: () =>
            Promise.resolve(
              trackPageOf([
                trackOf({ id: 'a', title: 'First Light' }),
                trackOf({ id: 'b', title: 'Slow Tide' }),
                trackOf({ id: 'c', title: 'Not Yet', status: 'pending' }),
                trackOf({ id: 'd', title: 'Last One' }),
              ]),
            ),
        },
      }),
      TRACKS,
    );
    await screen.findByText('Slow Tide');

    await user.click(within(rowOf('Slow Tide')).getByRole('button', { name: 'Play Slow Tide' }));

    expect(playback.requests).toHaveLength(1);
    expect(playback.requests[0]?.tracks.map((track) => track.trackId)).toEqual(['b', 'd']);
    expect(screen.getByText(PLAYER_NOTICE)).toBeInTheDocument();
    expect(
      within(rowOf('Not Yet')).queryByRole('button', { name: PLAY_BUTTON }),
    ).not.toBeInTheDocument();
  });

  it('queues a track next or last, and only for tracks that have downloaded', async () => {
    const playback = recordingLibraryPlayback(null);
    const user = renderLibrary(
      portsWith({
        playback: playback.port,
        library: {
          tracks: () =>
            Promise.resolve(
              trackPageOf([
                trackOf({ id: 'a', title: 'First Light' }),
                trackOf({ id: 'c', title: 'Not Yet', status: 'pending' }),
              ]),
            ),
        },
      }),
      TRACKS,
    );
    await screen.findByText('First Light');

    await chooseRowAction(user, 'First Light', 'Play next');
    await chooseRowAction(user, 'First Light', 'Add to queue');

    expect(playback.queued.map((request) => [request.where, request.track.trackId])).toEqual([
      ['next', 'a'],
      ['last', 'a'],
    ]);
    await openRowMenu(user, 'Not Yet');
    expect(screen.queryByRole('button', { name: 'Add to queue' })).not.toBeInTheDocument();
  });

  it('tells the player which downloaded tracks are on screen so it can get them ready', async () => {
    const playback = recordingLibraryPlayback(null);
    renderLibrary(
      portsWith({
        playback: playback.port,
        library: {
          tracks: () =>
            Promise.resolve(
              trackPageOf([
                trackOf({ id: 'a', title: 'First Light' }),
                trackOf({ id: 'c', title: 'Not Yet', status: 'pending' }),
              ]),
            ),
        },
      }),
      TRACKS,
    );
    await screen.findByText('First Light');

    expect(playback.warmed.at(-1)).toEqual(['a']);
  });

  it('[acquisition.track.retry] retries a failed download once, shows it is working, and refreshes the row', async () => {
    const retried = deferred<undefined>();
    const retriedIds: string[] = [];
    let status: 'failed' | 'pending' = 'failed';
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () =>
            Promise.resolve(trackPageOf([trackOf({ id: 'f', title: 'Broken', status })])),
          retryDownload: async (trackId) => {
            retriedIds.push(trackId);
            await retried.promise;
            status = 'pending';
          },
        },
      }),
      TRACKS,
    );
    await screen.findByText('Broken');
    expect(rowOf('Broken')).toHaveTextContent('Download failed');

    await chooseRowAction(user, 'Broken', 'Retry download');

    expect(await within(rowOf('Broken')).findByText('Retrying…')).toBeInTheDocument();
    await openRowMenu(user, 'Broken');
    expect(screen.getByRole('button', { name: 'Retrying…' })).toBeDisabled();
    await user.keyboard('{Escape}');
    retried.resolve(undefined);

    await waitFor(() => {
      expect(rowOf('Broken')).toHaveTextContent('Downloading…');
    });
    expect(retriedIds).toEqual(['f']);
  });

  it('says a retry failed and lets the person try again', async () => {
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () =>
            Promise.resolve(trackPageOf([trackOf({ title: 'Broken', status: 'failed' })])),
          retryDownload: () => Promise.reject(new NetworkFailure('timeout', 'slow')),
        },
      }),
      TRACKS,
    );

    await chooseRowAction(user, 'Broken', 'Retry download');

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't retry the download. The server took too long to answer. Try again.",
    );
    await openRowMenu(user, 'Broken');
    expect(screen.getByRole('button', { name: 'Retry download' })).toBeEnabled();
  });
});

describe('deleting a track', () => {
  function deletingPorts(deleteTrack: (id: string) => Promise<void>) {
    let gone = false;
    return portsWith({
      library: {
        tracks: () =>
          Promise.resolve(gone ? trackPageOf([]) : trackPageOf([trackOf({ title: 'Doomed' })])),
        deleteTrack: async (id) => {
          try {
            await deleteTrack(id);
          } finally {
            gone = true;
          }
        },
      },
    });
  }

  it('[library-browse.track-delete.cancel] asks first, and does nothing when the person cancels', async () => {
    const deleted: string[] = [];
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      deletingPorts((id) => {
        deleted.push(id);
        return Promise.resolve();
      }),
      TRACKS,
      null,
      recorded.telemetry,
    );

    await chooseRowAction(user, 'Doomed', 'Delete');
    const dialog = screen.getByRole('dialog', { name: 'Delete song' });
    expect(dialog).toHaveTextContent('Delete Doomed — Ada Artist from your library?');
    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(deleted).toEqual([]);
    expect(performedActions(recorded)).toContainEqual({
      action: 'library-browse.track-delete.cancel',
    });
    expect(screen.getByText('Doomed')).toBeInTheDocument();
  });

  it('[library-browse.track.delete] deletes after the person confirms, and the track leaves the list', async () => {
    const deleted: string[] = [];
    const user = renderLibrary(
      deletingPorts((id) => {
        deleted.push(id);
        return Promise.resolve();
      }),
      TRACKS,
    );

    await chooseRowAction(user, 'Doomed', 'Delete');
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Delete' }));

    expect(await screen.findByText(NO_TRACKS)).toBeInTheDocument();
    expect(deleted).toEqual(['track-1']);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('counts a track that is already gone as deleted', async () => {
    const user = renderLibrary(
      deletingPorts(() =>
        Promise.reject(new ApiError(NOT_FOUND, 'gone', 'library.track_not_found')),
      ),
      TRACKS,
    );

    await chooseRowAction(user, 'Doomed', 'Delete');
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Delete' }));

    expect(await screen.findByText(NO_TRACKS)).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('keeps the dialog and says what failed, so the person can try again', async () => {
    let attempts = 0;
    const user = renderLibrary(
      deletingPorts(() => {
        attempts += 1;
        return attempts === 1
          ? Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined))
          : Promise.resolve();
      }),
      TRACKS,
    );
    await chooseRowAction(user, 'Doomed', 'Delete');
    const dialog = screen.getByRole('dialog');

    await user.click(within(dialog).getByRole('button', { name: 'Delete' }));

    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      "Couldn't delete the song. The server had a problem. Try again.",
    );
    await user.click(within(dialog).getByRole('button', { name: 'Delete' }));
    expect(await screen.findByText(NO_TRACKS)).toBeInTheDocument();
  });
});

describe('playing the whole library', () => {
  function pagedPorts(playback: ReturnType<typeof recordingLibraryPlayback>, failSecond = false) {
    return portsWith({
      playback: playback.port,
      library: {
        tracks: (request) => {
          if (request.offset === 0) {
            return Promise.resolve(
              trackPageOf([trackOf({ id: 'a', title: 'One' })], { hasMore: true, total: 3 }),
            );
          }
          return failSecond
            ? Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined))
            : Promise.resolve(
                trackPageOf(
                  [
                    trackOf({ id: 'b', title: 'Two', status: 'pending' }),
                    trackOf({ id: 'c', title: 'Three' }),
                  ],
                  { offset: 1, total: 3 },
                ),
              );
        },
      },
    });
  }

  it('[library-browse.play-all] loads every page, then plays the ready tracks from the top', async () => {
    const playback = recordingLibraryPlayback(null);
    const user = renderLibrary(pagedPorts(playback), TRACKS);
    await user.click(await screen.findByRole('button', { name: 'Play all' }));

    await waitFor(() => {
      expect(playback.requests).toHaveLength(1);
    });
    expect(playback.requests[0]?.tracks.map((track) => track.trackId)).toEqual(['a', 'c']);
  });

  it('[library-browse.shuffle] shuffles the whole library through the shuffle port', async () => {
    const playback = recordingLibraryPlayback(null);
    const user = renderLibrary(pagedPorts(playback), TRACKS);
    await user.click(await screen.findByRole('button', { name: 'Shuffle' }));

    await waitFor(() => {
      expect(playback.shuffles).toHaveLength(1);
    });
    expect(playback.shuffles[0]?.tracks.map((track) => track.trackId)).toEqual(['a', 'c']);
    expect(playback.requests).toEqual([]);
  });

  it('plays what loaded and says so when a later page fails', async () => {
    const playback = recordingLibraryPlayback(null);
    const user = renderLibrary(pagedPorts(playback, true), TRACKS);
    await user.click(await screen.findByRole('button', { name: 'Play all' }));

    expect(await screen.findByText(PARTIAL_LOAD)).toBeInTheDocument();
    expect(playback.requests[0]?.tracks.map((track) => track.trackId)).toEqual(['a']);
  });

  it('says nothing is ready, not "only 0", when a later page fails and nothing loaded can play', async () => {
    const playback = recordingLibraryPlayback('Nothing here is ready to play yet.');
    const ports = portsWith({
      playback: playback.port,
      library: {
        tracks: (request) =>
          request.offset === 0
            ? Promise.resolve(
                trackPageOf([trackOf({ id: 'a', title: 'One', status: 'pending' })], {
                  hasMore: true,
                  total: 2,
                }),
              )
            : Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined)),
      },
    });
    const user = renderLibrary(ports, TRACKS);
    await user.click(await screen.findByRole('button', { name: 'Play all' }));

    expect(await screen.findByText('Nothing here is ready to play yet.')).toBeInTheDocument();
    expect(screen.queryByText(PARTIAL_LOAD_ANY)).not.toBeInTheDocument();
  });

  it('offers neither when there are no tracks', async () => {
    renderLibrary(portsWith({}), TRACKS);
    await screen.findByText(NO_TRACKS);

    expect(screen.queryByRole('button', { name: 'Play all' })).not.toBeInTheDocument();
  });
});

describe('selecting several tracks', () => {
  function listing(
    deleteTrack: (id: string) => Promise<void>,
    playback = recordingLibraryPlayback(null),
  ) {
    const gone = new Set<string>();
    return {
      playback,
      ports: portsWith({
        playback: playback.port,
        library: {
          tracks: () =>
            Promise.resolve(
              trackPageOf(
                [
                  trackOf({ id: 'a', title: 'One' }),
                  trackOf({ id: 'b', title: 'Two', status: 'pending' }),
                  trackOf({ id: 'c', title: 'Three' }),
                ].filter((track) => !gone.has(track.id)),
              ),
            ),
          deleteTrack: async (id) => {
            await deleteTrack(id);
            gone.add(id);
          },
        },
      }),
    };
  }

  it('a11y: the selection bar has no axe violations', async () => {
    const user = renderLibrary(listing(() => Promise.resolve()).ports, TRACKS);
    await user.click(await screen.findByRole('button', { name: 'Select' }));
    await user.click(screen.getByRole('checkbox', { name: 'Select One' }));

    await expectAccessible();
  });

  it('puts the selection bar before the rows, so the keyboard reaches its actions without passing every row', async () => {
    const user = renderLibrary(listing(() => Promise.resolve()).ports, TRACKS);
    await user.click(await screen.findByRole('button', { name: 'Select' }));

    const toolbar = screen.getByRole('toolbar');
    const firstRow = screen.getByRole('checkbox', { name: 'Select One' });

    expect(toolbar.compareDocumentPosition(firstRow) & Node.DOCUMENT_POSITION_FOLLOWING).not.toBe(
      0,
    );
  });

  it('[library-selection.begin] [library-selection.select-all] [library-selection.cancel] counts the picks, selects all, and clears on cancel', async () => {
    const user = renderLibrary(listing(() => Promise.resolve()).ports, TRACKS);
    await user.click(await screen.findByRole('button', { name: 'Select' }));
    expect(screen.getByRole('button', { name: 'Delete' })).toBeDisabled();

    await user.click(screen.getByRole('checkbox', { name: 'Select One' }));
    expect(screen.getByText('1 selected')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Select all' }));
    expect(screen.getByText('3 selected')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Deselect all' }));
    expect(screen.getByText('0 selected')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Cancel' }));
    expect(screen.queryByRole('checkbox')).not.toBeInTheDocument();
    expect(screen.getByRole('button', { name: 'Play all' })).toBeInTheDocument();
  });

  it('[library-selection.queue] queues only the ready picks at the end', async () => {
    const { ports, playback } = listing(() => Promise.resolve());
    const user = renderLibrary(ports, TRACKS);
    await user.click(await screen.findByRole('button', { name: 'Select' }));
    await user.click(screen.getByRole('button', { name: 'Select all' }));

    await user.click(screen.getByRole('button', { name: 'Add to queue' }));

    expect(playback.queued.map((request) => [request.where, request.track.trackId])).toEqual([
      ['last', 'a'],
      ['last', 'c'],
    ]);
    expect(screen.queryByRole('checkbox')).not.toBeInTheDocument();
  });

  it('[library-selection.delete.cancel] asks first, and deletes nothing when the person cancels', async () => {
    const deleted: string[] = [];
    const recorded = recordingTelemetry();
    const { ports } = listing((id) => {
      deleted.push(id);
      return Promise.resolve();
    });
    const user = renderLibrary(ports, TRACKS, null, recorded.telemetry);
    await user.click(await screen.findByRole('button', { name: 'Select' }));
    await user.click(screen.getByRole('checkbox', { name: 'Select One' }));
    await user.click(screen.getByRole('checkbox', { name: 'Select Two' }));

    await user.click(screen.getByRole('button', { name: 'Delete' }));
    const dialog = screen.getByRole('dialog', { name: 'Delete songs' });
    expect(dialog).toHaveTextContent('Delete 2 songs from your library?');
    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }));

    expect(deleted).toEqual([]);
    expect(screen.getByText('2 selected')).toBeInTheDocument();
    expect(performedActions(recorded)).toContainEqual({
      action: 'library-selection.delete.cancel',
    });
  });

  it('[library-selection.delete.confirm] deletes every pick once confirmed, leaves selection, and the tracks leave the list', async () => {
    const deleted: string[] = [];
    const recorded = recordingTelemetry();
    const { ports } = listing((id) => {
      deleted.push(id);
      return Promise.resolve();
    });
    const user = renderLibrary(ports, TRACKS, null, recorded.telemetry);
    await user.click(await screen.findByRole('button', { name: 'Select' }));
    await user.click(screen.getByRole('checkbox', { name: 'Select One' }));
    await user.click(screen.getByRole('checkbox', { name: 'Select Three' }));
    await user.click(screen.getByRole('button', { name: 'Delete' }));

    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Delete' }));

    await waitFor(() => {
      expect(screen.queryByText('One')).not.toBeInTheDocument();
    });
    expect(deleted).toEqual(expect.arrayContaining(['a', 'c']));
    expect(deleted).not.toContain('b');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(screen.queryByRole('checkbox', { name: 'Select Two' })).not.toBeInTheDocument();
    expect(performedActions(recorded)).toContainEqual({
      action: 'library-selection.delete.confirm',
    });
  });

  it('keeps the dialog, says how many failed, and retries only those', async () => {
    const attempts: string[] = [];
    let broken = true;
    const { ports } = listing((id) => {
      attempts.push(id);
      return id === 'c' && broken
        ? Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined))
        : Promise.resolve();
    });
    const user = renderLibrary(ports, TRACKS);
    await user.click(await screen.findByRole('button', { name: 'Select' }));
    await user.click(screen.getByRole('checkbox', { name: 'Select One' }));
    await user.click(screen.getByRole('checkbox', { name: 'Select Three' }));
    await user.click(screen.getByRole('button', { name: 'Delete' }));
    const dialog = screen.getByRole('dialog');

    await user.click(within(dialog).getByRole('button', { name: 'Delete' }));

    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      "Couldn't delete 1 of the songs. The server had a problem. Try again.",
    );
    broken = false;
    await user.click(within(dialog).getByRole('button', { name: 'Delete' }));

    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    expect(attempts).toEqual(['a', 'c', 'c']);
  });

  it('counts a track that is already gone as deleted', async () => {
    const { ports } = listing(() =>
      Promise.reject(new ApiError(NOT_FOUND, 'gone', 'library.track_not_found')),
    );
    const user = renderLibrary(ports, TRACKS);
    await user.click(await screen.findByRole('button', { name: 'Select' }));
    await user.click(screen.getByRole('checkbox', { name: 'Select One' }));
    await user.click(screen.getByRole('button', { name: 'Delete' }));

    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Delete' }));

    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
});

describe('the library page controls', () => {
  it('[playlists.new.open] [playlists.name.cancel] opening the new playlist dialog and cancelling it are recorded', async () => {
    const recorded = recordingTelemetry();
    const user = renderLibrary(portsWith({}), TRACKS, null, recorded.telemetry);

    await user.click(await screen.findByRole('button', { name: 'New playlist' }));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Cancel' }));

    expect(performedActions(recorded)).toEqual([
      { action: 'playlists.new.open' },
      { action: 'playlists.name.cancel' },
    ]);
  });

  it('[library-browse.query.clear] clearing the library search is recorded', async () => {
    const recorded = recordingTelemetry();
    const user = renderLibrary(portsWith({}), TRACKS, null, recorded.telemetry);
    await user.type(await screen.findByRole('searchbox'), 'ab');

    await user.click(screen.getByRole('button', { name: 'Clear' }));

    expect(performedActions(recorded)).toEqual([{ action: 'library-browse.query.clear' }]);
  });

  it('[library-browse.more.load] loading the next page is recorded', async () => {
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () =>
            Promise.resolve(trackPageOf([trackOf()], { total: TOTAL_TRACKS, hasMore: true })),
        },
      }),
      TRACKS,
      null,
      recorded.telemetry,
    );

    await user.click(await screen.findByRole('button', { name: 'Load more' }));

    expect(performedActions(recorded)).toContainEqual({ action: 'library-browse.more.load' });
  });

  it('[library-selection.playlist.add] [library-selection.delete.open] adding the selection to a playlist and asking to delete it are recorded', async () => {
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () => Promise.resolve(trackPageOf([trackOf({ id: 'a', title: 'First Light' })])),
        },
      }),
      TRACKS,
      null,
      recorded.telemetry,
    );
    await user.click(await screen.findByRole('button', { name: 'Select' }));
    await user.click(screen.getByRole('checkbox', { name: 'Select First Light' }));
    const before = performedActions(recorded).length;

    await user.click(screen.getByRole('button', { name: 'Delete' }));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Cancel' }));
    await user.click(screen.getByRole('button', { name: 'Add to playlist' }));
    await user.click(await screen.findByRole('button', { name: 'Done' }));

    expect(performedActions(recorded).slice(before)).toEqual([
      { action: 'library-selection.delete.open' },
      { action: 'library-selection.delete.cancel' },
      { action: 'library-selection.playlist.add' },
      { action: 'playlists.picker.cancel' },
    ]);
  });
});

describe('the library albums and artists', () => {
  it('lists albums A to Z by default as links to their own library page', async () => {
    const asked: PageRequest[] = [];
    renderLibrary(
      portsWith({
        library: {
          albums: (request) => {
            asked.push(request);
            return Promise.resolve({
              items: [albumOf({ identityKey: 'alb/1', album: 'Dawn', artist: 'Ada Artist' })],
              total: 1,
            });
          },
        },
      }),
      '/library?view=albums',
    );

    const link = await screen.findByRole('link', { name: 'Dawn' });

    expect(link).toHaveAttribute('href', '/library/albums/alb%2F1?title=Dawn&by=Ada+Artist');
    expect(rowOf('Dawn')).toHaveTextContent('Ada Artist · 1999 · 3 songs');
    expect(asked[0]).toMatchObject({ sort: 'az', q: '', offset: 0 });
  });

  it('lists the albums as a list, so a screen reader announces how many there are', async () => {
    renderLibrary(
      portsWith({
        library: {
          albums: () =>
            Promise.resolve({
              items: [
                albumOf({ identityKey: 'alb/1', album: 'Dawn' }),
                albumOf({ identityKey: 'alb/2', album: 'Dusk' }),
              ],
              total: TWO_ALBUMS,
            }),
        },
      }),
      '/library?view=albums',
    );

    await screen.findByRole('link', { name: 'Dawn' });
    const list = screen
      .getAllByRole('list')
      .find((candidate) => within(candidate).queryByRole('link', { name: 'Dawn' }) !== null);
    if (list === undefined) throw new Error('the albums are not in a list');

    expect(within(list).getAllByRole('listitem')).toHaveLength(TWO_ALBUMS);
    expect(within(list).getByRole('link', { name: 'Dusk' })).toBeInTheDocument();
  });

  it('lists artists and offers no year sort for them', async () => {
    renderLibrary(
      portsWith({
        library: {
          artists: () => Promise.resolve({ items: [artistOf({ identityKey: 'art-1' })], total: 1 }),
        },
      }),
      '/library?view=artists&sort=year',
    );

    const link = await screen.findByRole('link', { name: 'Ada Artist' });

    expect(link).toHaveAttribute('href', '/library/artists/art-1?title=Ada+Artist');
    expect(screen.getByLabelText('Sort by')).toHaveValue('az');
    expect(screen.queryByRole('option', { name: 'Year' })).not.toBeInTheDocument();
  });

  it('[library-browse.filter.select] switches section with the chips and resets the sort to that section default', async () => {
    const user = renderLibrary(portsWith({}), '/library?sort=az');
    await screen.findByText(NO_PLAYLISTS);

    await user.click(screen.getByRole('button', { name: 'Albums' }));

    expect(await screen.findByText('Save an album to see it here.')).toBeInTheDocument();
    expect(locationText()).toBe('/library?view=albums');
    await user.click(screen.getByRole('button', { name: 'Songs' }));
    expect(await screen.findByText(NO_TRACKS)).toBeInTheDocument();
    expect(locationText()).toBe('/library?view=tracks');
  });
});
