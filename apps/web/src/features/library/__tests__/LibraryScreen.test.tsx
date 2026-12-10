import { screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { ApiError, NetworkFailure } from '@shared/failure';
import type { PageRequest, TrackRequest } from '@features/library/ports/libraryPorts';
import { expectAccessible } from '@testing/axe';
import { deferred } from '@testing/fakeAuthSource';
import {
  albumOf,
  artistOf,
  playlistOf,
  recordingLibraryPlayback,
  trackOf,
  trackPageOf,
} from '@testing/libraryFakes';
import { portsWith, renderLibrary } from '@features/library/__tests__/libraryHarness';

const NOT_FOUND = 404;
const SERVER_ERROR = 500;
const TOTAL_TRACKS = 60;
const PAGE_SIZE = 50;
const PLAYER_NOTICE = 'Player coming soon';
const NO_PLAYLISTS = /No playlists yet/;
const NO_TRACKS = /No tracks yet/;
const PLAY_BUTTON = /Play/;

function rowOf(title: string): HTMLElement {
  const row = screen.getByText(title).closest('li');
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
    expect(rowOf('Morning')).toHaveTextContent('2 tracks');
    expect(asked).toEqual(['recent']);
    expect(screen.getByRole('button', { name: 'Playlists' })).toHaveAttribute(
      'aria-pressed',
      'true',
    );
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
    expect(screen.getByRole('button', { name: 'New playlist' })).toBeInTheDocument();
  });

  it('says what failed and retries on request', async () => {
    let calls = 0;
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
    );

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't load your playlists. You seem to be offline. Try again.",
    );
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('link', { name: 'Morning' })).toBeInTheDocument();
  });

  it('creates a playlist from the dialog and opens it', async () => {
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
  const TRACKS = '/library?view=tracks';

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
    expect(rowOf('First Light')).toHaveTextContent('3:35 · In library');
    expect(rowOf('Slow Tide')).toHaveTextContent('Downloading…');
    expect(rowOf('Odd One')).toHaveTextContent('In library');
    expect(screen.getByText('3 tracks')).toBeInTheDocument();
    expect(screen.getByLabelText('Sort by')).toHaveValue('year');
  });

  it('sends a typed search to the server on submit and keeps it in the address', async () => {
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

    expect(await screen.findByText('No tracks match.')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Clear' }));

    expect(await screen.findByText(NO_TRACKS)).toBeInTheDocument();
    expect(locationText()).toBe('/library?view=tracks');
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
      "Couldn't load your tracks. The server had a problem. Try again.",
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

    await user.click(screen.getByRole('button', { name: 'Play First Light next' }));
    await user.click(screen.getByRole('button', { name: 'Add First Light to the queue' }));

    expect(playback.queued.map((request) => [request.where, request.track.trackId])).toEqual([
      ['next', 'a'],
      ['last', 'a'],
    ]);
    expect(
      within(rowOf('Not Yet')).queryByRole('button', { name: 'Add Not Yet to the queue' }),
    ).not.toBeInTheDocument();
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

  it('retries a failed download once, shows it is working, and refreshes the row', async () => {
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

    await user.click(screen.getByRole('button', { name: 'Retry downloading Broken' }));

    expect(await screen.findByRole('button', { name: 'Retry downloading Broken' })).toBeDisabled();
    await user.click(screen.getByRole('button', { name: 'Retry downloading Broken' }));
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

    await user.click(await screen.findByRole('button', { name: 'Retry downloading Broken' }));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't retry the download. The server took too long to answer. Try again.",
    );
    expect(screen.getByRole('button', { name: 'Retry downloading Broken' })).toBeEnabled();
  });
});

describe('deleting a track', () => {
  const TRACKS = '/library?view=tracks';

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

  it('asks first, and does nothing when the person cancels', async () => {
    const deleted: string[] = [];
    const user = renderLibrary(
      deletingPorts((id) => {
        deleted.push(id);
        return Promise.resolve();
      }),
      TRACKS,
    );

    await user.click(await screen.findByRole('button', { name: 'Delete Doomed' }));
    const dialog = screen.getByRole('dialog', { name: 'Delete track' });
    expect(dialog).toHaveTextContent('Delete Doomed — Ada Artist from your library?');
    await user.click(within(dialog).getByRole('button', { name: 'Cancel' }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(deleted).toEqual([]);
    expect(screen.getByText('Doomed')).toBeInTheDocument();
  });

  it('deletes after the person confirms, and the track leaves the list', async () => {
    const deleted: string[] = [];
    const user = renderLibrary(
      deletingPorts((id) => {
        deleted.push(id);
        return Promise.resolve();
      }),
      TRACKS,
    );

    await user.click(await screen.findByRole('button', { name: 'Delete Doomed' }));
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

    await user.click(await screen.findByRole('button', { name: 'Delete Doomed' }));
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
    await user.click(await screen.findByRole('button', { name: 'Delete Doomed' }));
    const dialog = screen.getByRole('dialog');

    await user.click(within(dialog).getByRole('button', { name: 'Delete' }));

    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      "Couldn't delete the track. The server had a problem. Try again.",
    );
    await user.click(within(dialog).getByRole('button', { name: 'Delete' }));
    expect(await screen.findByText(NO_TRACKS)).toBeInTheDocument();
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
    expect(rowOf('Dawn')).toHaveTextContent('Ada Artist · 1999 · 3 tracks');
    expect(asked[0]).toMatchObject({ sort: 'az', q: '', offset: 0 });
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

  it('switches section with the chips and resets the sort to that section default', async () => {
    const user = renderLibrary(portsWith({}), '/library?sort=az');
    await screen.findByText(NO_PLAYLISTS);

    await user.click(screen.getByRole('button', { name: 'Albums' }));

    expect(await screen.findByText('No albums yet.')).toBeInTheDocument();
    expect(locationText()).toBe('/library?view=albums');
    await user.click(screen.getByRole('button', { name: 'Tracks' }));
    expect(await screen.findByText(NO_TRACKS)).toBeInTheDocument();
    expect(locationText()).toBe('/library?view=tracks');
  });
});
