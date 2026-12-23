import { retryAfterMs } from '@features/download/core/stream';
import type { DownloadLog, StreamOpener } from '@features/download/ports/downloadPorts';
import type { ApiClient } from '@shared/apiClient';
import { refusalOfReply, route } from '@shared/apiClient';
import { ApiError, ContractError, isAbort, NetworkFailure } from '@shared/failure';

export interface StreamHttpConfig {
  readonly client: ApiClient;
  readonly log: DownloadLog;
  readonly now: () => number;
}

function breakOf(cause: unknown): NetworkFailure {
  const message = cause instanceof Error ? cause.message : 'the event stream broke';
  return new NetworkFailure('unreachable', message);
}

async function* textChunks(
  body: ReadableStream<Uint8Array>,
  signal: AbortSignal,
  log: DownloadLog,
): AsyncGenerator<string> {
  const reader = body.getReader();
  const decoder = new TextDecoder();
  let brokenBy: unknown = null;
  try {
    for (;;) {
      const next = await reader.read().catch((cause: unknown) => {
        brokenBy = cause;
        throw signal.aborted ? cause : breakOf(cause);
      });
      if (next.done) break;
      yield decoder.decode(next.value, { stream: true });
    }
    const tail = decoder.decode();
    if (tail !== '') yield tail;
  } finally {
    await reader.cancel().catch((error: unknown) => {
      if (signal.aborted || error === brokenBy || isAbort(error)) return;
      log.warn('[download] closing the event stream failed', error);
    });
  }
}

function streamHeaders(lastEventId: string): Record<string, string> {
  const headers: Record<string, string> = { Accept: 'text/event-stream' };
  if (lastEventId !== '') headers['Last-Event-ID'] = lastEventId;
  return headers;
}

export function createHttpStreamOpener({ client, log, now }: StreamHttpConfig): StreamOpener {
  return {
    open: async ({ lastEventId, signal }) => {
      try {
        const response = await client.request({
          method: 'GET',
          path: route('/v1/events'),
          headers: streamHeaders(lastEventId),
          signal,
        });
        if (!response.ok) {
          const waitMs = retryAfterMs(response.headers.get('Retry-After'), now());
          return { kind: 'refused', error: await refusalOfReply(response), waitMs };
        }
        if (response.body === null) throw new ContractError('events', 'the reply has no body');
        return { kind: 'open', chunks: textChunks(response.body, signal, log) };
      } catch (cause) {
        if (!(cause instanceof ApiError)) throw cause;
        return { kind: 'refused', error: cause, waitMs: 0 };
      }
    },
  };
}
