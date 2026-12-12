import { portsWith, renderLibrary } from '@features/library/__tests__/libraryHarness';
import { trackOf, trackPageOf } from '@testing/libraryFakes';
import { recordingTelemetry, typesOf } from '@testing/telemetryFakes';
import { screen, waitFor } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const TRACKS = '/library?view=tracks';
const TOTAL_TRACKS = 60;
const PAGE_SIZE = 50;

describe('the paging events', () => {
  it('sends library_opened, then library_first_page_shown when the first page is shown', async () => {
    const recorded = recordingTelemetry();
    renderLibrary(
      portsWith({
        library: {
          tracks: () => Promise.resolve(trackPageOf([trackOf({ title: 'First Light' })])),
        },
      }),
      TRACKS,
      null,
      recorded.telemetry,
    );

    await screen.findByText('First Light');

    await waitFor(() => {
      expect(typesOf(recorded.events)).toEqual(['library_opened', 'library_first_page_shown']);
    });
  });

  it('sends list_end_near when more is asked for, and next_page_shown when it arrives', async () => {
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: (request) =>
            Promise.resolve(
              request.offset === 0
                ? trackPageOf([trackOf({ id: 'a', title: 'First Light' })], {
                    total: TOTAL_TRACKS,
                    hasMore: true,
                  })
                : trackPageOf([trackOf({ id: 'b', title: 'Late Page' })], {
                    total: TOTAL_TRACKS,
                    offset: PAGE_SIZE,
                  }),
            ),
        },
      }),
      TRACKS,
      null,
      recorded.telemetry,
    );

    await user.click(await screen.findByRole('button', { name: 'Load more' }));
    await screen.findByText('Late Page');

    await waitFor(() => {
      expect(typesOf(recorded.events)).toEqual(
        expect.arrayContaining(['list_end_near', 'next_page_shown']),
      );
    });
  });
});
