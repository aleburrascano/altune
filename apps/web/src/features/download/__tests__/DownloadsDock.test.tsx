import type { AcquisitionPort } from '@features/download';
import {
  createDownloadsService,
  DownloadsCard,
  DownloadsDock,
  DownloadsProvider,
  DownloadsStrip,
} from '@features/download';
import type { RetryOutcome } from '@features/download/core/retry';
import { TelemetryProvider } from '@shared/telemetry';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { expectAccessible } from '@testing/axe';
import type { WireFrame } from '@testing/downloadFakes';
import { fakeOpener, fakeScheduler, sseText, unknownStatus } from '@testing/downloadFakes';
import {
  acquisitionCompletedFrameFactory,
  acquisitionFailedFrameFactory,
  acquisitionProgressFrameFactory,
  acquisitionStartedFrameFactory,
  replaceFailedFrameFactory,
} from '@testing/factories';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

const SUMMARY_THEN_INSTRUCTION = /Finding source…\s*\. Open the downloads list\./;
const STRIP_NAME = /First Light/;
const RETRY_NAME = /^Retry/;
const ONE_FAILED = /1 failed/;
const FIRST_LIGHT_HEADING = 'Downloading "First Light"';
const MAX_ROWS = 3;
const FOUR_SONGS = 4;

interface RetryPort {
  readonly port: AcquisitionPort;
  readonly asked: string[];
}

function retryPort(...outcomes: readonly (RetryOutcome | Promise<RetryOutcome>)[]): RetryPort {
  const queue = [...outcomes];
  const asked: string[] = [];
  return {
    asked,
    port: {
      retry: (trackId) => {
        asked.push(trackId);
        return Promise.resolve(queue.shift() ?? { kind: 'refused', refusal: 'unknown' });
      },
      status: unknownStatus,
    },
  };
}

type Part = 'card' | 'strip';

function setup(retry: RetryPort = retryPort(), part: Part = 'card') {
  const clock = fakeScheduler();
  const recorded = recordingTelemetry();
  const wire = fakeOpener({ kind: 'live' });
  const service = createDownloadsService({
    opener: wire.opener,
    scheduler: clock.scheduler,
    acquisition: retry.port,
    telemetry: recorded.telemetry,
    random: () => 0,
    now: () => 0,
    onLibraryChanged: () => undefined,
    onLibraryFrame: () => false,
  });
  const queries = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  const view = render(
    <TelemetryProvider telemetry={recorded.telemetry}>
      <QueryClientProvider client={queries}>
        <DownloadsProvider service={service}>
          <DownloadsDock>{part === 'card' ? <DownloadsCard /> : <DownloadsStrip />}</DownloadsDock>
        </DownloadsProvider>
      </QueryClientProvider>
    </TelemetryProvider>,
  );
  async function receive(...frames: readonly WireFrame[]): Promise<void> {
    await act(async () => {
      await flushPromises();
      wire.streams[0]?.push(frames.map(sseText).join(''));
      await flushPromises();
    });
  }
  return { clock, wire, view, receive, user: userEvent.setup(), retry, recorded };
}

function startedTrack(n: number): WireFrame {
  return acquisitionStartedFrameFactory.build({
    id: `evt-s${String(n)}`,
    data: { track_id: `track-${String(n)}`, title: `Song ${String(n)}`, artist: 'Ada Artist' },
  });
}

