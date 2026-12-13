import {
  chooseRowAction,
  portsWith,
  renderLibrary,
} from '@features/library/__tests__/libraryHarness';
import { ApiError } from '@shared/failure';
import { expectAccessible } from '@testing/axe';
import { trackOf, trackPageOf } from '@testing/libraryFakes';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const TRACKS = '/library?view=tracks';
const SERVER_ERROR = 500;
const MEASURED = 214.6;
const EXPECTED = 215;
const KBPS = 160;
const BYTES = 4_250_000;

const FACTS = {
  completedAt: '2026-03-06T12:00:00Z',
  measuredSeconds: MEASURED,
  targetSeconds: EXPECTED,
  codec: 'opus',
  kbps: KBPS,
  storedBytes: BYTES,
};

function onTracks(
  patch: Parameters<typeof portsWith>[0],
  tracks = [trackOf({ title: 'First Light' })],
) {
  const recorded = recordingTelemetry();
  const user = renderLibrary(
    portsWith({
      ...patch,
      library: { tracks: () => Promise.resolve(trackPageOf(tracks)), ...patch.library },
    }),
    TRACKS,
    null,
    recorded.telemetry,
  );
  return { user, recorded };
}

describe('the song details sheet', () => {
  it('[library-browse.track-details.open] shows what the server sent: genre, date added, download date, length against the expected length, codec, bitrate and size', async () => {
    const { user, recorded } = onTracks(
      {
        library: { facts: () => Promise.resolve(FACTS) },
      },
      [trackOf({ title: 'First Light', genre: 'Dance', addedAt: '2026-03-05T12:00:00Z' })],
    );
    await screen.findByText('First Light');

    await chooseRowAction(user, 'First Light', 'Song details');

    const dialog = await screen.findByRole('dialog', { name: 'Song details' });
    expect(await within(dialog).findByText('Mar 6, 2026')).toBeVisible();
    expect(within(dialog).getByText('Dance')).toBeVisible();
    expect(within(dialog).getByText('Mar 5, 2026')).toBeVisible();
    expect(within(dialog).getByText('3:34 (expected 3:35)')).toBeVisible();
    expect(within(dialog).getByText('opus')).toBeVisible();
    expect(within(dialog).getByText('160 kbps')).toBeVisible();
    expect(within(dialog).getByText('4.3 MB')).toBeVisible();
    expect(performedActions(recorded)).toContainEqual({
      action: 'library-browse.track-details.open',
    });
  });

  it('a11y: the sheet has no axe violations', async () => {
    const { user } = onTracks({ library: { facts: () => Promise.resolve(FACTS) } });
    await screen.findByText('First Light');
    await chooseRowAction(user, 'First Light', 'Song details');
    await screen.findByText('opus');

    await expectAccessible();
  });

  it('shows only the facts the server sent', async () => {
    const { user } = onTracks({
      library: {
        facts: () =>
          Promise.resolve({
            ...FACTS,
            measuredSeconds: null,
            codec: null,
            kbps: null,
            storedBytes: null,
          }),
      },
    });
    await screen.findByText('First Light');

    await chooseRowAction(user, 'First Light', 'Song details');

    const dialog = await screen.findByRole('dialog', { name: 'Song details' });
    expect(await within(dialog).findByText('3:35')).toBeVisible();
    expect(within(dialog).queryByText('Codec')).not.toBeInTheDocument();
    expect(within(dialog).queryByText('Bitrate')).not.toBeInTheDocument();
    expect(within(dialog).queryByText('File size')).not.toBeInTheDocument();
  });

  it('says why a failed song failed', async () => {
    const { user } = onTracks({}, [
      trackOf({
        title: 'Lost',
        status: 'failed',
        failureMessage: 'No matching audio was found.',
      }),
    ]);
    await screen.findByText('Lost');

    await chooseRowAction(user, 'Lost', 'Song details');

    const dialog = await screen.findByRole('dialog', { name: 'Song details' });
    expect(within(dialog).getByText('Why the download failed')).toBeVisible();
    expect(within(dialog).getByText('No matching audio was found.')).toBeVisible();
  });

  it('says so when the server has no file details for the song', async () => {
    const { user } = onTracks({ library: { facts: () => Promise.resolve(null) } });
    await screen.findByText('First Light');

    await chooseRowAction(user, 'First Light', 'Song details');

    expect(
      await screen.findByText('No file details are recorded for this song yet.'),
    ).toBeVisible();
  });

  it('[library-browse.track-details.retry] says what failed and loads the details again on request', async () => {
    let attempts = 0;
    const { user, recorded } = onTracks({
      library: {
        facts: () => {
          attempts += 1;
          return attempts === 1
            ? Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined))
            : Promise.resolve(FACTS);
        },
      },
    });
    await screen.findByText('First Light');
    await chooseRowAction(user, 'First Light', 'Song details');

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't load the file details. The server had a problem. Try again.",
    );
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByText('opus')).toBeVisible();
    expect(performedActions(recorded)).toContainEqual({
      action: 'library-browse.track-details.retry',
    });
  });

  it('[library-browse.track-details.close] closes and goes back to the list', async () => {
    const { user, recorded } = onTracks({ library: { facts: () => Promise.resolve(FACTS) } });
    await screen.findByText('First Light');
    await chooseRowAction(user, 'First Light', 'Song details');
    const dialog = await screen.findByRole('dialog', { name: 'Song details' });

    await user.click(within(dialog).getByRole('button', { name: 'Close' }));

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(performedActions(recorded)).toContainEqual({
      action: 'library-browse.track-details.close',
    });
  });
});
