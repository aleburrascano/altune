import type { StreamOpener } from '@features/download/ports/downloadPorts';
import type { ApiClient } from '@shared/apiClient';
import { route } from '@shared/apiClient';
import { ApiError, isAbort } from '@shared/failure';
import { warn } from '@shared/log';

export interface StreamHttpConfig {
  readonly client: ApiClient;
}

async function* textChunks(body: ReadableStream<Uint8Array>): AsyncGenerator<string> {
  const reader = body.getReader();
  const decoder = new TextDecoder();
  try {
    for (;;) {
      const next = await reader.read();
      if (next.done) break;
      yield decoder.decode(next.value, { stream: true });
    }
    const tail = decoder.decode();
    if (tail !== '') yield tail;
  } finally {
    await reader.cancel().catch((error: unknown) => {
      if (!isAbort(error)) warn('[download] closing the event stream failed', error);
    });
  }
}

function streamHeaders(lastEventId: string): Record<string, string> {
  const headers: Record<string, string> = { Accept: 'text/event-stream' };
  if (lastEventId !== '') headers['Last-Event-ID'] = lastEventId;
  return headers;
}

export function createHttpStreamOpener(config: StreamHttpConfig): StreamOpener {
  return {
    open: async ({ lastEventId, signal }) => {
      try {
        const response = await config.client.request({
          method: 'GET',
          path: route('/v1/events'),
          headers: streamHeaders(lastEventId),
          signal,
          deadline: 'caller',
        });
        if (!response.ok || response.body === null) {
          return {
            kind: 'refused',
            status: response.status,
            retryAfter: response.headers.get('Retry-After'),
          };
        }
        return { kind: 'open', chunks: textChunks(response.body) };
      } catch (cause) {
        if (!(cause instanceof ApiError)) throw cause;
        return { kind: 'refused', status: cause.status, retryAfter: null };
      }
    },
  };
}
