import { createDownloadsService } from '@features/download';
import type { TrackStatusReport } from '@features/download/core/statusReport';
import type { Telemetry } from '@shared/telemetry';
import type { OpenStep, RetryAnswer, WireFrame } from '@testing/downloadFakes';
import { fakeAcquisition, fakeOpener, fakeScheduler, sseText } from '@testing/downloadFakes';
import { flushPromises } from '@testing/flushPromises';
import { recordingTelemetry } from '@testing/telemetryFakes';

export const READY_REPORT: TrackStatusReport = {
  status: 'ready',
  attempt: null,
  facts: {
    queueWaitMs: 11,
    searchMs: 12,
    selectMs: 13,
    downloadMs: 14,
    verifyMs: 15,
    tagMs: 16,
    storeMs: 17,
    updateTrackMs: 18,
  },
};

export const PENDING_REPORT: TrackStatusReport = {
  status: 'pending',
};

interface Logged {
  readonly message: string;
  readonly details: readonly unknown[];
}

interface Reporting {
  isBroken: boolean;
}

function breakableTelemetry(telemetry: Telemetry, reporting: Reporting): Telemetry {
  function whole(): Telemetry {
    if (reporting.isBroken) throw new Error('reporting usage broke');
    return telemetry;
  }
  return {
    ...telemetry,
    get journeyEnv() {
      return whole().journeyEnv;
    },
    record: (event) => {
      whole().record(event);
    },
  };
}

export function connected(outcomes: readonly RetryAnswer[] = [], ...steps: readonly OpenStep[]) {
  const clock = fakeScheduler();
  const wire = fakeOpener({ kind: 'live' }, ...steps);
  const recorded = recordingTelemetry();
  const warnings: string[] = [];
  const logged: Logged[] = [];
  const script = fakeAcquisition(...outcomes);
  const reporting: Reporting = { isBroken: false };
  const frames: string[] = [];
  const chance = { value: 0 };
  const refreshes = { count: 0, fail: false, frames, claim: new Set<string>() };
  const service = createDownloadsService({
    opener: wire.opener,
    scheduler: clock.scheduler,
    now: clock.now,
    acquisition: script.port,
    telemetry: breakableTelemetry(recorded.telemetry, reporting),
    log: {
      warn: (message, ...details) => {
        warnings.push(message);
        logged.push({ message, details });
      },
    },
    random: () => chance.value,
    onLibraryFrame: (frame) => {
      if (refreshes.fail) throw new Error('taking the library frame broke');
      refreshes.frames.push(frame.event);
      return refreshes.claim.has(frame.event);
    },
    onLibraryChanged: () => {
      refreshes.count += 1;
      if (refreshes.fail) throw new Error('library refresh broke');
    },
  });
  const stop = service.connect();
  async function receive(...frames: readonly WireFrame[]) {
    await flushPromises();
    wire.streams.at(-1)?.push(frames.map(sseText).join(''));
    await flushPromises();
  }
  function about(trackId: string): readonly Logged[] {
    return logged.filter(({ message }) => message.includes(trackId));
  }
  return {
    service,
    clock,
    wire,
    script,
    refreshes,
    chance,
    reporting,
    stop,
    receive,
    recorded,
    warnings,
    logged,
    about,
  };
}

export type Connected = ReturnType<typeof connected>;

export async function pass(harness: Connected, ms: number): Promise<void> {
  harness.clock.advance(ms);
  await flushPromises();
}

export function phases(service: Connected['service']): Record<string, string> {
  return Object.fromEntries(service.getState().items.map((item) => [item.trackId, item.phase]));
}

export function reasons(service: Connected['service']): Record<string, string> {
  const found: Record<string, string> = {};
  for (const { trackId, error } of service.getState().items) {
    if (error?.kind === 'download') found[trackId] = error.reason;
  }
  return found;
}
