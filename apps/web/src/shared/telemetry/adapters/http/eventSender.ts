import type { ApiClient, ApiHeaders } from '@shared/apiClient';
import { refusalOf, route } from '@shared/apiClient';
import type { ClientEventType } from '@shared/telemetry/core/events';
import { isOperational } from '@shared/telemetry/core/events';
import type { EventSender, SendAccess } from '@shared/telemetry/ports/telemetry';

interface EventSenderParts {
  readonly client: ApiClient;
  readonly appVersion: string;
}

function pathOf(type: ClientEventType, access: SendAccess): string {
  if (access === 'open') return route('/v1/public/telemetry/events');
  return isOperational(type) ? route('/v1/telemetry/events') : route('/v1/discovery/events');
}

function headersOf(parts: EventSenderParts, access: SendAccess): ApiHeaders {
  const base = { 'Content-Type': 'application/json' };
  if (access === 'signed_in') return base;
  return { ...base, 'X-Altune-Platform': 'web', 'X-Altune-App-Version': parts.appVersion };
}

export function createHttpEventSender(parts: EventSenderParts): EventSender {
  return {
    async send(event, access) {
      const response = await parts.client.request({
        method: 'POST',
        path: pathOf(event.type, access),
        headers: headersOf(parts, access),
        body: JSON.stringify(event),
        access,
        keepalive: true,
      });
      if (!response.ok) throw await refusalOf(response);
    },
  };
}
