import { createContext, use, type ReactNode } from 'react';

import type { TrackCache } from '@shared/events/shell/trackCachePatch';

const TrackCacheContext = createContext<TrackCache | null>(null);

interface TrackCacheProviderProps {
  trackCache: TrackCache;
  children: ReactNode;
}

export function TrackCacheProvider({ trackCache, children }: TrackCacheProviderProps) {
  return <TrackCacheContext.Provider value={trackCache}>{children}</TrackCacheContext.Provider>;
}

export function useTrackCache(): TrackCache {
  const trackCache = use(TrackCacheContext);
  if (trackCache === null) {
    throw new Error('useTrackCache needs a TrackCacheProvider above it');
  }
  return trackCache;
}
