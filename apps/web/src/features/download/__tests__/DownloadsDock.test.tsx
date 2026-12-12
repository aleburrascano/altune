import type { AcquisitionPort } from '@features/download';
import { createDownloadsService, DownloadsDock, DownloadsProvider } from '@features/download';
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
} from '@testing/factories';
import { deferred } from '@testing/fakeAuthSource';
import { flushPromises } from '@testing/flushPromises';
import { performedActions, recordingTelemetry } from '@testing/telemetryFakes';
import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

const DOCK_BAR = /Downloading|failed/;
const SUMMARY_THEN_INSTRUCTION = /Finding source…\s*\. Open the downloads list\./;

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

function setup(retry: RetryPort = retryPort()) {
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
  });
  const queries = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  const view = render(
    <TelemetryProvider telemetry={recorded.telemetry}>
      <QueryClientProvider client={queries}>
        <DownloadsProvider service={service}>
          <DownloadsDock />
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

function isFirstLightBar(name: string): boolean {
  return name.includes('Downloading "First Light"');
}

function isFailedBar(name: string): boolean {
  return name.includes('1 failed');
}

function isRetryButton(name: string): boolean {
  return name.startsWith('Retry');
}

describe('DownloadsDock', () => {
  it('a11y: the dock with an in-flight and a failed download has no axe violations', async () => {
    const { receive, user } = setup();
    await receive(
      acquisitionStartedFrameFactory.build(),
      acquisitionStartedFrameFactory.build({
        id: 'evt-6',
        data: { track_id: 'track-2', title: 'Second Wind', artist: 'Ada Artist' },
      }),
      acquisitionFailedFrameFactory.build(),
    );
    await user.click(await screen.findByRole('button', { name: DOCK_BAR }));
    await screen.findByRole('dialog', { name: 'Downloads' });

    await expectAccessible();
  });

  it('shows nothing while there are no downloads, and opens the stream', async () => {
    const { wire } = setup();
    await act(flushPromises);

    expect(screen.queryByRole('button')).not.toBeInTheDocument();
    expect(wire.requests).toHaveLength(1);
  });

  it('ends the bar summary before the instruction to open the list', async () => {
    const { receive } = setup();

    await receive(acquisitionStartedFrameFactory.build());

    expect(screen.getByRole('button', { name: isFirstLightBar })).toHaveAccessibleName(
      SUMMARY_THEN_INSTRUCTION,
    );
  });

  it('shows the live bar as a button and announces progress politely', async () => {
    const { receive } = setup();

    await receive(acquisitionStartedFrameFactory.build());

    expect(screen.getByRole('button', { name: isFirstLightBar })).toBeInTheDocument();
    expect(screen.getByRole('status')).toHaveTextContent(
      'Downloading "First Light". Finding source…',
    );
    await receive(acquisitionProgressFrameFactory.build());
    expect(screen.getByRole('status')).toHaveTextContent('Downloading…');
  });

  it('[acquisition.list.open] opens the list from the bar, closes it with Escape and gives focus back', async () => {
    const { receive, user } = setup();
    await receive(acquisitionStartedFrameFactory.build());
    const bar = screen.getByRole('button', { name: isFirstLightBar });

    await user.click(bar);
    const dialog = screen.getByRole('dialog', { name: 'Downloads' });
    expect(within(dialog).getByText('First Light')).toBeInTheDocument();
    expect(within(dialog).getByText('Ada Artist')).toBeInTheDocument();
    await user.keyboard('{Escape}');

    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
    expect(bar).toHaveFocus();
  });

  it('[acquisition.list.close] closes the list with its Close button and records it', async () => {
    const { receive, user, recorded } = setup();
    await receive(acquisitionStartedFrameFactory.build());
    await user.click(screen.getByRole('button', { name: isFirstLightBar }));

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

  it('shows the heading for a finished batch and then lets the bar go', async () => {
    const { receive, clock } = setup();
    await receive(acquisitionStartedFrameFactory.build(), acquisitionCompletedFrameFactory.build());
    const dwellAndHold = 1_700;

    act(() => {
      clock.advance(dwellAndHold);
    });

    expect(screen.queryByRole('button')).not.toBeInTheDocument();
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

  it('shows no download after sign-out and aborts the stream', async () => {
    const { wire, receive, view } = setup();
    await receive(acquisitionStartedFrameFactory.build());

    view.unmount();

    expect(wire.requests[0]?.signal.aborted).toBe(true);
  });
});

describe('DownloadsDock retry', () => {
  const FAILED = acquisitionFailedFrameFactory.build();

  async function failedList(retry: RetryPort) {
    const harness = setup(retry);
    await harness.receive(acquisitionStartedFrameFactory.build(), FAILED);
    await harness.user.click(screen.getByRole('button', { name: isFailedBar }));
    return harness;
  }

  it('offers Retry on a failed download only', async () => {
    const { receive } = setup();
    await receive(acquisitionStartedFrameFactory.build());
    expect(screen.queryByRole('button', { name: isRetryButton })).not.toBeInTheDocument();
  });

  it('retries a failed track and shows it finding a source again', async () => {
    const retry = retryPort({ kind: 'started' });
    const { user } = await failedList(retry);

    await user.click(screen.getByRole('button', { name: 'Retry downloading First Light' }));

    expect(retry.asked).toEqual(['track-1']);
    const dialog = screen.getByRole('dialog', { name: 'Downloads' });
    expect(await within(dialog).findByText('Finding source…')).toBeInTheDocument();
    expect(screen.queryByRole('button', { name: isRetryButton })).not.toBeInTheDocument();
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
      const { user } = await failedList(retry);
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
    const { user } = await failedList({ port, asked });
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
