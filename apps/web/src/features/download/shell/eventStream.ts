import type { ServerFrame } from '@features/download/core/frames';
import type { Connection } from '@features/download/core/stream';
import {
  errorsOf,
  FIRST_CONNECTION,
  nextConnection,
  reconnectDelayMs,
} from '@features/download/core/stream';
import type { DownloadLog, Scheduler, StreamOpener } from '@features/download/ports/downloadPorts';
import { createFrameReader, hasLeft } from '@features/download/shell/frameReader';
import { failureKindOf } from '@shared/failure';

const SILENCE_LIMIT_MS = 60_000;

export interface EventStreamDeps {
  readonly opener: StreamOpener;
  readonly scheduler: Scheduler;
  readonly random: () => number;
  readonly log: DownloadLog;
  readonly onFrame: (frame: ServerFrame) => void;
  readonly onLive: () => void;
  readonly onDown: () => void;
  readonly onEventsLost: () => void;
}

export function startEventStream(deps: EventStreamDeps): () => void {
  const { opener, scheduler, log } = deps;
  let connection: Connection = FIRST_CONNECTION;
  let cancelTimer: (() => void) | null = null;
  let leave: (() => void) | null = null;
  const frames = createFrameReader({ ...deps, onChunk: heard });

  function arm(ms: number, run: () => void): void {
    cancelTimer?.();
    cancelTimer = scheduler.after(ms, run);
  }

  function goneQuiet(): void {
    const name = `attempt ${String(errorsOf(connection) + 1)}`;
    log.warn(`[download] the event stream went quiet; reconnecting (${name})`);
    leave?.();
  }

  function heard(): void {
    arm(SILENCE_LIMIT_MS, goneQuiet);
    if (connection.phase === 'live') return;
    const wasBroken = errorsOf(connection) > 0;
    connection = nextConnection(connection, 'heard');
    deps.onLive();
    if (wasBroken && frames.lastEventId() === '' && connection.phase === 'live')
      deps.onEventsLost();
  }

  async function openAndRead(signal: AbortSignal): Promise<number> {
    try {
      const opening = await opener.open({ lastEventId: frames.lastEventId(), signal });
      if (opening.kind === 'open') {
        await frames.read(opening.chunks, signal);
        return 0;
      }
      const { error, waitMs } = opening;
      if (!hasLeft(signal))
        log.warn(`[download] the event stream was refused (${failureKindOf(error)})`, error);
      return waitMs;
    } catch (error) {
      if (!hasLeft(signal)) log.warn('[download] the event stream failed', error);
      return 0;
    }
  }

  function reconnectAfter(minimumMs: number): void {
    const delay = reconnectDelayMs(errorsOf(connection), minimumMs, deps.random());
    connection = nextConnection(connection, 'broke');
    deps.onDown();
    arm(delay, () => {
      connection = nextConnection(connection, 'due');
      void connect();
    });
  }

  async function connect(): Promise<void> {
    const controller = new AbortController();
    leave = () => {
      controller.abort();
    };
    arm(SILENCE_LIMIT_MS, goneQuiet);
    const minimumMs = await openAndRead(controller.signal);
    if (connection.phase !== 'stopped') reconnectAfter(minimumMs);
  }

  void connect();

  return () => {
    connection = nextConnection(connection, 'stopped');
    cancelTimer?.();
    leave?.();
  };
}
