import {
  createDownloadsService,
  DownloadsCard,
  DownloadsDock,
  DownloadsProvider,
  DownloadsStrip,
} from '@features/download';
import type { AcquisitionPort, StreamOpener } from '@features/download/ports/downloadPorts';
import { TelemetryProvider } from '@shared/telemetry';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import type { FakeAcquisition, WireFrame } from '@testing/downloadFakes';
import { fakeAcquisition, fakeOpener, fakeScheduler, sseText } from '@testing/downloadFakes';
import { flushPromises } from '@testing/flushPromises';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { act, render } from '@testing-library/react';
import userEvent from '@testing-library/user-event';

export type Part = 'card' | 'strip';

interface ServerPorts {
  readonly opener: StreamOpener;
  readonly acquisition: AcquisitionPort;
}

export function renderDock(ports: ServerPorts, part: Part) {
  const clock = fakeScheduler();
  const recorded = recordingTelemetry();
  const service = createDownloadsService({
    ...ports,
    scheduler: clock.scheduler,
    now: clock.now,
    telemetry: recorded.telemetry,
    log: { warn: () => undefined },
    random: () => 0,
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
  return { clock, view, recorded, user: userEvent.setup() };
}

export function setup(retry: FakeAcquisition = fakeAcquisition(), part: Part = 'card') {
  const wire = fakeOpener({ kind: 'live' });
  const dock = renderDock({ opener: wire.opener, acquisition: retry.port }, part);
  async function receive(...frames: readonly WireFrame[]): Promise<void> {
    await act(async () => {
      await flushPromises();
      wire.streams[0]?.push(frames.map(sseText).join(''));
      await flushPromises();
    });
  }
  return { ...dock, wire, receive, retry };
}
