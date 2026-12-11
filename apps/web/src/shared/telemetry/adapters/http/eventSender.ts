import type { AccessToken, ApiFetch } from '@shared/apiClient';
import { correlationIdOfReply } from '@shared/apiClient';
import { ApiError, HTTP_UNAUTHORIZED, NetworkFailure } from '@shared/failure';
import { eventPath } from '@shared/telemetry/core/events';
import type { EventSender } from '@shared/telemetry/ports/telemetry';
import { startDeadline } from '@shared/timing';

const SEND_TIMEOUT_MS = 15_000;

interface EventSenderParts {
  readonly origin: string;
  readonly fetch: ApiFetch;
  readonly accessToken: AccessToken;
}

export function createHttpEventSender(parts: EventSenderParts): EventSender {
  return {
    async send(event) {
      const token = await parts.accessToken();
      if (token === null) throw new ApiError(HTTP_UNAUTHORIZED, 'no signed-in session', undefined);
      const deadline = startDeadline(undefined, SEND_TIMEOUT_MS);
      try {
        const response = await parts.fetch(`${parts.origin}${eventPath(event.type)}`, {
          method: 'POST',
          keepalive: true,
          signal: deadline.signal,
          headers: {
            Authorization: `Bearer ${token}`,
            Accept: 'application/json',
            'Content-Type': 'application/json',
          },
          body: JSON.stringify(event),
        });
        if (!response.ok) {
          const id = correlationIdOfReply(response);
          throw new ApiError(response.status, response.statusText, undefined, id);
        }
      } catch (cause) {
        if (cause instanceof ApiError) throw cause;
        throw new NetworkFailure(
          deadline.signal.aborted ? 'timeout' : 'unreachable',
          cause instanceof Error ? cause.message : 'the request failed',
        );
      } finally {
        deadline.release();
      }
    },
  };
}
