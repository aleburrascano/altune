import { skipToken, useQuery } from '@tanstack/react-query';

import { isAbort } from '@shared/failure';
import type { DiscoveryResult, DiscoverySource } from '@shared/catalog';
import { sourceIdList } from '@shared/catalog';
import { detailKeys, STALE } from '@shared/query';

import type { ArtistContentOptions, ArtistContentResponse } from '@features/search/core/content';
import {
  contentFailure,
  DETAIL_LIST_CAP,
  hasDegradedStatus,
  type ContentFailure,
} from '@features/search/core/contentStatus';
import { recordContentFetchOutcome } from '@features/search/core/fetchHealth';
import type { DetailPort } from '@features/search/ports/detailPorts';
import { useDetailPort } from '@features/search/view/detail/Provider';
import { useContentFetchRetry } from '@features/search/view/useContentFetchRetry';

interface ContentFetchContext {
  provider: string;
  externalId: string;
  knownIds: readonly DiscoverySource[];
}

interface ContentReport {
  port: DetailPort;
  content: ArtistContentResponse;
  ctx: ContentFetchContext;
}

const NO_ITEMS: readonly DiscoveryResult[] = [];

type ContentSide = 'top_tracks' | 'albums';

function warnIfDegraded({ port, content, ctx }: ContentReport, side: ContentSide): void {
  const { status } = content[side];
  if (status === 'ok') return;
  port.warn(`[detail] artist ${side} fetch degraded`, { ...logContext(ctx), status });
}

function logContentStatuses(report: ContentReport): void {
  warnIfDegraded(report, 'top_tracks');
  warnIfDegraded(report, 'albums');
}

function logContext({ provider, externalId }: ContentFetchContext) {
  return { provider, externalId };
}

function isFullyServed(content: ArtistContentResponse): boolean {
  return !hasDegradedStatus(content.top_tracks) && !hasDegradedStatus(content.albums);
}

interface UseArtistContentParams {
  sources: readonly DiscoverySource[];
  enabled?: boolean;
}

interface UseArtistContentReturn {
  topTracks: readonly DiscoveryResult[];
  albums: readonly DiscoveryResult[];
  isLoading: boolean;
  isErrorAlbums: boolean;
  tracksFailure: ContentFailure | null;
  albumsFailure: ContentFailure | null;
  refetch: () => void;
}

const TOP_TRACKS_LIMIT = 5;

function reportContentFailure(port: DetailPort, error: unknown, ctx: ContentFetchContext): void {
  if (isAbort(error)) return;
  recordContentFetchOutcome(port.health, 'artist_content', 'failed');
  port.warn('[detail] artist content fetch failed', {
    ...logContext(ctx),
    error: error instanceof Error ? error.message : String(error),
  });
}

function contentParams(ctx: ContentFetchContext): ArtistContentOptions {
  return {
    tracksLimit: TOP_TRACKS_LIMIT,
    albumsLimit: DETAIL_LIST_CAP,
    knownIds: ctx.knownIds,
  };
}

function recordContent(report: ContentReport): void {
  logContentStatuses(report);
  const outcome = isFullyServed(report.content) ? 'ok' : 'failed';
  recordContentFetchOutcome(report.port.health, 'artist_content', outcome);
}

async function fetchContent(port: DetailPort, ctx: ContentFetchContext, signal: AbortSignal) {
  const params = contentParams(ctx);
  const content = await port.getArtistContent(ctx.provider, ctx.externalId, params, signal);
  recordContent({ port, content, ctx });
  return content;
}

function contentContext(
  seed: DiscoverySource,
  sources: readonly DiscoverySource[],
): ContentFetchContext {
  return {
    provider: seed.provider,
    externalId: seed.external_id,
    knownIds: sources,
  };
}

async function fetchReporting(port: DetailPort, ctx: ContentFetchContext, signal: AbortSignal) {
  try {
    return await fetchContent(port, ctx, signal);
  } catch (error) {
    reportContentFailure(port, error, ctx);
    throw error;
  }
}

function loadArtistContent(
  port: DetailPort,
  sources: readonly [DiscoverySource, ...DiscoverySource[]],
  signal: AbortSignal,
) {
  return fetchReporting(port, contentContext(sources[0], sources), signal);
}

export function useArtistContent({
  sources,
  enabled = true,
}: UseArtistContentParams): UseArtistContentReturn {
  const source = sources[0] ?? null;
  const port = useDetailPort();
  const retry = useContentFetchRetry();

  const {
    data: content,
    isLoading,
    isError,
    error,
    refetch,
  } = useQuery({
    queryKey: detailKeys.artistContent(
      source?.provider ?? '',
      source?.external_id ?? '',
      sourceIdList(sources),
    ),
    queryFn:
      source === null
        ? skipToken
        : ({ signal }) => loadArtistContent(port, [source, ...sources.slice(1)], signal),
    enabled,
    staleTime: STALE.halfHour,
    retry,
  });

  const tracksFailure = contentFailure(isError, error, content?.top_tracks);
  const albumsFailure = contentFailure(isError, error, content?.albums);

  return {
    topTracks: content?.top_tracks.status === 'ok' ? content.top_tracks.items : NO_ITEMS,
    albums: content?.albums.status === 'ok' ? content.albums.items : NO_ITEMS,
    isLoading,
    isErrorAlbums: albumsFailure !== null,
    tracksFailure,
    albumsFailure,
    refetch: () => void refetch(),
  };
}
