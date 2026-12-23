import {
  chooseRowAction,
  openRowMenu,
  portsWith,
  renderLibrary,
} from '@features/library/__tests__/libraryHarness';
import type { RetryAnswer } from '@features/library/ports/libraryPorts';
import { NetworkFailure } from '@shared/failure';
import { deferred } from '@testing/fakeAuthSource';
import { trackOf, trackPageOf } from '@testing/libraryFakes';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { screen, waitFor, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const TRACKS = '/library?view=tracks';
const TRACK_NUMBER = 4;
const ATTEMPTS = 2;
const REACQUIRE = 'Re-acquire audio';
const SET_NUMBER = 'Set track number';

function rowOf(title: string): HTMLElement {
  const row = screen.getByText(title).closest('tr');
  if (row === null) throw new Error(`no row for ${title}`);
  return row;
}

describe('re-acquiring a track', () => {
  it('[library-browse.track.reacquire] sends one request while it runs, shows it is working, and refreshes the row', async () => {
    const running = deferred<undefined>();
    const asked: string[] = [];
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () => Promise.resolve(trackPageOf([trackOf({ id: 'r', title: 'Worn' })])),
          reacquire: async (trackId) => {
            asked.push(trackId);
            await running.promise;
          },
        },
      }),
      TRACKS,
      null,
      recorded.telemetry,
    );
    await screen.findByText('Worn');

    await chooseRowAction(user, 'Worn', REACQUIRE);
    expect(recorded.events).toContainEqual(
      expect.objectContaining({ payload: { action: 'library-browse.track.reacquire' } }),
    );

    expect(await within(rowOf('Worn')).findByText('Re-acquiring…')).toBeInTheDocument();
    await openRowMenu(user, 'Worn');
    expect(screen.getByRole('button', { name: 'Re-acquiring…' })).toBeDisabled();
    await user.keyboard('{Escape}');
    running.resolve(undefined);

    await waitFor(async () => {
      await openRowMenu(user, 'Worn');
      expect(screen.getByRole('button', { name: REACQUIRE })).toBeEnabled();
    });
    expect(asked).toEqual(['r']);
  });

  it('says it failed and lets the person try again', async () => {
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () => Promise.resolve(trackPageOf([trackOf({ title: 'Worn' })])),
          reacquire: () => Promise.reject(new NetworkFailure('timeout', 'slow')),
        },
      }),
      TRACKS,
    );
    await screen.findByText('Worn');

    await chooseRowAction(user, 'Worn', REACQUIRE);

    expect(await screen.findByRole('alert')).toHaveTextContent(
      "Couldn't re-acquire Worn. The server took too long to answer. Try again.",
    );
    await openRowMenu(user, 'Worn');
    expect(screen.getByRole('button', { name: REACQUIRE })).toBeEnabled();
  });

  it('offers no re-acquire for a track that is not ready', async () => {
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () =>
            Promise.resolve(trackPageOf([trackOf({ title: 'Broken', status: 'failed' })])),
        },
      }),
      TRACKS,
    );
    await openRowMenu(user, 'Broken');

    expect(screen.queryByRole('button', { name: REACQUIRE })).not.toBeInTheDocument();
  });
});

describe('setting a track number', () => {
  it('[library-browse.track-number.save] sends the typed number once and closes the dialog', async () => {
    const sent: [string, number][] = [];
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () => Promise.resolve(trackPageOf([trackOf({ id: 'n', title: 'Unnumbered' })])),
          setTrackNumber: (trackId, trackNumber) => {
            sent.push([trackId, trackNumber]);
            return Promise.resolve();
          },
        },
      }),
      TRACKS,
    );
    await screen.findByText('Unnumbered');

    await chooseRowAction(user, 'Unnumbered', SET_NUMBER);
    const dialog = await screen.findByRole('dialog');
    await user.type(within(dialog).getByRole('textbox'), String(TRACK_NUMBER));
    await user.click(within(dialog).getByRole('button', { name: SET_NUMBER }));

    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    expect(sent).toEqual([['n', TRACK_NUMBER]]);
  });

  it('will not send what is not a whole number above zero', async () => {
    const sent: number[] = [];
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () => Promise.resolve(trackPageOf([trackOf({ title: 'Unnumbered' })])),
          setTrackNumber: (_trackId, trackNumber) => {
            sent.push(trackNumber);
            return Promise.resolve();
          },
        },
      }),
      TRACKS,
    );
    await screen.findByText('Unnumbered');

    await chooseRowAction(user, 'Unnumbered', SET_NUMBER);
    const dialog = await screen.findByRole('dialog');
    const field = within(dialog).getByRole('textbox');
    const submit = within(dialog).getByRole('button', { name: SET_NUMBER });
    expect(submit).toBeDisabled();
    await user.type(field, '0');
    expect(submit).toBeDisabled();
    await user.clear(field);
    await user.type(field, 'x');
    expect(submit).toBeDisabled();
    expect(sent).toEqual([]);
  });

  it('keeps the dialog and the typed number when the save fails, and sends again on retry', async () => {
    let calls = 0;
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () => Promise.resolve(trackPageOf([trackOf({ title: 'Unnumbered' })])),
          setTrackNumber: () => {
            calls += 1;
            return calls === 1
              ? Promise.reject(new NetworkFailure('timeout', 'slow'))
              : Promise.resolve();
          },
        },
      }),
      TRACKS,
    );
    await screen.findByText('Unnumbered');
    await chooseRowAction(user, 'Unnumbered', SET_NUMBER);
    const dialog = await screen.findByRole('dialog');
    await user.type(within(dialog).getByRole('textbox'), String(TRACK_NUMBER));

    await user.click(within(dialog).getByRole('button', { name: SET_NUMBER }));

    expect(await within(dialog).findByRole('alert')).toHaveTextContent(
      "Couldn't set the track number of Unnumbered. The server took too long to answer. Try again.",
    );
    expect(within(dialog).getByRole('textbox')).toHaveValue(String(TRACK_NUMBER));
    await user.click(within(dialog).getByRole('button', { name: SET_NUMBER }));
    await waitFor(() => {
      expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    });
    expect(calls).toBe(ATTEMPTS);
  });
});