describe('DownloadsCard', () => {
  it('a11y: the card with an in-flight and a failed download and its list have no axe violations', async () => {
    const { receive, user } = setup();
    await receive(
      acquisitionStartedFrameFactory.build(),
      acquisitionStartedFrameFactory.build({
        id: 'evt-6',
        data: { track_id: 'track-2', title: 'Second Wind', artist: 'Ada Artist' },
      }),
      acquisitionFailedFrameFactory.build(),
    );
    await user.click(await screen.findByRole('button', { name: 'See all' }));
    await screen.findByRole('dialog', { name: 'Downloads' });

    await expectAccessible();
  });

  it('shows nothing while there are no downloads, and opens the stream', async () => {
    const { wire } = setup();
    await act(flushPromises);

    expect(screen.queryByRole('region')).not.toBeInTheDocument();
    expect(screen.queryByRole('button')).not.toBeInTheDocument();
    expect(wire.requests).toHaveLength(1);
  });

  it('shows the summary heading and a row with the phase, and announces progress politely', async () => {
    const { receive } = setup();

    await receive(acquisitionStartedFrameFactory.build());

    const card = screen.getByRole('region', { name: FIRST_LIGHT_HEADING });
    expect(within(card).getByText('First Light · Ada Artist')).toBeInTheDocument();
    expect(within(card).getByText('Finding source…')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(
      'Downloading "First Light". Finding source…',
    );
    await receive(acquisitionProgressFrameFactory.build());
    expect(within(card).getByText('Downloading…')).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent('Downloading…');
  });

  it('shows at most three rows', async () => {
    const { receive } = setup();

    await receive(...Array.from({ length: FOUR_SONGS }, (_, index) => startedTrack(index + 1)));

    const card = screen.getByRole('region', { name: 'Downloading 4 songs' });
    expect(within(card).getAllByRole('listitem')).toHaveLength(MAX_ROWS);
  });

  it('[acquisition.list.open] opens the list with See all, closes it with Escape and gives focus back', async () => {
    const { receive, user } = setup();
    await receive(acquisitionStartedFrameFactory.build());
    const seeAll = screen.getByRole('button', { name: 'See all' });

    await user.click(seeAll);
    const dialog = screen.getByRole('dialog', { name: 'Downloads' });
    expect(within(dialog).getByText('First Light')).toBeInTheDocument();
    expect(within(dialog).getByText('Ada Artist')).toBeInTheDocument();
    await user.keyboard('{Escape}');

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(seeAll).toHaveFocus();
  });

  it('[acquisition.list.close] closes the list with its Close button and records it', async () => {
    const { receive, user, recorded } = setup();
    await receive(acquisitionStartedFrameFactory.build());
    await user.click(screen.getByRole('button', { name: 'See all' }));

    await user.click(
      within(screen.getByRole('dialog', { name: 'Downloads' })).getByRole('button', {
        name: 'Close',
      }),
    );

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(performedActions(recorded)).toEqual([
      { action: 'acquisition.list.open' },
      { action: 'acquisition.list.close' },
    ]);
  });

  it('opens the list from the keyboard', async () => {
    const { receive, user } = setup();
    await receive(acquisitionStartedFrameFactory.build());

    await user.tab();
    await user.keyboard('{Enter}');

    expect(screen.getByRole('dialog', { name: 'Downloads' })).toBeInTheDocument();
  });

  it('shows the finished heading and then lets the card go', async () => {
    const { receive, clock } = setup();
    await receive(acquisitionStartedFrameFactory.build(), acquisitionCompletedFrameFactory.build());
    const dwellAndHold = 1_700;

    act(() => {
      clock.advance(dwellAndHold);
    });

    expect(screen.queryByRole('region')).not.toBeInTheDocument();
  });

  it('says that live updates are interrupted while the stream is down', async () => {
    const { wire, receive } = setup();
    await receive(acquisitionStartedFrameFactory.build());

    await act(async () => {
      wire.streams[0]?.end();
      await flushPromises();
    });

    expect(
      screen.getByText('Live download updates are interrupted. Reconnecting…'),
    ).toBeInTheDocument();
  });

  it('repeats the interrupted notice inside the open list', async () => {
    const { wire, receive, user } = setup();
    await receive(acquisitionStartedFrameFactory.build());
    await user.click(screen.getByRole('button', { name: 'See all' }));

    await act(async () => {
      wire.streams[0]?.end();
      await flushPromises();
    });

    expect(
      within(screen.getByRole('dialog', { name: 'Downloads' })).getByText(
        'Live download updates are interrupted. Reconnecting…',
      ),
    ).toBeInTheDocument();
  });

  it('aborts the stream when the frame goes away', async () => {
    const { wire, receive, view } = setup();
    await receive(acquisitionStartedFrameFactory.build());

    view.unmount();

    expect(wire.requests[0]?.signal.aborted).toBe(true);
  });
});

describe('DownloadsStrip', () => {
  it('a11y: the phone strip has no axe violations', async () => {
    const { receive } = setup(retryPort(), 'strip');
    await receive(acquisitionStartedFrameFactory.build());

    await expectAccessible();
  });

  it('ends the summary before the instruction to open the list', async () => {
    const { receive } = setup(retryPort(), 'strip');

    await receive(acquisitionStartedFrameFactory.build());

    expect(screen.getByRole('button', { name: STRIP_NAME })).toHaveAccessibleName(
      SUMMARY_THEN_INSTRUCTION,
    );
  });

  it('[acquisition.list.open] opens the list, and shows nothing without downloads', async () => {
    const { receive, user } = setup(retryPort(), 'strip');
    await act(flushPromises);
    expect(screen.queryByRole('button')).not.toBeInTheDocument();

    await receive(acquisitionStartedFrameFactory.build());
    await user.click(screen.getByRole('button', { name: STRIP_NAME }));

    expect(screen.getByRole('dialog', { name: 'Downloads' })).toBeInTheDocument();
  });
});

describe('DownloadsCard retry', () => {
  const FAILED = acquisitionFailedFrameFactory.build();

  async function failedCard(retry: RetryPort) {
    const harness = setup(retry);
    await harness.receive(acquisitionStartedFrameFactory.build(), FAILED);
    return harness;
  }

  it('offers Retry on a failed download only, with a Failed mark', async () => {
    const { receive } = setup();
    await receive(acquisitionStartedFrameFactory.build());
    expect(screen.queryByRole('button', { name: RETRY_NAME })).not.toBeInTheDocument();

    await receive(FAILED);

    expect(screen.getByRole('button', { name: 'Retry downloading First Light' })).toBeVisible();
    expect(screen.getByText('Failed')).toBeInTheDocument();
    expect(screen.getByRole('region', { name: ONE_FAILED })).toBeInTheDocument();
  });

  it('retries a failed track and shows it finding a source again', async () => {
    const retry = retryPort({ kind: 'started' });
    const { user } = await failedCard(retry);

    await user.click(screen.getByRole('button', { name: 'Retry downloading First Light' }));

    expect(retry.asked).toEqual(['track-1']);
    expect(await screen.findByText('Finding source…')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: RETRY_NAME })).not.toBeInTheDocument();
  });

  it.each<[RetryOutcome, string]>([
    [{ kind: 'refused', refusal: 'already-running' }, 'already being downloaded'],
    [{ kind: 'refused', refusal: 'cooling-down' }, 'cooling down'],
    [{ kind: 'refused', refusal: 'rate-limited' }, 'Too many retries'],
    [{ kind: 'refused', refusal: 'paused' }, 'paused or restarting'],
    [{ kind: 'refused', refusal: 'timeout' }, 'may or may not have started'],
    [{ kind: 'refused', refusal: 'offline' }, 'may not have been sent'],
  ])(
    'says honestly why a retry was refused (%o) and lets the person try again',
    async (outcome, words) => {
      const retry = retryPort(outcome, { kind: 'started' });
      const { user } = await failedCard(retry);
      const button = screen.getByRole('button', { name: 'Retry downloading First Light' });

      await user.click(button);

      expect(await screen.findByRole('alert')).toHaveTextContent(words);
      expect(button).toBeEnabled();
      await user.click(button);
      expect(retry.asked).toEqual(['track-1', 'track-1']);
    },
  );

  it('disables the button while the retry runs, so it cannot be sent twice', async () => {
    const answer = deferred<RetryOutcome>();
    const asked: string[] = [];
    const port: AcquisitionPort = {
      retry: (trackId) => {
        asked.push(trackId);
        return answer.promise;
      },
      status: unknownStatus,
    };
    const { user } = await failedCard({ port, asked });
    const button = screen.getByRole('button', { name: 'Retry downloading First Light' });

    await user.click(button);
    await user.click(button);

    expect(button).toBeDisabled();
    expect(button).toHaveTextContent('Retrying…');
    expect(asked).toEqual(['track-1']);
    await act(async () => {
      answer.resolve({ kind: 'started' });
      await flushPromises();
    });
  });
});

