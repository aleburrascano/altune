import {
  chooseRowAction,
  openRowMenu,
  portsWith,
  renderLibrary,
} from '@features/library/__tests__/libraryHarness';
import { expectAccessible } from '@testing/axe';
import {
  fakeNowPlaying,
  playlistDetailOf,
  playlistOf,
  recordingLibraryPlayback,
  trackOf,
  trackPageOf,
} from '@testing/libraryFakes';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { act, screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const TRACKS = '/library?view=tracks';
const FEAT_MARK = /feat\./;

async function onTracks() {
  const recorded = recordingTelemetry();
  const user = renderLibrary(
    portsWith({
      library: {
        tracks: () =>
          Promise.resolve(
            trackPageOf([trackOf({ id: 'a', title: 'First Light', status: 'ready' })]),
          ),
      },
      playlists: { list: () => Promise.resolve({ items: [playlistOf()], total: 1 }) },
      playback: recordingLibraryPlayback(null).port,
    }),
    TRACKS,
    null,
    recorded.telemetry,
  );
  await screen.findByText('First Light');
  return { user, recorded };
}

describe('the track row controls', () => {
  it('[library-browse.track.play] play records its action', async () => {
    const { user, recorded } = await onTracks();

    await user.click(screen.getByRole('button', { name: 'Play First Light' }));

    expect(performedActions(recorded)).toEqual([{ action: 'library-browse.track.play' }]);
  });

  it('[library-browse.track-menu.open] [library-browse.track.queue] queue next and queue last each record it', async () => {
    const { user, recorded } = await onTracks();

    await chooseRowAction(user, 'First Light', 'Play next');
    await chooseRowAction(user, 'First Light', 'Add to queue');

    expect(performedActions(recorded)).toEqual([
      { action: 'library-browse.track-menu.open' },
      { action: 'library-browse.track.queue' },
      { action: 'library-browse.track-menu.open' },
      { action: 'library-browse.track.queue' },
    ]);
  });

  it('[library-browse.track-number.set] [library-browse.track-number.cancel] opening and cancelling the number dialog are recorded', async () => {
    const { user, recorded } = await onTracks();

    await chooseRowAction(user, 'First Light', 'Set track number');
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Cancel' }));

    expect(performedActions(recorded)).toEqual([
      { action: 'library-browse.track-menu.open' },
      { action: 'library-browse.track-number.set' },
      { action: 'library-browse.track-number.cancel' },
    ]);
  });

  it('[library-browse.track-delete.open] asking to delete a track is recorded', async () => {
    const { user, recorded } = await onTracks();

    await chooseRowAction(user, 'First Light', 'Delete');

    expect(screen.getByRole('dialog')).toBeVisible();
    expect(performedActions(recorded)).toEqual([
      { action: 'library-browse.track-menu.open' },
      { action: 'library-browse.track-delete.open' },
    ]);
  });

  it('[playlists.picker.open] [playlists.new.open] [playlists.name.cancel] [playlists.picker.cancel] the playlist picker, its new playlist button and its Done button are recorded', async () => {
    const { user, recorded } = await onTracks();

    await user.click(screen.getByRole('button', { name: 'Add First Light to a playlist' }));
    const sheet = await screen.findByRole('dialog');
    await user.click(await within(sheet).findByRole('button', { name: 'New playlist' }));
    await user.click(screen.getByRole('button', { name: 'Cancel' }));
    await user.click(await screen.findByRole('button', { name: 'Done' }));

    expect(performedActions(recorded)).toEqual([
      { action: 'playlists.picker.open' },
      { action: 'playlists.new.open' },
      { action: 'playlists.name.cancel' },
      { action: 'playlists.picker.cancel' },
    ]);
  });

  it('a11y: the rows with their menu open have no axe violations', async () => {
    const { user } = await onTracks();
    await openRowMenu(user, 'First Light');

    await expectAccessible();
  });

  it('names every button by text that contains the text it shows', async () => {
    const { user } = await onTracks();
    await openRowMenu(user, 'First Light');

    const mismatched = screen
      .getAllByRole('button')
      .filter((button) => {
        const shown = button.textContent.trim();
        const name = button.getAttribute('aria-label');
        return shown !== '' && name !== null && !name.includes(shown);
      })
      .map((button) => button.textContent);

    expect(mismatched).toEqual([]);
    expect(screen.getByRole('button', { name: 'Play next' })).toBeVisible();
  });

  it('shows the row actions in a menu that names its song, not as a button row', async () => {
    const { user } = await onTracks();
    expect(screen.queryByRole('button', { name: 'Play next' })).not.toBeInTheDocument();

    await openRowMenu(user, 'First Light');

    expect(screen.getByText('First Light · Ada Artist')).toBeVisible();
    expect(screen.getByRole('button', { name: 'Set track number' })).toBeVisible();
  });
});

function enclosing(element: HTMLElement, selector: string): HTMLElement {
  const found = element.closest<HTMLElement>(selector);
  if (found === null) throw new Error(`no ${selector} around the element`);
  return found;
}

function twoTracks() {
  return () =>
    Promise.resolve(
      trackPageOf(
        [trackOf({ id: 'a', title: 'First Light' }), trackOf({ id: 'b', title: 'Dusk' })],
        {
          total: 10,
        },
      ),
    );
}

describe('the row of the song that is playing', () => {
  it('marks it in the songs table and follows the player', async () => {
    const playing = fakeNowPlaying({ trackId: 'a', paused: false });
    renderLibrary(
      portsWith({
        library: { tracks: twoTracks() },
        playback: recordingLibraryPlayback(null, playing.store).port,
      }),
      '/library?view=tracks',
    );
    const first = enclosing(await screen.findByText('First Light'), 'tr');
    const second = enclosing(screen.getByText('Dusk'), 'tr');

    expect(first).toHaveClass('playing');
    expect(within(first).getByRole('img', { name: 'Playing' })).toBeVisible();
    expect(second).not.toHaveClass('playing');
    expect(within(second).queryByRole('img', { name: 'Playing' })).toBeNull();

    act(() => {
      playing.show('b');
    });

    expect(first).not.toHaveClass('playing');
    expect(second).toHaveClass('playing');
  });

  it('marks it in the numbered cell of a playlist and pauses the bars when paused', async () => {
    const playing = fakeNowPlaying({ trackId: 'a', paused: true });
    renderLibrary(
      portsWith({
        playlists: {
          detail: () =>
            Promise.resolve(
              playlistDetailOf({
                tracks: [trackOf({ id: 'a', title: 'First Light' })],
                trackCount: 1,
              }),
            ),
        },
        playback: recordingLibraryPlayback(null, playing.store).port,
      }),
      '/library/playlists/playlist-1',
    );
    const row = enclosing(await screen.findByText('First Light'), 'tr');

    const mark = within(row).getByRole('img', { name: 'Playing' });
    expect(mark.closest('td')).toHaveClass('c-idx');
    expect(mark).toHaveClass('is-paused');
  });

  it('subscribes to the player once, not again on every change', async () => {
    const playing = fakeNowPlaying({ trackId: 'a', paused: false });
    renderLibrary(
      portsWith({
        library: { tracks: twoTracks() },
        playback: recordingLibraryPlayback(null, playing.store).port,
      }),
      TRACKS,
    );
    await screen.findByText('First Light');
    const before = playing.subscriptions();

    act(() => {
      playing.show('b');
    });
    act(() => {
      playing.show('a', true);
    });

    expect(playing.subscriptions()).toBe(before);
  });

  it('still shows an in-flight status on the playing row', async () => {
    const playing = fakeNowPlaying({ trackId: 'a', paused: false });
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () => Promise.resolve(trackPageOf([trackOf({ id: 'a', title: 'First Light' })])),
          reacquire: () => new Promise(() => undefined),
        },
        playback: recordingLibraryPlayback(null, playing.store).port,
      }),
      TRACKS,
    );
    const row = enclosing(await screen.findByText('First Light'), 'tr');
    await chooseRowAction(user, 'First Light', 'Re-acquire audio');

    expect(await within(row).findByText('Re-acquiring…')).toBeVisible();
    expect(within(row).getByRole('img', { name: 'Playing' })).toBeVisible();
  });

  it('a11y: the songs table with a playing row has no axe violations', async () => {
    renderLibrary(
      portsWith({
        library: { tracks: twoTracks() },
        playback: recordingLibraryPlayback(
          null,
          fakeNowPlaying({ trackId: 'a', paused: false }).store,
        ).port,
      }),
      '/library?view=tracks',
    );
    await screen.findByText('First Light');

    await expectAccessible();
  });
});

