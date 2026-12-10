import type { JsonObject } from '@shared/files';
import type { Loose, WireSchemas } from '@shared/wire';

export type DiscoveryEventType =
  | 'results_shown'
  | 'result_clicked'
  | 'play'
  | 'skip'
  | 'completed'
  | 'library_add'
  | 'wrong_album'
  | 'search_failed'
  | 'search_degraded';

export type EventPayload = JsonObject;

export type EventEnvelope = Loose<
  Pick<WireSchemas['DiscoveryEventRequest'], 'event_id' | 'client_occurred_at'>
>;

export type DiscoveryEvent = EventEnvelope &
  Loose<Pick<WireSchemas['DiscoveryEventRequest'], 'search_id'>> & {
    readonly type: DiscoveryEventType;
    readonly payload?: EventPayload;
  };
