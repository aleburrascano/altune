import type { FeaturedArtist } from '@features/library';
import { portsWith, renderLibrary } from '@features/library/__tests__/libraryHarness';
import { ApiError } from '@shared/failure';
import { expectAccessible } from '@testing/axe';
import { trackOf } from '@testing/libraryFakes';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { screen, within } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const BAD_REQUEST = 400;
const SERVER_ERROR = 500;
const SERVER_TOTAL = 7;
const NOTHING_FEATURING = /Nothing in your library featuring Guest Star/;
const INCOMPLETE_LINK = /This link is incomplete/;
const PATH = '/library/featuring?name=Guest+Star&mbid=m-1&deezer_id=42';

describe('the featuring page', () => {
  it('a11y: the featuring page has no axe violations', async () => {
    renderLibrary(
      portsWith({
        library: {
          featuring: () => Promise.resolve({ items: [trackOf({ title: 'Duet' })], total: 1 }),
        },
      }),
      PATH,
    );
    await screen.findByText('Duet');

    await expectAccessible();
  });

  it('asks the server for the artist the link names and lists its tracks in the order sent', async () => {
    const asked: FeaturedArtist[] = [];
    renderLibrary(
      portsWith({
        library: {
          featuring: (artist) => {
            asked.push(artist);
            return Promise.resolve({
              items: [trackOf({ id: 'a', title: 'Duet' }), trackOf({ id: 'b', title: 'Remix' })],
              total: SERVER_TOTAL,
            });
          },
        },
      }),
      PATH,
    );

    expect(await screen.findByRole('heading', { name: 'Guest Star' })).toBeInTheDocument();
    await screen.findByText('Duet');
    expect(asked).toEqual([{ name: 'Guest Star', mbid: 'm-1', deezerId: 42 }]);
    expect(
      screen
        .getAllByRole('row')
        .slice(1)
        .map((row) => row.querySelector('.name')?.textContent),
    ).toEqual(['Duet', 'Remix']);
    expect(screen.getByText('7 songs')).toBeInTheDocument();
  });

  it('[featuring.explore] says nothing is featuring them and hands the name to the top-match opener', async () => {
    renderLibrary(portsWith({}), '/library/featuring?name=Guest+Star');

    expect(await screen.findByText(NOTHING_FEATURING)).toBeVisible();
    expect(screen.getByRole('button', { name: 'Open the top match for Guest Star' })).toBeVisible();
  });

  it('[featuring.back] goes back to the page it was opened from', async () => {
    const recorded = recordingTelemetry();
    const user = renderLibrary(portsWith({}), PATH, '/track/deezer/1?q=duet', recorded.telemetry);

    await user.click(screen.getByRole('button', { name: 'Back' }));

    expect(performedActions(recorded)).toEqual([{ action: 'featuring.back' }]);
    expect(await screen.findByTestId('location')).toHaveTextContent('/track/deezer/1?q=duet');
  });

  it('goes back to the library when it was opened directly', () => {
    renderLibrary(portsWith({}), PATH);

    expect(screen.getByRole('link', { name: 'Back to library' })).toHaveAttribute(
      'href',
      '/library',
    );
  });

  it('says an incomplete link has no artist, and does not call the server', () => {
    const asked: FeaturedArtist[] = [];
    renderLibrary(
      portsWith({
        library: {
          featuring: (artist) => {
            asked.push(artist);
            return Promise.resolve({ items: [], total: 0 });
          },
        },
      }),
      '/library/featuring',
    );

    expect(screen.getByText(INCOMPLETE_LINK)).toBeVisible();
    expect(asked).toEqual([]);
  });

  it('[featuring.load.retry] says it could not load, and retries', async () => {
    let attempts = 0;
    const recorded = recordingTelemetry();
    const user = renderLibrary(
      portsWith({
        library: {
          featuring: () => {
            attempts += 1;
            return attempts === 1
              ? Promise.reject(new ApiError(SERVER_ERROR, 'boom', undefined))
              : Promise.resolve({ items: [trackOf({ title: 'Duet' })], total: 1 });
          },
        },
      }),
      PATH,
      null,
      recorded.telemetry,
    );

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent("Couldn't load songs. The server had a problem. Try again.");
    await user.click(within(alert).getByRole('button', { name: 'Try again' }));

    expect(await screen.findByText('Duet')).toBeInTheDocument();
    expect(performedActions(recorded)).toEqual([{ action: 'featuring.load.retry' }]);
  });

  it('heads the failure with the title of the problem when the server gave no specific message', async () => {
    renderLibrary(
      portsWith({
        library: {
          featuring: () =>
            Promise.reject(
              new ApiError(BAD_REQUEST, 'bad', undefined, undefined, {
                title: 'Featuring is not ready',
              }),
            ),
        },
      }),
      PATH,
    );

    const alert = await screen.findByRole('alert');
    expect(within(alert).getByText('Featuring is not ready')).toBeVisible();
    expect(alert).toHaveTextContent("Couldn't load songs. Something went wrong. Try again.");
  });

  it('adds no heading when the failure has its own message', async () => {
    renderLibrary(
      portsWith({
        library: {
          featuring: () =>
            Promise.reject(
              new ApiError(SERVER_ERROR, 'boom', undefined, undefined, {
                title: 'Internal Server Error',
              }),
            ),
        },
      }),
      PATH,
    );

    const alert = await screen.findByRole('alert');
    expect(alert).toHaveTextContent("Couldn't load songs. The server had a problem.");
    expect(within(alert).queryByText('Internal Server Error')).not.toBeInTheDocument();
  });
});
