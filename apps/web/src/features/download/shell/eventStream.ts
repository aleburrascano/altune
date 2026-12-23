import type { ServerFrame } from '@features/download/core/frames';
import type { Connection } from '@features/download/core/stream';
import {
  errorsOf,
  FIRST_CONNECTION,
  hasLostEvents,
  nextConnection,
  reconnectDelayMs,
  SILENCE_LIMIT_MS,
  waitAskedMs,
} from '@features/download/core/stream';
import type { DownloadLog, Scheduler, StreamOpener } from '@features/download/ports/downloadPorts';
import { createFrameReader, hasLeft } from '@features/download/shell/frameReader';
import { failureKindOf } from '@shared/failure';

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

  function warnOfLoss(what: string, ...details: readonly unknown[]): void {
    const attempt = String(errorsOf(connection) + 1);
    log.warn(`[download] the event stream ${what}; reconnecting (attempt ${attempt})`, ...details);
  }

  function goneQuiet(): void {
    warnOfLoss('went quiet');
    leave?.();
  }

  function heard(): void {
    arm(SILENCE_LIMIT_MS, goneQuiet);
    if (connection.phase === 'live') return;
    const isMissingEvents = hasLostEvents(connection, frames.lastEventId());
    connection = nextConnection(connection, 'heard');
    deps.onLive();
    if (isMissingEvents && connection.phase === 'live') deps.onEventsLost();
  }

  async function openAndRead(signal: AbortSignal): Promise<number> {
    try {
      const opening = await opener.open({ lastEventId: frames.lastEventId(), signal });
      if (opening.kind === 'open') {
        await frames.read(opening.chunks, signal);
        return 0;
      }
      const { error } = opening;
      if (!hasLeft(signal)) warnOfLoss(`was refused (${failureKindOf(error)})`, error);
      return waitAskedMs(error.waitMs);
    } catch (error) {
      if (!hasLeft(signal)) warnOfLoss('failed', error);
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
