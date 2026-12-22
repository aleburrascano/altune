import { failureNoteOf } from '@features/download/core/failureReason';
import type { ServerFrame } from '@features/download/core/frames';
import type { LifecycleEvent } from '@features/download/core/lifecycle';
import { IN_FLIGHT_PHASES } from '@features/download/core/phase';
import type { RetryOutcome } from '@features/download/core/retry';
import { signalOf } from '@features/download/core/signals';
import type { Outcome } from '@features/download/core/statusReport';
import { expectedPhase, outcomeOf } from '@features/download/core/statusReport';
import type {
  AcquisitionPort,
  DownloadLog,
  DownloadsService,
  Scheduler,
  StreamOpener,
} from '@features/download/ports/downloadPorts';
import type { StateSource } from '@features/download/shell/acquisitionReporter';
import { createAcquisitionReporter } from '@features/download/shell/acquisitionReporter';
import { createDownloadsStore } from '@features/download/shell/downloadsStore';
import { startEventStream } from '@features/download/shell/eventStream';
import type { Telemetry } from '@shared/telemetry';

const LIBRARY_REFRESH_DELAY_MS = 300;
const POLL_DOWN_MS = 10_000;

export interface DownloadsServiceDeps {
  readonly opener: StreamOpener;
  readonly scheduler: Scheduler;
  readonly acquisition: AcquisitionPort;
  readonly random: () => number;
  readonly now: () => number;
  readonly onLibraryChanged: () => void;
  readonly onLibraryFrame: (frame: ServerFrame) => boolean;
  readonly telemetry: Telemetry;
  readonly log: DownloadLog;
}

export function createDownloadsService(deps: DownloadsServiceDeps): DownloadsService {
  const store = createDownloadsStore(deps.scheduler);
  const retrying = new Map<string, Promise<RetryOutcome>>();
  const reporter = createAcquisitionReporter(deps.telemetry);
  let cancelRefresh: (() => void) | null = null;
  let cancelPoll: (() => void) | null = null;

  function refreshLibrary(): void {
    if (cancelRefresh !== null) return;
    cancelRefresh = deps.scheduler.after(LIBRARY_REFRESH_DELAY_MS, () => {
      cancelRefresh = null;
      try {
        deps.onLibraryChanged();
      } catch (error) {
        deps.log.warn('[download] refreshing the library failed', error);
      }
    });
  }

  async function settle(trackId: string, announced: Outcome): Promise<void> {
    try {
      const report = await deps.acquisition.status(trackId);
      const outcome = outcomeOf(report, announced);
      if (outcome !== null) reporter.settled(trackId, outcome, report);
    } catch (error) {
      deps.log.warn('[download] reading the track status failed', error);
      reporter.settled(trackId, announced, null);
    }
  }

  function apply(event: LifecycleEvent, source: StateSource): void {
    const changed =
      event.type === 'started' || event.type === 'completed' || event.type === 'failed'
        ? reporter.stateChanged(source)
        : null;
    store.send(event);
    if (changed !== null && 'trackId' in event) {
      const shown = store.getState().lifecycle.entries[event.trackId]?.phase;
      reporter.stateShown(changed, shown === expectedPhase(event));
    }
    if (event.type === 'started' || event.type === 'progressed') {
      if (event.meta.title !== null) reporter.barNamed(event.trackId);
    }
    if (event.type === 'completed' || event.type === 'failed') {
      void settle(event.trackId, event.type);
    }
  }

  function handle(frame: ServerFrame): void {
    const signal = signalOf(frame);
    if (!signal.recognised)
      deps.log.warn(`[download] ignored an unknown ${frame.event} frame`, frame.id);
    if (signal.lifecycle !== null) apply(signal.lifecycle, 'sse');
    const note = failureNoteOf(frame);
    if (note !== null) store.noteReason(note.trackId, note.reason);
    const claimed = deps.onLibraryFrame(frame);
    if (signal.libraryChanged && !claimed) refreshLibrary();
  }

  async function pollOne(trackId: string): Promise<void> {
    try {
      const report = await deps.acquisition.status(trackId);
      if (report.status === 'ready') apply({ type: 'completed', trackId }, 'poll');
      if (report.status === 'failed') apply({ type: 'failed', trackId }, 'poll');
      if (report.status === 'ready' || report.status === 'failed') refreshLibrary();
    } catch (error) {
      deps.log.warn('[download] polling the track status failed', error);
    }
  }

  function pollWhileDown(): void {
    stopPolling();
    cancelPoll = deps.scheduler.after(POLL_DOWN_MS, () => {
      cancelPoll = null;
      const state = store.getState();
      if (state.stream !== 'down') return;
      Object.values(state.lifecycle.entries)
        .filter((entry) => IN_FLIGHT_PHASES.some((phase) => phase === entry.phase))
        .forEach((entry) => {
          void pollOne(entry.trackId);
        });
      pollWhileDown();
    });
  }

  function stopPolling(): void {
    cancelPoll?.();
    cancelPoll = null;
  }

  function connect(): () => void {
    const stopStream = startEventStream({
      opener: deps.opener,
      scheduler: deps.scheduler,
      random: deps.random,
      now: deps.now,
      log: deps.log,
      onFrame: handle,
      onState: (state) => {
        store.setStream(state);
        if (state === 'down') pollWhileDown();
        else stopPolling();
      },
    });
    return () => {
      stopStream();
      stopPolling();
      cancelRefresh?.();
      cancelRefresh = null;
      store.reset();
    };
  }

  async function sendRetry(trackId: string): Promise<RetryOutcome> {
    try {
      const outcome = await deps.acquisition.retry(trackId);
      store.send({ type: outcome.kind === 'started' ? 'retried' : 'retryRefused', trackId });
      if (outcome.kind === 'started') refreshLibrary();
      return outcome;
    } finally {
      retrying.delete(trackId);
    }
  }

  function retry(trackId: string): Promise<RetryOutcome> {
    const running = retrying.get(trackId);
    if (running !== undefined) return running;
    const next = sendRetry(trackId);
    retrying.set(trackId, next);
    return next;
  }

  return {
    getState: () => store.getState(),
    subscribe: (listener) => store.subscribe(listener),
    connect,
    retry,
  };
}
