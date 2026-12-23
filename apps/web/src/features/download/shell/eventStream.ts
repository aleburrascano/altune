import type { ParsedBlock, ServerFrame } from '@features/download/core/frames';
import { parseChunk } from '@features/download/core/frames';
import { frameName } from '@features/download/core/signals';
import type { StreamState } from '@features/download/core/stream';
import { reconnectDelayMs } from '@features/download/core/stream';
import type { DownloadLog, Scheduler, StreamOpener } from '@features/download/ports/downloadPorts';
import { failureKindOf } from '@shared/failure';

const SILENCE_LIMIT_MS = 60_000;

export interface EventStreamDeps {
  readonly opener: StreamOpener;
  readonly scheduler: Scheduler;
  readonly random: () => number;
  readonly log: DownloadLog;
  readonly onFrame: (frame: ServerFrame) => void;
  readonly onState: (state: StreamState) => void;
  readonly onEventsLost: () => void;
}

function nothing(): void {}

export function startEventStream(deps: EventStreamDeps): () => void {
  let stopped = false;
  let attempt = 0;
  let lastEventId = '';
  let live = false;
  let hasDropped = false;
  let cancelTimer = nothing;
  let controller = new AbortController();

  function arm(ms: number, run: () => void): void {
    cancelTimer();
    cancelTimer = deps.scheduler.after(ms, run);
  }

  function deliver(block: ParsedBlock): void {
    if (block.kind === 'malformed') {
      deps.log.warn(
        `[download] dropped a frame with an unreadable payload (${block.event}, ${String(block.length)} chars)`,
        block,
      );
      return;
    }
    try {
      deps.onFrame(block.frame);
    } catch (error) {
      deps.log.warn(`[download] handling the ${frameName(block.frame)} failed`, error);
    }
  }

  function goneQuiet(): void {
    const name = `attempt ${String(attempt + 1)}`;
    deps.log.warn(`[download] the event stream went quiet; reconnecting (${name})`);
    controller.abort();
  }

  function goLive(): void {
    live = true;
    deps.onState('live');
    if (hasDropped && lastEventId === '') deps.onEventsLost();
  }

  async function read(chunks: AsyncIterable<string>): Promise<void> {
    let buffer = '';
    for await (const chunk of chunks) {
      if (stopped) return;
      attempt = 0;
      if (!live) goLive();
      arm(SILENCE_LIMIT_MS, goneQuiet);
      const parsed = parseChunk(buffer, chunk, lastEventId);
      buffer = parsed.remainder;
      lastEventId = parsed.lastEventId;
      parsed.blocks.forEach(deliver);
    }
  }

  function reconnectAfter(minimumMs: number): void {
    if (stopped) return;
    live = false;
    hasDropped = true;
    deps.onState('down');
    const delay = reconnectDelayMs(attempt, minimumMs, deps.random());
    attempt += 1;
    arm(delay, () => {
      void run();
    });
  }

  async function run(): Promise<void> {
    controller = new AbortController();
    const { signal } = controller;
    let minimumMs = 0;
    try {
      arm(SILENCE_LIMIT_MS, goneQuiet);
      const opening = await deps.opener.open({ lastEventId, signal });
      if (opening.kind === 'refused') {
        minimumMs = opening.waitMs;
        deps.log.warn(
          `[download] the event stream was refused (${failureKindOf(opening.error)})`,
          opening.error,
        );
      } else {
        await read(opening.chunks);
      }
    } catch (error) {
      if (!stopped && !signal.aborted) deps.log.warn('[download] the event stream failed', error);
    }
    reconnectAfter(minimumMs);
  }

  deps.onState('connecting');
  void run();

  return () => {
    stopped = true;
    cancelTimer();
    controller.abort();
  };
}
