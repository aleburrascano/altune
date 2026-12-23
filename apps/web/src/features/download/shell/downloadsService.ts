import { failureNoteOf } from '@features/download/core/failureReason';
import type { ServerFrame } from '@features/download/core/frames';
import type { DownloadEntry, LifecycleEvent } from '@features/download/core/lifecycle';
import { IN_FLIGHT_PHASES } from '@features/download/core/phase';
import type { RetryOutcome } from '@features/download/core/retry';
import type { Signal } from '@features/download/core/signals';
import { saysEventsWereLost, signalOf } from '@features/download/core/signals';
import type { Outcome, TrackStatusReport } from '@features/download/core/statusReport';
import { confirms, expectedPhase, outcomeOf } from '@features/download/core/statusReport';
import type {
  AcquisitionPort,
  DownloadLog,
  DownloadsService,
  LibraryFrame,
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
const NOTICE_AFTER_MS = 3_000;

export interface DownloadsServiceDeps {
  readonly opener: StreamOpener;
  readonly scheduler: Scheduler;
  readonly acquisition: AcquisitionPort;
  readonly random: () => number;
  readonly onLibraryChanged: () => void;
  readonly onLibraryFrame: (frame: LibraryFrame) => boolean;
  readonly telemetry: Telemetry;
  readonly log: DownloadLog;
}

interface Session {
  readonly retrying: Map<string, Promise<RetryOutcome>>;
  readonly checking: Map<string, Promise<void>>;
}

function newSession(): Session {
  return { retrying: new Map(), checking: new Map() };
}

export function createDownloadsService(deps: DownloadsServiceDeps): DownloadsService {
  const store = createDownloadsStore(deps.scheduler);
  let session = newSession();
  const reporter = createAcquisitionReporter(deps.telemetry);
  let cancelRefresh: (() => void) | null = null;
  let cancelPoll: (() => void) | null = null;
  let cancelNotice: (() => void) | null = null;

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
    const mine = session;
    const settling = reporter.settling(trackId);
    try {
      const report = await deps.acquisition.status(trackId);
      if (mine !== session) return;
      const outcome = outcomeOf(report, announced);
      if (outcome === null) settling.stillRunning();
      else settling.ended(outcome, report);
    } catch (error) {
      if (mine !== session) return;
      deps.log.warn(`[download] reading the status of track ${trackId} failed`, error);
      settling.ended(announced, null);
    }
  }

  function apply(event: LifecycleEvent, source: StateSource): void {
    const changed =
      event.type === 'started' || event.type === 'completed' || event.type === 'failed'
        ? reporter.stateChanged(source)
        : null;
    if (!store.send(event)) return;
    if (changed !== null && 'trackId' in event) {
      const shown = store.getState().lifecycle.entries[event.trackId]?.phase;
      reporter.stateShown(changed, confirms(shown, expectedPhase(event)));
    }
    if (event.type === 'started' || event.type === 'progressed') {
      if (event.meta.title !== null) reporter.barNamed(event.trackId);
    }
    if (event.type === 'completed' || event.type === 'failed') {
      void settle(event.trackId, event.type);
    }
  }

  function isAppliedByLibrary(frame: ServerFrame, signal: Signal): boolean {
    return signal.lifecycle === null && deps.onLibraryFrame(frame);
  }

  function handle(frame: ServerFrame): void {
    const signal = signalOf(frame);
    if (!signal.recognised)
      deps.log.warn(`[download] ignored an unknown ${frame.event} frame`, frame.id);
    if (signal.lifecycle !== null) apply(signal.lifecycle, 'sse');
    const note = failureNoteOf(frame);
    if (note !== null) store.noteReason(note.trackId, note.reason);
    if (signal.libraryChanged && !isAppliedByLibrary(frame, signal)) refreshLibrary();
    if (saysEventsWereLost(frame)) {
      running().forEach((entry) => {
        void checkAfresh(entry.trackId);
      });
    }
  }

  function settleAs(trackId: string, report: TrackStatusReport): void {
    switch (report.status) {
      case 'ready':
        apply({ type: 'completed', trackId }, 'poll');
        break;
      case 'failed':
        apply({ type: 'failed', trackId }, 'poll');
        store.noteReason(trackId, report.failureReason ?? '');
        break;
      case 'missing':
        apply({ type: 'deleted', trackId }, 'poll');
        break;
      case 'pending':
      case 'unknown':
        return;
    }
    refreshLibrary();
  }

  async function settleFromStatus(asked: DownloadEntry): Promise<void> {
    const { trackId } = asked;
    try {
      const report = await deps.acquisition.status(trackId);
      if (store.getState().lifecycle.entries[trackId] !== asked) return;
      settleAs(trackId, report);
    } catch (error) {
      deps.log.warn(`[download] polling the status of track ${trackId} failed`, error);
    }
  }

  function running(): readonly DownloadEntry[] {
    return Object.values(store.getState().lifecycle.entries).filter((entry) =>
      IN_FLIGHT_PHASES.some((phase) => phase === entry.phase),
    );
  }

  function checkStatus(entry: DownloadEntry): void {
    const { checking } = session;
    if (checking.has(entry.trackId)) return;
    const check = settleFromStatus(entry).finally(() => {
      checking.delete(entry.trackId);
    });
    checking.set(entry.trackId, check);
  }

  async function checkAfresh(trackId: string): Promise<void> {
    const mine = session;
    await mine.checking.get(trackId);
    if (mine !== session) return;
    running()
      .filter((entry) => entry.trackId === trackId)
      .forEach(checkStatus);
  }

  function pollWhileDown(): void {
    if (cancelPoll !== null) return;
    cancelPoll = deps.scheduler.after(POLL_DOWN_MS, () => {
      cancelPoll = null;
      running().forEach(checkStatus);
      pollWhileDown();
    });
  }

  function stopPolling(): void {
    cancelPoll?.();
    cancelPoll = null;
  }

  function streamLost(): void {
    pollWhileDown();
    cancelNotice ??= deps.scheduler.after(NOTICE_AFTER_MS, () => {
      store.interrupted();
    });
  }

  function streamBack(): void {
    stopPolling();
    cancelNotice?.();
    cancelNotice = null;
    store.reconnected();
  }

  function connect(): () => void {
    const stopStream = startEventStream({
      opener: deps.opener,
      scheduler: deps.scheduler,
      random: deps.random,
      log: deps.log,
      onFrame: handle,
      onState: (state) => {
        if (state === 'down') streamLost();
        else streamBack();
      },
    });
    return () => {
      stopStream();
      streamBack();
      cancelRefresh?.();
      cancelRefresh = null;
      session = newSession();
      store.reset();
    };
  }

  async function askForRetry(trackId: string): Promise<RetryOutcome> {
    try {
      return await deps.acquisition.retry(trackId);
    } catch (error) {
      deps.log.warn(`[download] retrying track ${trackId} broke`, error);
      return { kind: 'refused', refusal: 'unknown' };
    }
  }

  async function sendRetry(trackId: string): Promise<RetryOutcome> {
    const mine = session;
    store.send({ type: 'retrySent', trackId });
    try {
      const outcome = await askForRetry(trackId);
      if (mine !== session) return outcome;
      if (outcome.kind === 'started') {
        store.send({ type: 'retried', trackId });
        refreshLibrary();
      } else if (store.send({ type: 'retryRefused', trackId })) {
        store.noteRefusal(trackId, outcome.refusal);
      }
      return outcome;
    } finally {
      mine.retrying.delete(trackId);
    }
  }

  function retry(trackId: string): Promise<RetryOutcome> {
    const running = session.retrying.get(trackId);
    if (running !== undefined) return running;
    const next = sendRetry(trackId);
    session.retrying.set(trackId, next);
    return next;
  }

  return {
    getState: () => store.getShown(),
    subscribe: (listener) => store.subscribe(listener),
    connect,
    retry,
  };
}
