import { portsWith, renderSearch } from '@features/search/__tests__/searchHarness';
import { hitOf, pageOf } from '@testing/searchFakes';
import { recordingTelemetry, typesOf } from '@testing/telemetryFakes';
import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const PATH = '/search?q=first+light';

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
});
