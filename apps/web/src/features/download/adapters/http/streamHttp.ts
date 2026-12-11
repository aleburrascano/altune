import type { StreamOpener } from '@features/download/ports/downloadPorts';
import type { AccessToken, ApiFetch } from '@shared/apiClient';
import { route } from '@shared/apiClient';
import { HTTP_UNAUTHORIZED, isAbort } from '@shared/failure';
import { warn } from '@shared/log';

export interface StreamHttpConfig {
  readonly origin: string;
  readonly fetch: ApiFetch;
  readonly accessToken: AccessToken;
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

export function createHttpStreamOpener(config: StreamHttpConfig): StreamOpener {
  return {
    open: async ({ lastEventId, signal }) => {
      const token = await config.accessToken();
      if (token === null) return { kind: 'refused', status: HTTP_UNAUTHORIZED, retryAfter: null };
      const headers = new Headers({
        Authorization: `Bearer ${token}`,
        Accept: 'text/event-stream',
      });
      if (lastEventId !== '') headers.set('Last-Event-ID', lastEventId);
      const response = await config.fetch(`${config.origin}${route('/v1/events')}`, {
        headers,
        signal,
      });
      if (!response.ok || response.body === null) {
        return {
          kind: 'refused',
          status: response.status,
          retryAfter: response.headers.get('Retry-After'),
        };
      }
      return { kind: 'open', chunks: textChunks(response.body) };
    },
  };
}
