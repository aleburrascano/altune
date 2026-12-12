import { portsWith, renderSearch } from '@features/search/__tests__/searchHarness';
import type { Telemetry } from '@shared/telemetry';
import { hitOf, pageOf } from '@testing/searchFakes';
import { recordingTelemetry, typesOf } from '@testing/telemetryFakes';
import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const PATH = '/search?q=first+light';
const START_MS = 5_000;
const TAP_TO_RENDER_MS = 40;
const SERVER_WAIT_MS = 500;

describe('the events a save sends', () => {
  it('[discover.result.add] sends add_tapped and track_save_requested for a save the server accepted', async () => {
    const { telemetry, events } = recordingTelemetry();
    const user = renderSearch(
      portsWith(
        { search: () => Promise.resolve(pageOf({ results: [hitOf()] })) },
        {
          library: {
            addTrack: () => Promise.resolve({ id: 'track-1', status: 'pending' }),
            retryDownload: () => Promise.resolve(),
          },
        },
      ),
      PATH,
      telemetry,
    );

    await user.click(
      await screen.findByRole('button', { name: 'Save First Light to your library' }),
    );

    await waitFor(() => {
      expect(typesOf(events)).toEqual(
        expect.arrayContaining([
          'add_tapped',
          'track_save_requested',
          'library_add',
          'track_created_response',
          'row_shows_added',
          'track_row_shown',
        ]),
      );
    });
    expect(events.find((event) => event.type === 'track_created_response')).toMatchObject({
      payload: { confirmed: true, rollback_reason: 'none' },
    });
  });

  it('[discover.result.add] sends the interval from the tap to the render of the added state as tap_to_state_ms', async () => {
    let now = START_MS;
    const { telemetry, events } = recordingTelemetry(() => now);
    const clocked: Telemetry = {
      ...telemetry,
      record: (event) => {
        telemetry.record(event);
        if (event.type === 'add_tapped') now += TAP_TO_RENDER_MS;
        if (event.type === 'track_save_requested') now += SERVER_WAIT_MS;
      },
    };
    const user = renderSearch(
      portsWith(
        { search: () => Promise.resolve(pageOf({ results: [hitOf()] })) },
        {
          library: {
            addTrack: () => Promise.resolve({ id: 'track-1', status: 'pending' }),
            retryDownload: () => Promise.resolve(),
          },
        },
      ),
      PATH,
      clocked,
    );

    await user.click(
      await screen.findByRole('button', { name: 'Save First Light to your library' }),
    );

    await waitFor(() => {
      expect(events.find((event) => event.type === 'row_shows_added')).toMatchObject({
        payload: { tap_to_state_ms: TAP_TO_RENDER_MS },
      });
    });
  });
});
