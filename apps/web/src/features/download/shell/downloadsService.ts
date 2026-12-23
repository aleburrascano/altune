import { errorReasonOf } from '@features/download/core/errorReason';
import type { ServerFrame } from '@features/download/core/frames';
import type { LifecycleEvent } from '@features/download/core/lifecycle';
import { rowOf, rowsOf } from '@features/download/core/lifecycle';
import type { RetryOutcome } from '@features/download/core/retry';
import { shownPhase } from '@features/download/core/shownDownloads';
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
import type { AskedRow, StatusChecks } from '@features/download/shell/statusChecks';
import { createStatusChecks } from '@features/download/shell/statusChecks';
import type { Telemetry } from '@shared/telemetry';

const LIBRARY_REFRESH_DELAY_MS = 300;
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
  readonly checks: StatusChecks;
}

export function createDownloadsService(deps: DownloadsServiceDeps): DownloadsService {
  const store = createDownloadsStore(deps.scheduler);
  const reporter = createAcquisitionReporter(deps.telemetry);
  let cancelRefresh: (() => void) | null = null;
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

  function apply(event: LifecycleEvent, source: StateSource): boolean {
    const changed =
      event.type === 'started' || event.type === 'completed' || event.type === 'failed'
        ? reporter.stateChanged(source)
        : null;
    if (!store.send(event)) return false;
    if (changed !== null && 'trackId' in event) {
      const row = rowOf(store.getState(), event.trackId);
      const shown = row === undefined ? undefined : shownPhase(row);
      reporter.stateShown(changed, confirms(shown, expectedPhase(event)));
    }
    if (event.type === 'started' || event.type === 'progressed') {
      if (event.names.title !== null) reporter.barNamed(event.trackId);
    }
    return true;
  }

  function applyLive(event: LifecycleEvent): void {
    if (!apply(event, 'sse')) return;
    if (event.type === 'completed' || event.type === 'failed') {
      void settle(event.trackId, event.type);
    }
  }

  function applyChecked(event: LifecycleEvent, report: TrackStatusReport): void {
    if (!apply(event, 'poll')) return;
    if (event.type === 'completed' || event.type === 'failed') {
      reporter.settling(event.trackId).ended(event.type, report);
    }
  }

  function isAppliedByLibrary(frame: ServerFrame, signal: Signal): boolean {
    return signal.lifecycle === null && deps.onLibraryFrame(frame);
  }

  function handle(frame: ServerFrame): void {
    const signal = signalOf(frame);
    if (!signal.recognised)
      deps.log.warn(`[download] ignored an unknown ${frame.event} frame`, frame.id);
    if (signal.lifecycle !== null) applyLive(signal.lifecycle);
    if (signal.libraryChanged && !isAppliedByLibrary(frame, signal)) refreshLibrary();
    if (saysEventsWereLost(frame)) session.checks.eventsLost();
  }

  function eventsLost(): void {
    refreshLibrary();
    session.checks.eventsLost();
  }

  function settleAs(trackId: string, report: TrackStatusReport): void {
    switch (report.status) {
      case 'ready':
        applyChecked({ type: 'completed', trackId }, report);
        break;
      case 'failed':
        applyChecked(
          { type: 'failed', trackId, reason: errorReasonOf(report.failureReason) },
          report,
        );
        break;
      case 'missing':
        applyChecked({ type: 'deleted', trackId }, report);
        break;
      case 'pending':
      case 'unknown':
        return;
    }
    refreshLibrary();
  }

  function answered(asked: AskedRow, report: TrackStatusReport): void {
    if (rowOf(store.getState(), asked.trackId) !== asked.row) return;
    settleAs(asked.trackId, report);
  }

  function rows(): readonly AskedRow[] {
    return rowsOf(store.getState()).map(([trackId, row]) => ({ trackId, row }));
  }

  function newSession(): Session {
    const { acquisition, scheduler, log } = deps;
    return {
      retrying: new Map(),
      checks: createStatusChecks({ acquisition, scheduler, log, rows, onAnswer: answered }),
    };
  }

  let session = newSession();

  function streamLost(): void {
    session.checks.streamDown();
    cancelNotice ??= deps.scheduler.after(NOTICE_AFTER_MS, () => {
      store.interrupted();
    });
  }

  function streamBack(): void {
    session.checks.streamLive();
    cancelNotice?.();
    cancelNotice = null;
    store.reconnected();
  }

  function follow(): () => void {
    const stopStream = startEventStream({
      opener: deps.opener,
      scheduler: deps.scheduler,
      random: deps.random,
      log: deps.log,
      onFrame: handle,
      onEventsLost: eventsLost,
      onState: (state) => {
        if (state === 'down') streamLost();
        else streamBack();
      },
    });
    return () => {
      stopStream();
      session.checks.stop();
      streamBack();
      cancelRefresh?.();
      cancelRefresh = null;
      session = newSession();
      store.reset();
    };
  }

  const callers = new Set<symbol>();
  let stopFollowing: (() => void) | null = null;

  function connect(): () => void {
    const caller = Symbol('caller');
    callers.add(caller);
    stopFollowing ??= follow();
    return () => {
      callers.delete(caller);
      if (callers.size > 0) return;
      stopFollowing?.();
      stopFollowing = null;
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
        mine.checks.retryAccepted(trackId);
        refreshLibrary();
      } else store.send({ type: 'retryRefused', trackId, refusal: outcome.refusal });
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
