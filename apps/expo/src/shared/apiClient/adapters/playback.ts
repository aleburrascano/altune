import type { ApiClient } from '@shared/apiClient/adapters/http';
import type { WirePaths, WireSchemas as Schemas } from '@shared/wire';

type QueueStatePath = WirePaths['/v1/playback/queue-state'];
type JsonBody<Content> = Content[keyof Content];

export type QueueStateCurrentTrack = Schemas['CurrentTrackResponse'];
export type QueueSourceWire = Schemas['QueueSourceDTO'];
export type QueueSourceRequestWire = Schemas['QueueSourceRequest'];
export type QueueStateResponse = Omit<
  JsonBody<QueueStatePath['get']['responses']['200']['content']>,
  'source_id' | 'current_track_unavailable'
>;
type SaveQueueBody = JsonBody<QueueStatePath['put']['requestBody']['content']>;
export type SaveQueueStateRequest = Required<Omit<SaveQueueBody, 'source_id' | 'source'>> &
  Pick<SaveQueueBody, 'source'>;

export function createPlaybackApi({ apiFetch, apiSend }: Pick<ApiClient, 'apiFetch' | 'apiSend'>) {
  async function getQueueState(): Promise<unknown> {
    return apiFetch('/v1/playback/queue-state');
  }

  async function saveQueueState(body: SaveQueueStateRequest): Promise<void> {
    await apiSend('/v1/playback/queue-state', 'PUT', body);
  }

  return { getQueueState, saveQueueState };
}