describe('the album and artist of a row', () => {
  function rows(tracks: ReturnType<typeof trackOf>[]) {
    return renderLibrary(
      portsWith({ library: { tracks: () => Promise.resolve(trackPageOf(tracks)) } }),
      TRACKS,
    );
  }

  it('link to the library album and artist pages from the track keys', async () => {
    rows([trackOf({ id: 'a', albumKey: 'alb-1', artistKey: 'art-1' })]);
    const row = enclosing(await screen.findByText('First Light'), 'tr');

    expect(within(row).getByRole('link', { name: 'Ada Artist' })).toHaveAttribute(
      'href',
      '/library/artists/art-1?title=Ada+Artist',
    );
    expect(within(row).getByRole('link', { name: 'Dawn' })).toHaveAttribute(
      'href',
      '/library/albums/alb-1?title=Dawn',
    );
  });

  it('are plain text when the server sent no key', async () => {
    rows([trackOf({ id: 'a', albumKey: null, artistKey: null })]);
    const row = enclosing(await screen.findByText('First Light'), 'tr');

    expect(within(row).queryByRole('link')).toBeNull();
    expect(within(row).getByText('Dawn')).toBeVisible();
  });

  it('a11y: a table with album and artist links has no axe violations', async () => {
    rows([trackOf({ id: 'a' })]);
    await screen.findByText('First Light');

    await expectAccessible();
  });

  it('link the album of a compilation song with the album artist the server sent', async () => {
    rows([trackOf({ title: 'Cut', album: 'Hits', artist: 'Ada', albumArtist: 'Various Artists' })]);

    const link = await screen.findByRole('link', { name: 'Hits' });

    expect(link.getAttribute('href')).toContain('by=Various+Artists');
  });
});

