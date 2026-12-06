import { useEffect, useState } from 'react';
import { apiFailureClassOf } from '@shared/failure';
import { useQuery } from '@tanstack/react-query';
import type { FeaturedArtist, DiscoveryKind, DiscoveryResult } from '@shared/catalog';
import { libraryKeys, STALE } from '@shared/query';
import { useLibraryPort } from '@features/library/view/LibraryProvider';
import { failureLogFields, libraryFailureAlert } from '@features/library/core/errors';
import type { FailureAlert } from '@shared/ui';
import { useDetailHandoffs, type DetailHandoffs, type Navigator } from '@shared/navigation';
import type { LibraryPort } from '@features/library/ports/ports';
import type { FeaturingDetailRoute } from '@features/library/core/libraryRoutes';

const DIGITS = /^[0-9]+$/;

export function parseDeezerIdParam(raw: string | undefined): number | null {
  if (raw === undefined || !DIGITS.test(raw)) return null;
  const id = Number(raw);
  return Number.isSafeInteger(id) ? id : null;
}

export function parseStringParam(raw: string | readonly string[] | undefined): string | null {
  const first = typeof raw === 'object' ? raw[0] : raw;
  return first === undefined || first.length === 0 ? null : first;
}

type DeezerIdParam = {
  readonly [K in keyof Pick<FeaturedArtist, 'deezer_id'>]?: string | undefined;
};

export interface FeaturingParams extends DeezerIdParam {
  name?: string | readonly string[] | undefined;
  mbid?: string | readonly string[] | undefined;
}

export function featuredArtistOf(params: FeaturingParams): FeaturedArtist {
  return {
    name: parseStringParam(params.name) ?? '',
    mbid: parseStringParam(params.mbid),
    deezer_id: parseDeezerIdParam(params.deezer_id),
  };
}

function useLoggedFeaturingQueryFailure(error: Error | null, key: string): void {
  const { warn } = useLibraryPort();
  useEffect(() => {
    if (error === null) {
      return;
    }
    warn('[library] featuring query failed', { key, ...failureLogFields(error) });
  }, [warn, error, key]);
}

export function useTracksFeaturing(input: FeaturedArtist) {
  const port = useLibraryPort();
  const nonFiniteId = input.deezer_id != null && !Number.isFinite(input.deezer_id);
  const fa: FeaturedArtist = nonFiniteId ? { ...input, deezer_id: null } : input;
  const key = fa.mbid ?? (fa.deezer_id != null ? `dz:${fa.deezer_id}` : `name:${fa.name}`);
  const {
    data: featuring,
    error,
    isLoading,
    isError,
    isRefetching,
    refetch,
  } = useQuery({
    queryKey: libraryKeys.featuring(key),
    queryFn: ({ signal }) => port.listTracksFeaturing(fa, signal),
    enabled: fa.name.length > 0 || fa.mbid != null || fa.deezer_id != null,
    staleTime: STALE.minute,
  });

  useLoggedFeaturingQueryFailure(
    error,
    fa.mbid ?? (fa.deezer_id != null ? `dz:${fa.deezer_id}` : 'name'),
  );

  return { data: featuring, error, isLoading, isError, isRefetching, refetch };
}

type DetailPath = FeaturingDetailRoute;

type SetBusy = (busy: boolean) => void;

interface ExploreArtist {
  explore: (artist: string, detailPath: DetailPath) => Promise<void>;
  exploring: boolean;
}

function exploreFailureAlert(artist: string, error: unknown): FailureAlert {
  const lead = `Could not search for ${artist}.`;
  return libraryFailureAlert(
    'library.explore_artist',
    'Search failed',
    lead,
    apiFailureClassOf(error),
  );
}

function reportExploreFailure(port: LibraryPort, artist: string, error: unknown): void {
  port.warn('[library] featuring explore search failed', {
    ...failureLogFields(error),
  });
  port.showFailure(exploreFailureAlert(artist, error));
}

function topMatchQuery(artist: string) {
  return {
    q: artist,
    kinds: ['artist', 'track'] satisfies DiscoveryKind[],
    limit: 1,
    saveHistory: false,
  };
}

async function searchTopMatch(
  port: LibraryPort,
  artist: string,
): Promise<DiscoveryResult | undefined> {
  const res = await port.searchDiscovery(topMatchQuery(artist));
  return res.results[0];
}

interface OpenTopMatch {
  port: LibraryPort;
  artist: string;
  detailPath: DetailPath;
  navigator: Navigator;
  handoffs: DetailHandoffs;
}

async function openTopMatch({
  port,
  artist,
  detailPath,
  navigator,
  handoffs,
}: OpenTopMatch): Promise<void> {
  try {
    const topMatch = await searchTopMatch(port, artist);
    if (topMatch !== undefined) navigator.push(handoffs.href(detailPath, topMatch));
  } catch (error) {
    reportExploreFailure(port, artist, error);
  }
}

async function whileBusy(setBusy: SetBusy, work: () => Promise<void>): Promise<void> {
  setBusy(true);
  try {
    await work();
  } finally {
    setBusy(false);
  }
}

export function useExploreArtist(navigator: Navigator): ExploreArtist {
  const port = useLibraryPort();
  const handoffs = useDetailHandoffs();
  const [exploring, setExploring] = useState(false);
  async function explore(artist: string, detailPath: DetailPath): Promise<void> {
    if (exploring) return;
    await whileBusy(setExploring, () =>
      openTopMatch({ port, artist, detailPath, navigator, handoffs }),
    );
  }
  return { explore, exploring };
}
