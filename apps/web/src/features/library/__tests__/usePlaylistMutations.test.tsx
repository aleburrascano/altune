import { portsWith, renderLibrary } from '@features/library/__tests__/libraryHarness';
import { ApiError } from '@shared/failure';
import { playlistOf } from '@testing/libraryFakes';
import { recordingTelemetry, typesOf } from '@testing/telemetryFakes';
import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const NOT_FOUND = 404;
const SERVER_ERROR = 500;

describe('the playlist change events', () => {
  it('sends playlist_change_requested and playlist_change_finished for a created playlist', async () => {
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        playlists: {
          create: (name) => Promise.resolve(playlistOf({ id: 'new-1', name })),
          detail: () => Promise.reject(new ApiError(NOT_FOUND, 'later', undefined)),
        },
      }),
      '/library',
      null,
      recorded.telemetry,
    );

    await user.click(await screen.findByRole('button', { name: 'New playlist' }));
    await user.type(screen.getByLabelText('Playlist name'), 'Road trip{Enter}');

    await waitFor(() => {
      expect(typesOf(recorded.events)).toEqual(
        expect.arrayContaining(['playlist_change_requested', 'playlist_change_finished']),
      );
    });
    expect(
      recorded.events.find((event) => event.type === 'playlist_change_requested'),
    ).toMatchObject({ payload: { kind: 'create' } });
    expect(
      recorded.events.find((event) => event.type === 'playlist_change_finished'),
    ).toMatchObject({ payload: { succeeded: true } });
  });

  it('sends playlist_change_finished as failed with a code when the server refuses', async () => {
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        playlists: {
          create: () => Promise.reject(new ApiError(SERVER_ERROR, 'broke', undefined)),
        },
      }),
      '/library',
      null,
      recorded.telemetry,
    );

    await user.click(await screen.findByRole('button', { name: 'New playlist' }));
    await user.type(screen.getByLabelText('Playlist name'), 'Road trip{Enter}');

    await waitFor(() => {
      expect(
        recorded.events.find((event) => event.type === 'playlist_change_finished'),
      ).toMatchObject({ payload: { succeeded: false, failure_code: 'server' } });
    });
  });
});
