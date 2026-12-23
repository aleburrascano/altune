import type { ParsedBlock, ServerFrame } from '@features/download/core/frames';
import { latestId, NOTHING_HELD, readChunk } from '@features/download/core/frames';
import { frameName } from '@features/download/core/signals';
import type { DownloadLog } from '@features/download/ports/downloadPorts';

export interface FrameReaderDeps {
  readonly log: DownloadLog;
  readonly onChunk: () => void;
  readonly onFrame: (frame: ServerFrame) => void;
  readonly onEventsLost: () => void;
}

export interface FrameReader {
  readonly lastEventId: () => string;
  readonly read: (chunks: AsyncIterable<string>, signal: AbortSignal) => Promise<void>;
}

export function hasLeft(signal: AbortSignal): boolean {
  return signal.aborted;
}

export function createFrameReader(deps: FrameReaderDeps): FrameReader {
  const { log } = deps;
  let lastEventId = '';

  function deliver(block: ParsedBlock, signal: AbortSignal): void {
    switch (block.kind) {
      case 'tooLong':
        log.warn(`[download] dropped a frame longer than ${String(block.limit)} characters`, block);
        break;
      case 'malformed':
        log.warn(
          `[download] dropped a frame with an unreadable payload (${block.event}, ${String(block.length)} chars)`,
          block,
        );
        break;
      case 'frame':
        try {
          deps.onFrame(block.frame);
          return;
        } catch (error) {
          if (hasLeft(signal)) return;
          log.warn(`[download] handling the ${frameName(block.frame)} failed`, error);
        }
    }
    deps.onEventsLost();
  }

  return {
    lastEventId: () => lastEventId,
    read: async (chunks, signal) => {
      let held = NOTHING_HELD;
      for await (const chunk of chunks) {
        if (hasLeft(signal)) return;
        deps.onChunk();
        const parsed = readChunk(held, chunk);
        held = parsed.held;
        lastEventId = latestId(parsed.blocks, lastEventId);
        for (const block of parsed.blocks) {
          if (hasLeft(signal)) return;
          deliver(block, signal);
        }
      }
    },
  };
}
