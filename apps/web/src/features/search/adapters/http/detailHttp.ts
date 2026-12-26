import { parseAlbumPage } from '@features/search/adapters/http/albumReader';
import { parseArtistPage } from '@features/search/adapters/http/artistReader';
import { libraryTracks } from '@features/search/adapters/http/libraryHttp';
import { artistUnreleased } from '@features/search/adapters/http/unreleasedHttp';
import type { AlbumPage } from '@features/search/core/albumPage';
import type { HitSource } from '@features/search/core/hit';
import type { DetailPort, WrongAlbumReport } from '@features/search/ports/searchPorts';
import { buildWrongAlbum } from '@generated/events.generated';
import type { components } from '@generated/wire.generated';
import type { ApiClient } from '@shared/apiClient';
import { route } from '@shared/apiClient';
import { ApiError, failureKindOf } from '@shared/failure';
import { wrongAlbumPayload } from '@shared/telemetry';

type Schemas = components['schemas'];

function noSuchAlbum(error: unknown): boolean {
  if (!(error instanceof ApiError)) return false;
  const kind = failureKindOf(error);
  return kind === 'not-found' || kind === 'rejected';
}

async function albumPage(
  client: ApiClient,
  source: HitSource,
  signal?: AbortSignal,
): Promise<AlbumPage | null> {
  try {
    const body = await client.get(
      route('/v1/search/albums/{album}', { album: source.externalId }),
      {},
      signal,
    );
    return parseAlbumPage(body);
  } catch (error) {
    if (noSuchAlbum(error)) return null;
    throw error;
  }
}

export interface EventClock {
  readonly now: () => number;
}

function wrongAlbumBody(
  report: WrongAlbumReport,
  clock: EventClock,
): Schemas['DiscoveryEventRequest'] {
  return {
    ...buildWrongAlbum(wrongAlbumPayload(report), report.searchId ?? undefined),
    event_id: report.eventId,
    client_occurred_at: new Date(clock.now()).toISOString(),
  };
}

export function createHttpDetailPort(client: ApiClient, clock: EventClock): DetailPort {
  return {
    reportWrongAlbum: async (report) => {
      await client.send('POST', route('/v1/search/events'), wrongAlbumBody(report, clock));
    },
    artistPage: async (source, signal) =>
      parseArtistPage(
        await client.get(
          route('/v1/search/artists/{channel}', { channel: source.externalId }),
          {},
          signal,
        ),
      ),
    albumPage: (source, signal) => albumPage(client, source, signal),
    artistUnreleased: (source, q, limit, signal) =>
      artistUnreleased(client, { source, q, limit }, signal),
    libraryTracks: (filter, signal) => libraryTracks(client, filter, signal),
  };
}
