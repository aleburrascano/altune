import type { AccessToken, ApiFetch } from '@shared/apiClient';
import { correlationIdOfReply, route } from '@shared/apiClient';
import { ApiError, HTTP_UNAUTHORIZED, NetworkFailure } from '@shared/failure';
import type { ClientEventType } from '@shared/telemetry/core/events';
import { isOperational } from '@shared/telemetry/core/events';
import type { EventSender, SendAccess } from '@shared/telemetry/ports/telemetry';
import { startDeadline } from '@shared/timing';

const SEND_TIMEOUT_MS = 15_000;

interface EventSenderParts {
  readonly origin: string;
  readonly fetch: ApiFetch;
  readonly accessToken: AccessToken;
  readonly appVersion: string;
}

function pathOf(type: ClientEventType, access: SendAccess): string {
  if (access === 'open') return route('/v1/public/telemetry/events');
  return isOperational(type) ? route('/v1/telemetry/events') : route('/v1/discovery/events');
}

async function headersOf(
  parts: EventSenderParts,
  access: SendAccess,
): Promise<Record<string, string>> {
  const base = { Accept: 'application/json', 'Content-Type': 'application/json' };
  if (access === 'open') {
    return { ...base, 'X-Altune-Platform': 'web', 'X-Altune-App-Version': parts.appVersion };
  }
  const token = await parts.accessToken();
  if (token === null) throw new ApiError(HTTP_UNAUTHORIZED, 'no signed-in session', undefined);
  return { ...base, Authorization: `Bearer ${token}` };
}

export function createHttpEventSender(parts: EventSenderParts): EventSender {
  return {
    async send(event, access) {
      const headers = await headersOf(parts, access);
      const deadline = startDeadline(undefined, SEND_TIMEOUT_MS);
      try {
        const response = await parts.fetch(`${parts.origin}${pathOf(event.type, access)}`, {
          method: 'POST',
          keepalive: true,
          signal: deadline.signal,
          headers,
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
