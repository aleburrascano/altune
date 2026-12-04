import type { ApiClient } from '@shared/apiClient/adapters/http';
import type { components, paths } from '@shared/apiClient/core/wire.generated';

type Schemas = components['schemas'];
type QueueStatePath = paths['/v1/playback/queue-state'];
type JsonBody<Content> = Content[keyof Content];

export type QueueStateCurrentTrack = Schemas['CurrentTrackResponse'];
export type QueueSourceWire = Schemas['QueueSourceDTO'];
export type QueueSourceRequestWire = Schemas['QueueSourceRequest'];
export type QueueStateResponse = Omit<
  JsonBody<QueueStatePath['get']['responses']['200']['content']>,
  'source_id' | 'current_track_unavailable'
>;
export type SaveQueueStateRequest = Required<
  Omit<JsonBody<QueueStatePath['put']['requestBody']['content']>, 'source_id'>
>;

export function createPlaybackApi({ apiFetch, apiSend }: Pick<ApiClient, 'apiFetch' | 'apiSend'>) {
  async function getQueueState(): Promise<unknown> {
    return apiFetch('/v1/playback/queue-state');
  }

  async function saveQueueState(body: SaveQueueStateRequest): Promise<void> {
    await apiSend('/v1/playback/queue-state', 'PUT', body);
  }

  return { getQueueState, saveQueueState };
}