describe('DownloadsDock failure reasons', () => {
  async function failedList(frame: WireFrame): Promise<HTMLElement> {
    const { receive, user } = setup();
    await receive(acquisitionStartedFrameFactory.build(), frame);
    await user.click(await screen.findByRole('button', { name: 'See all' }));
    return screen.getByRole('dialog', { name: 'Downloads' });
  }

  it.each([
    ['no_match_found', "Couldn't find this song"],
    ['no_confident_match: all 3 candidates rejected', "Couldn't find this song"],
    ['source_unavailable', "Couldn't reach the music source. Try again."],
    ['download_failed', 'The download failed'],
    ['storage_failed', "Couldn't save this song"],
    ['acquisition_cancelled', 'The download was cancelled'],
    ['ytdlp_error', 'The download hit an error'],
    ['acquisition_interrupted', 'The download was interrupted'],
    ['acquisition_refused', 'Too busy to get this song. Try again.'],
    ['a_code_that_is_new', "Couldn't get this song"],
  ])('shows why a download failed live: %s', async (reason, text) => {
    const dialog = await failedList(
      acquisitionFailedFrameFactory.build({ data: { track_id: 'track-1', reason } }),
    );

    expect(within(dialog).getByText(text)).toBeInTheDocument();
  });

  it('shows why a replace failed live', async () => {
    const dialog = await failedList(
      replaceFailedFrameFactory.build({ data: { track_id: 'track-1', reason: 'storage_failed' } }),
    );

    expect(within(dialog).getByText("Couldn't save this song")).toBeInTheDocument();
  });

  it('drops the reason when the retry starts the track again', async () => {
    const { receive, user } = setup(retryPort({ kind: 'started' }));
    await receive(acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build());
    await user.click(await screen.findByRole('button', { name: 'See all' }));
    expect(screen.getByText("Couldn't get this song")).toBeInTheDocument();

    await user.click(
      within(screen.getByRole('dialog', { name: 'Downloads' })).getByRole('button', {
        name: RETRY_NAME,
      }),
    );

    expect(screen.queryByText("Couldn't get this song")).not.toBeInTheDocument();
  });
});
