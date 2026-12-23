import {
  createDownloadsService,
  DownloadsCard,
  DownloadsDock,
  DownloadsProvider,
  DownloadsStrip,
} from '@features/download';
import { READY_REPORT } from '@features/download/__tests__/connectedDownloads';
import { TelemetryProvider } from '@shared/telemetry';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { OpenStep, WireFrame } from '@testing/downloadFakes';
import { fakeAcquisition, fakeOpener, fakeScheduler, sseText } from '@testing/downloadFakes';
import {
  acquisitionFailedFrameFactory,
  acquisitionStartedFrameFactory,
  playlistRenamedFrameFactory,
  trackDeletedFrameFactory,
} from '@testing/factories';
import { flushPromises } from '@testing/flushPromises';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

const NOTICE = 'Live download updates are interrupted. Reconnecting…';
const SECOND_MS = 1_000;
const NOTICE_AFTER_MS = 3_000;
const THIRD_RECONNECT_MS = 7_000;
const STATUS_ASKED_MS = 10_000;
const FIRST_AND_RECONNECT = 2;
const LOST: OpenStep = { kind: 'throws', error: new Error('network down') };
const LIVE: OpenStep = { kind: 'live' };

function setup(...steps: readonly OpenStep[]) {
  const clock = fakeScheduler();
  const wire = fakeOpener(LIVE, ...steps);
  const acquisition = fakeAcquisition({ kind: 'started' });
  const { telemetry } = recordingTelemetry();
  const service = createDownloadsService({
    opener: wire.opener,
    acquisition: acquisition.port,
    scheduler: clock.scheduler,
    now: clock.now,
    telemetry,
    log: { warn: () => undefined },
    random: () => 0,
    onLibraryChanged: () => undefined,
    onLibraryFrame: () => false,
  });
  const view = render(
    <TelemetryProvider telemetry={telemetry}>
      <QueryClientProvider client={new QueryClient()}>
        <DownloadsProvider service={service}>
          <DownloadsDock>
            <DownloadsCard />
            <DownloadsStrip />
          </DownloadsDock>
        </DownloadsProvider>
      </QueryClientProvider>
    </TelemetryProvider>,
  );
  async function receive(...frames: readonly WireFrame[]): Promise<void> {
    await act(async () => {
      await flushPromises();
      wire.streams.at(-1)?.push(frames.map(sseText).join(''));
      await flushPromises();
    });
  }
  async function cutOff(): Promise<void> {
    await act(async () => {
      wire.streams.at(-1)?.end();
      await flushPromises();
    });
  }
  async function pass(ms: number): Promise<void> {
    await act(async () => {
      for (let left = ms; left > 0; left -= SECOND_MS) {
        clock.advance(Math.min(left, SECOND_MS));
        await flushPromises();
      }
    });
  }
  return { view, clock, wire, acquisition, receive, cutOff, pass, user: userEvent.setup() };
}

function noticeInCard(): HTMLElement {
  return within(screen.getByRole('region')).getByText(NOTICE);
}