describe('what the server sent about each song', () => {
  function rows(tracks: ReturnType<typeof trackOf>[]) {
    return renderLibrary(
      portsWith({ library: { tracks: () => Promise.resolve(trackPageOf(tracks)) } }),
      TRACKS,
    );
  }

  it('shows the date each song was added', async () => {
    rows([trackOf({ title: 'First Light', addedAt: '2026-03-05T12:00:00Z' })]);

    expect(await screen.findByRole('columnheader', { name: 'Added' })).toBeVisible();
    expect(screen.getByRole('cell', { name: 'Mar 5, 2026' })).toBeVisible();
  });

  it('names the featured artists next to the artist, each linking to the songs featuring them', async () => {
    rows([
      trackOf({
        title: 'Duet',
        featuredArtists: [{ name: 'Guest Star', mbid: 'm-1', deezerId: 42 }],
      }),
    ]);

    const link = await screen.findByRole('link', { name: 'Songs featuring Guest Star' });

    expect(link).toHaveTextContent('Guest Star');
    expect(link).toHaveAttribute(
      'href',
      '/library/featuring?name=Guest+Star&mbid=m-1&deezer_id=42',
    );
    expect(screen.getByText(FEAT_MARK)).toBeVisible();
  });

  it('says why a failed song failed, the message before the reason, and nothing for a song that did not fail', async () => {
    rows([
      trackOf({
        id: 'a',
        title: 'Lost',
        status: 'failed',
        failureMessage: 'No matching audio was found.',
        failureReason: 'audio missing',
      }),
      trackOf({ id: 'b', title: 'Odd', status: 'failed', failureReason: 'audio missing' }),
      trackOf({ id: 'c', title: 'Fine', status: 'ready', failureReason: 'old reason' }),
    ]);

    expect(await screen.findByText('No matching audio was found.')).toBeVisible();
    expect(screen.getByText('audio missing')).toBeVisible();
    expect(screen.queryByText('old reason')).not.toBeInTheDocument();
  });
});
