import { portsWith, renderLibrary } from '@features/library/__tests__/libraryHarness';
import { trackOf, trackPageOf } from '@testing/libraryFakes';
import { recordingTelemetry, typesOf } from '@testing/telemetryFakes';
import { screen, waitFor, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const TRACKS = '/library?view=tracks';

describe('the bulk delete events', () => {
  it('sends selection_action_confirmed and selection_action_finished for a bulk delete', async () => {
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () =>
            Promise.resolve(
              trackPageOf([
                trackOf({ id: 'a', title: 'One' }),
                trackOf({ id: 'c', title: 'Three' }),
              ]),
            ),
          deleteTrack: () => Promise.resolve(),
        },
      }),
      TRACKS,
      null,
      recorded.telemetry,
    );
    await user.click(await screen.findByRole('button', { name: 'Select' }));
    await user.click(screen.getByRole('checkbox', { name: 'Select One' }));
    await user.click(screen.getByRole('checkbox', { name: 'Select Three' }));
    await user.click(screen.getByRole('button', { name: 'Delete' }));

    await user.click(within(screen.getByRole('dialog')).getByRole('button', { name: 'Delete' }));

    await waitFor(() => {
      expect(typesOf(recorded.events)).toEqual(
        expect.arrayContaining(['selection_action_confirmed', 'selection_action_finished']),
      );
    });
    expect(
      recorded.events.find((event) => event.type === 'selection_action_confirmed'),
    ).toMatchObject({ payload: { kind: 'delete', items: 2 } });
    expect(
      recorded.events.find((event) => event.type === 'selection_action_finished'),
    ).toMatchObject({
      payload: { all_items_done: true, items_requested: 2, items_done: 2, items_failed: 0 },
    });
  });
});
