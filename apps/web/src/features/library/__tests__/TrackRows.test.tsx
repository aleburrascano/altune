import { portsWith, renderLibrary } from '@features/library/__tests__/libraryHarness';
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

  it('[library-browse.track.queue] queue next and queue last each record it', async () => {
    const { user, recorded } = await onTracks();

    await user.click(screen.getByRole('button', { name: 'Play First Light next' }));
    await user.click(screen.getByRole('button', { name: 'Add First Light to the queue' }));

    expect(performedActions(recorded)).toEqual([
      { action: 'library-browse.track.queue' },
      { action: 'library-browse.track.queue' },
    ]);
  });

  it('[library-browse.track-number.open] [library-browse.track-number.cancel] opening and cancelling the number dialog are recorded', async () => {
    const { user, recorded } = await onTracks();

    await user.click(screen.getByRole('button', { name: 'Set track number' }));
    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Cancel' }));

    expect(performedActions(recorded)).toEqual([
      { action: 'library-browse.track-number.open' },
      { action: 'library-browse.track-number.cancel' },
    ]);
  });

  it('[library-browse.track-delete.open] asking to delete a track is recorded', async () => {
    const { user, recorded } = await onTracks();

    await user.click(screen.getByRole('button', { name: 'Delete First Light' }));

    expect(screen.getByRole('dialog')).toBeVisible();
    expect(performedActions(recorded)).toEqual([{ action: 'library-browse.track-delete.open' }]);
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
});
