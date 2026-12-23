import { portsWith, renderSearch } from '@features/search/__tests__/searchHarness';
import type { Telemetry } from '@shared/telemetry';
import { deferred } from '@testing/fakeAuthSource';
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

describe('two saves in flight', () => {
  it('shows the error of the first save when it fails after the second one saved', async () => {
    const first = hitOf();
    const second = hitOf({ title: 'Dawn', identityKey: 'track-key-2', favoriteKey: 'fav-2' });
    const firstAnswer = deferred<undefined>();
    const saved: string[] = [];
    const user = renderSearch(
      portsWith(
        { search: () => Promise.resolve(pageOf({ results: [first, second] })) },
        {
          library: {
            addTrack: (track) =>
              track.title === first.title
                ? firstAnswer.promise.then(() => Promise.reject(new Error('down')))
                : Promise.resolve({ id: 'track-2', status: 'pending' as const }).then((reply) => {
                    saved.push(track.title);
                    return reply;
                  }),
          },
        },
      ),
      PATH,
    );

    await user.click(
      await screen.findByRole('button', { name: 'Save First Light to your library' }),
    );
    await user.click(screen.getByRole('button', { name: 'Save Dawn to your library' }));
    await waitFor(() => {
      expect(saved).toEqual(['Dawn']);
    });
    firstAnswer.resolve(undefined);

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't save First Light.");
    expect(screen.getAllByRole('alert')).toHaveLength(1);
  });
});

describe('a retry of a song whose download failed', () => {
  it('[acquisition.track.retry] is one retry_tapped, says which song was refused and why, and can be tapped again', async () => {
    const { telemetry, events } = recordingTelemetry();
    const failed = hitOf({ ownedTrackId: 'track-9', ownedStatus: 'failed' });
    const user = renderSearch(
      portsWith(
        { search: () => Promise.resolve(pageOf({ results: [failed] })) },
        {
          downloads: {
            retry: () =>
              Promise.resolve({ kind: 'refused', why: 'Downloads are paused right now.' }),
          },
        },
      ),
      PATH,
      telemetry,
    );
    const retry = { name: 'Retry saving First Light' };

    await user.click(await screen.findByRole('button', retry));

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'First Light: Downloads are paused right now.',
    );
    expect(await screen.findByRole('button', retry)).toBeEnabled();
    expect(typesOf(events).filter((type) => type === 'retry_tapped')).toHaveLength(1);
  });
});
