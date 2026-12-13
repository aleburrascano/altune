import type { AudioUrl } from '@features/playback/core/audioUrls';
import { isUsable, refreshDelayMs } from '@features/playback/core/audioUrls';
import type { AudioUrlsPort, ConnectionWarmer } from '@features/playback/ports/playbackPorts';
import { isAbort } from '@shared/failure';
import { warn } from '@shared/log';

const MAX_URLS_PER_REQUEST = 25;
const MAX_HELD_URLS = 200;
const MIN_REFRESH_MS = 30_000;

export interface ResolvedUrl {
  readonly url: string;
  readonly expiresAt: number;
  readonly version: string;
  readonly prefetched: boolean;
}

function resolvedOf(entry: AudioUrl): Omit<ResolvedUrl, 'prefetched'> {
  return { url: entry.url, expiresAt: entry.expiresAt, version: entry.version };
}

export interface UrlBook {
  take(trackId: string): Promise<ResolvedUrl>;
  warm(trackIds: readonly string[]): void;
  forget(trackId: string): void;
  allowsPrefetch(): boolean;
  clear(): void;
}

export interface UrlBookDeps {
  readonly urls: AudioUrlsPort;
  readonly connection: ConnectionWarmer;
  readonly now: () => number;
  readonly onVersionChange?: (trackId: string, version: string) => void;
}

export function createUrlBook({ urls, connection, now, onVersionChange }: UrlBookDeps): UrlBook {
  const held = new Map<string, AudioUrl>();
  const inflight = new Map<string, Promise<AudioUrl>>();
  let wanted: readonly string[] = [];
  let refreshTimer: ReturnType<typeof setTimeout> | null = null;
  let prefetchEnabled = true;
  let generation = 0;

  function freshEntry(trackId: string): AudioUrl | null {
    const entry = held.get(trackId);
    return entry !== undefined && isUsable(entry.expiresAt, now()) ? entry : null;
  }

  function remember(entry: AudioUrl): void {
    const previous = held.get(entry.trackId);
    held.delete(entry.trackId);
    held.set(entry.trackId, entry);
    for (const [trackId, other] of held) {
      if (held.size <= MAX_HELD_URLS && isUsable(other.expiresAt, now())) break;
      held.delete(trackId);
    }
    connection.warm(entry.url);
    if (previous !== undefined && previous.version !== entry.version) {
      onVersionChange?.(entry.trackId, entry.version);
    }
  }

  function schedule(): void {
    if (refreshTimer !== null) clearTimeout(refreshTimer);
    refreshTimer = null;
    const expiries = wanted
      .map((id) => held.get(id)?.expiresAt)
      .filter((expiresAt) => expiresAt !== undefined);
    const delay = refreshDelayMs(expiries, now());
    if (delay === null) return;
    refreshTimer = setTimeout(
      () => {
        fetchMissing(wanted);
      },
      Math.max(delay, MIN_REFRESH_MS),
    );
  }

  function request(trackIds: readonly string[]): void {
    const owned = generation;
    const batch = urls.resolve(trackIds);
    void batch.then((reply) => {
      if (owned === generation) prefetchEnabled = reply.prefetchEnabled;
    }, noteIgnored);
    for (const trackId of trackIds) {
      const entry = batch.then((reply) => {
        if (owned !== generation) throw new Error('audio urls were cleared before they arrived');
        const match = reply.urls.find((candidate) => candidate.trackId === trackId);
        if (match === undefined) throw new Error(`no audio url for track ${trackId}`);
        remember(match);
        return match;
      });
      inflight.set(trackId, entry);
      entry.then(
        () => settle(trackId, entry),
        () => settle(trackId, entry),
      );
    }
  }

  function settle(trackId: string, entry: Promise<AudioUrl>): void {
    if (inflight.get(trackId) === entry) inflight.delete(trackId);
    schedule();
  }

  function fetchMissing(trackIds: readonly string[]): void {
    const missing = trackIds.filter((id) => freshEntry(id) === null && !inflight.has(id));
    if (missing.length > 0) request(missing.slice(0, MAX_URLS_PER_REQUEST));
  }

  async function take(trackId: string): Promise<ResolvedUrl> {
    const ready = freshEntry(trackId);
    if (ready !== null) return { ...resolvedOf(ready), prefetched: true };
    const started = inflight.get(trackId);
    if (started !== undefined) return { ...resolvedOf(await started), prefetched: true };
    request([trackId]);
    const requested = inflight.get(trackId);
    if (requested === undefined) throw new Error(`no audio url request for track ${trackId}`);
    return { ...resolvedOf(await requested), prefetched: false };
  }

  function warmQuietly(trackIds: readonly string[]): void {
    wanted = trackIds.slice(0, MAX_URLS_PER_REQUEST);
    const before = new Set(inflight.keys());
    fetchMissing(wanted);
    for (const trackId of wanted) {
      const entry = inflight.get(trackId);
      if (entry !== undefined && !before.has(trackId)) entry.catch(noteIgnored);
    }
    schedule();
  }

  function noteIgnored(error: unknown): void {
    if (!isAbort(error)) warn('[playback] could not fetch audio urls ahead of time', error);
  }

  return {
    take,
    warm: warmQuietly,
    forget: (trackId) => {
      held.delete(trackId);
    },
    allowsPrefetch: () => prefetchEnabled,
    clear: () => {
      generation += 1;
      held.clear();
      inflight.clear();
      wanted = [];
      if (refreshTimer !== null) clearTimeout(refreshTimer);
      refreshTimer = null;
    },
  };
}
