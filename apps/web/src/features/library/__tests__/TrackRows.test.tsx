import {
  chooseRowAction,
  openRowMenu,
  portsWith,
  renderLibrary,
} from '@features/library/__tests__/libraryHarness';
import { expectAccessible } from '@testing/axe';
import { playlistOf, recordingLibraryPlayback, trackOf, trackPageOf } from '@testing/libraryFakes';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const TRACKS = '/library?view=tracks';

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