describe('a retry that is refused', () => {
  it('says which song could not be retried and why, and lets the person try again', async () => {
    const user = renderLibrary(
      portsWith({
        library: {
          tracks: () =>
            Promise.resolve(trackPageOf([trackOf({ title: 'Broken', status: 'failed' })])),
        },
        downloads: {
          retry: () =>
            Promise.resolve({
              kind: 'refused',
              why: 'Downloads are paused right now.',
              isGone: false,
            }),
        },
      }),
      TRACKS,
    );

    await chooseRowAction(user, 'Broken', 'Retry download');

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Broken: Downloads are paused right now.',
    );
    await openRowMenu(user, 'Broken');
    expect(screen.getByRole('button', { name: 'Retry download' })).toBeEnabled();
  });

  it('stays on the page when another song is retried before the answer came, until its own next retry', async () => {
    const answers = {
      a: deferred<RetryAnswer>(),
      b: deferred<RetryAnswer>(),
      again: deferred<RetryAnswer>(),
    };
    const taps: string[] = [];
    const songs = [
      trackOf({ id: 'a', title: 'Alpha', status: 'failed' }),
      trackOf({ id: 'b', title: 'Beta', status: 'failed' }),
    ];
    const user = renderLibrary(
      portsWith({
        library: { tracks: () => Promise.resolve(trackPageOf(songs)) },
        downloads: {
          retry: (trackId) => {
            const isAgain = taps.includes(trackId);
            taps.push(trackId);
            if (isAgain) return answers.again.promise;
            return trackId === 'a' ? answers.a.promise : answers.b.promise;
          },
        },
      }),
      TRACKS,
    );
    await chooseRowAction(user, 'Alpha', 'Retry download');
    await chooseRowAction(user, 'Beta', 'Retry download');

    answers.a.resolve({ kind: 'refused', why: 'Paused.', isGone: false });
    expect(await screen.findByText('Alpha: Paused.')).toBeInTheDocument();
    answers.b.resolve({ kind: 'refused', why: 'Too many retries.', isGone: false });
    expect(await screen.findByText('Beta: Too many retries.')).toBeInTheDocument();
    expect(screen.getByText('Alpha: Paused.')).toBeInTheDocument();

    await chooseRowAction(user, 'Alpha', 'Retry download');

    await waitFor(() => {
      expect(screen.queryByText('Alpha: Paused.')).not.toBeInTheDocument();
    });
    expect(screen.getByText('Beta: Too many retries.')).toBeInTheDocument();
    expect(taps).toEqual(['a', 'b', 'a']);
  });

  it('takes Retry away from a song that is no longer in the library, before the list is read again too', async () => {
    const why = 'This song is no longer in your library. Save it again to get it.';
    const nextRead = deferred<ReturnType<typeof trackPageOf>>();
    const reads = [
      Promise.resolve(trackPageOf([trackOf({ title: 'Broken', status: 'failed' })])),
      nextRead.promise,
    ];
    const user = renderLibrary(
      portsWith({
        library: { tracks: () => reads.shift() ?? nextRead.promise },
        downloads: { retry: () => Promise.resolve({ kind: 'refused', why, isGone: true }) },
      }),
      TRACKS,
    );

    await chooseRowAction(user, 'Broken', 'Retry download');

    expect(await screen.findByText(`Broken: ${why}`)).toBeInTheDocument();
    await openRowMenu(user, 'Broken');
    expect(screen.queryByRole('button', { name: 'Retry download' })).not.toBeInTheDocument();
    nextRead.resolve(trackPageOf([]));

    await waitFor(() => {
      expect(screen.queryByText('Broken')).not.toBeInTheDocument();
    });
    expect(screen.getByText(`Broken: ${why}`)).toBeInTheDocument();
  });
});
