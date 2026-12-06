import type { TrackId } from '@shared/catalog';
import type { OfflinePort, ResolvedAudio } from '@features/offline/ports/ports';

export type SeededAudioUrls = Record<string, { url: string; version: string }>;

function seededEntries(urls: SeededAudioUrls, trackIds: readonly TrackId[]): ResolvedAudio[] {
  const resolved: ResolvedAudio[] = [];
  for (const trackId of trackIds) {
    const seeded = Object.hasOwn(urls, trackId) ? urls[trackId] : undefined;
    if (seeded) resolved.push({ trackId, url: seeded.url, version: seeded.version });
  }
  return resolved;
}

interface MemoryOfflinePortOptions {
  urls: SeededAudioUrls;
}

export function createMemoryOfflinePort({ urls }: MemoryOfflinePortOptions): OfflinePort {
  return {
    fetchAudioUrls: (trackIds) => Promise.resolve(seededEntries(urls, trackIds)),
  };
}