describe('the notice that live updates are interrupted', () => {
  it('shows after 3 s without a connection, and not a moment before', async () => {
    const { receive, cutOff, pass } = setup(LOST, LOST, LOST);
    await receive(acquisitionStartedFrameFactory.build());
    await cutOff();

    await pass(NOTICE_AFTER_MS - 1);
    expect(screen.queryByText(NOTICE)).not.toBeInTheDocument();
    await pass(1);

    expect(noticeInCard()).toBeVisible();
  });

  it('stays away when the stream is back within 3 s, and counts afresh the next time', async () => {
    const { receive, cutOff, pass, wire } = setup(LIVE, LOST, LOST);
    await receive(acquisitionStartedFrameFactory.build());
    await cutOff();
    await pass(SECOND_MS);
    await receive(playlistRenamedFrameFactory.build());
    expect(wire.requests).toHaveLength(FIRST_AND_RECONNECT);

    await pass(NOTICE_AFTER_MS);
    expect(screen.queryByText(NOTICE)).not.toBeInTheDocument();
    await cutOff();
    await pass(NOTICE_AFTER_MS - 1);
    expect(screen.queryByText(NOTICE)).not.toBeInTheDocument();
    await pass(1);

    expect(noticeInCard()).toBeVisible();
  });

  it('leaves once the stream is back', async () => {
    const { receive, cutOff, pass } = setup(LOST, LOST, LIVE);
    await receive(acquisitionStartedFrameFactory.build());
    await cutOff();
    await pass(THIRD_RECONNECT_MS);
    expect(noticeInCard()).toBeVisible();

    await receive(playlistRenamedFrameFactory.build());

    expect(screen.queryByText(NOTICE)).not.toBeInTheDocument();
  });

  it('is not there while nothing downloads', async () => {
    const { receive, cutOff, pass, wire } = setup(LOST, LOST, LOST);
    await receive(acquisitionStartedFrameFactory.build());
    expect(screen.getByRole('region')).toBeVisible();
    await receive(trackDeletedFrameFactory.build());
    await cutOff();

    await pass(NOTICE_AFTER_MS);

    expect(wire.requests.length).toBeGreaterThan(1);
    expect(screen.getByRole('status')).toBeEmptyDOMElement();
    expect(screen.queryByText(NOTICE)).not.toBeInTheDocument();
  });

  it('is not there while a failed song is all that is left, and comes when its retry runs', async () => {
    const { receive, cutOff, pass, user } = setup(LOST, LOST, LOST);
    await receive(acquisitionStartedFrameFactory.build(), acquisitionFailedFrameFactory.build());
    await cutOff();

    await pass(NOTICE_AFTER_MS);
    expect(screen.getByRole('region')).toBeVisible();
    expect(screen.queryByText(NOTICE)).not.toBeInTheDocument();
    expect(screen.getByRole('status')).not.toHaveTextContent(NOTICE);
    await user.click(screen.getByRole('button', { name: 'Retry downloading First Light' }));
    await act(flushPromises);

    expect(noticeInCard()).toBeVisible();
  });

  it('leaves when the last running song ends, while the card is still there and says Done', async () => {
    const { receive, cutOff, pass, acquisition } = setup(LOST, LOST, LOST, LOST);
    await receive(acquisitionStartedFrameFactory.build());
    acquisition.reports.push(READY_REPORT);
    await cutOff();
    await pass(STATUS_ASKED_MS - 1);
    expect(noticeInCard()).toBeVisible();

    await pass(1);
    await pass(SECOND_MS);

    expect(screen.getByRole('region', { name: 'Done' })).toBeVisible();
    expect(screen.queryByText(NOTICE)).not.toBeInTheDocument();
  });

  it('is spoken once, by a live region that was there before the words', async () => {
    const { receive, cutOff, pass } = setup(LOST, LOST, LOST);
    const region = screen.getByRole('status');
    await receive(acquisitionStartedFrameFactory.build());
    await cutOff();

    await pass(NOTICE_AFTER_MS);

    expect(screen.getAllByRole('status')).toEqual([region]);
    expect(region).toHaveTextContent(NOTICE);
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('shows inside the open list too', async () => {
    const { receive, cutOff, pass, user } = setup(LOST, LOST, LOST);
    await receive(acquisitionStartedFrameFactory.build());
    await user.click(screen.getByRole('button', { name: 'See all' }));
    await cutOff();

    await pass(NOTICE_AFTER_MS);

    const list = screen.getByRole('dialog', { name: 'Downloads' });
    expect(within(list).getByText(NOTICE)).toBeVisible();
    expect(noticeInCard()).toBeVisible();
  });

  it('leaves no timer behind when the frame goes away after a failed reconnect', async () => {
    const { receive, cutOff, pass, view, clock, wire } = setup(LOST, LOST);
    await receive(acquisitionStartedFrameFactory.build());
    await cutOff();
    await pass(SECOND_MS);

    expect(wire.requests).toHaveLength(FIRST_AND_RECONNECT);
    expect(clock.pending()).toBeGreaterThan(0);
    view.unmount();

    expect(clock.pending()).toBe(0);
  });
});
