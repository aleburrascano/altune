import type { DownloadsService } from '@features/download';
import type { Player } from '@features/playback';
import type { SearchPorts, VisibilityWatch, WatchVisibility } from '@features/search';
import {
  createHttpDetailPort,
  createHttpFavoritesPort,
  createHttpLibraryPort,
  createHttpSearchPort,
} from '@features/search';
import type { ApiClient } from '@shared/apiClient';
import { wallNow } from '@shared/timing';
import { createRetryPort } from '@/web/wiring/downloadPorts';
import { createSearchPlayback } from '@/web/wiring/playbackPorts';

const UNWATCHED: VisibilityWatch = {
  observe: () => undefined,
  disconnect: () => undefined,
};

function watchIntersection(
  onChange: Parameters<WatchVisibility>[0],
  visibleFrom: number,
): VisibilityWatch {
  if (typeof IntersectionObserver === 'undefined') return UNWATCHED;
  return new IntersectionObserver(
    (entries) => {
      onChange(entries);
    },
    { threshold: [visibleFrom] },
  );
}

export function createSearchPorts(
  client: ApiClient,
  player: Player,
  downloads: DownloadsService,
): SearchPorts {
  return {
    search: createHttpSearchPort(client),
    detail: createHttpDetailPort(client, { now: wallNow }),
    favorites: createHttpFavoritesPort(client),
    library: createHttpLibraryPort(client),
    downloads: createRetryPort(downloads),
    playback: createSearchPlayback(player),
    newEventId: () => crypto.randomUUID(),
    watchVisibility: watchIntersection,
  };
}
