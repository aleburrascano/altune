import { useEffect } from 'react';
import { useQuery } from '@tanstack/react-query';
import type { DiscoveryResult } from '@shared/catalog';
import { resolveEntityQuery } from '@features/search/core/resolveEntityQuery';
import { realPhotoUrl } from '@features/search/core/artistPhoto';
import type { DetailPort } from '@features/search/ports/detailPorts';
import { useDetailPort } from '@features/search/view/detail/Provider';

type ResolveTarget = Pick<DiscoveryResult, 'kind' | 'title' | 'subtitle'>;

function warnResolveFailure(port: DetailPort, target: ResolveTarget, error: Error): void {
  port.warn('[detail] source resolution fetch failed', {
    kind: target.kind,
    title: target.title,
    subtitle: target.subtitle ?? null,
    error: error.message,
  });
}

function useLoggedResolveFailure(entity: DiscoveryResult, error: Error | null): void {
  const port = useDetailPort();
  const { kind, title, subtitle } = entity;
  useEffect(() => {
    if (error === null) {
      return;
    }
    warnResolveFailure(port, { kind, title, subtitle }, error);
  }, [port, error, kind, title, subtitle]);
}

const RESOLVE_CANDIDATE_LIMIT = 5;

function useResolveSearch(entity: DiscoveryResult, enabled: boolean) {
  const port = useDetailPort();
  const searchTerm =
    entity.subtitle !== null && entity.subtitle !== ''
      ? `${entity.title} ${entity.subtitle}`
      : entity.title;
  return useQuery({
    ...resolveEntityQuery(entity.kind, searchTerm, RESOLVE_CANDIDATE_LIMIT, port),
    enabled,
  });
}

function sameServerIdentity(entity: DiscoveryResult, other: DiscoveryResult): boolean {
  return entity.identity_key !== undefined && other.identity_key === entity.identity_key;
}

function findMatch(
  entity: DiscoveryResult,
  candidates: readonly DiscoveryResult[],
): DiscoveryResult | null {
  return candidates.find((r) => r.kind === entity.kind && sameServerIdentity(entity, r)) ?? null;
}

function withSourcesFrom(entity: DiscoveryResult, match: DiscoveryResult | null): DiscoveryResult {
  if (match === null || match.sources.length === 0) return entity;
  return {
    ...entity,
    image_url: realPhotoUrl(entity.image_url) ?? realPhotoUrl(match.image_url),
    sources: match.sources,
    extras: { ...match.extras, ...entity.extras },
  };
}

interface Resolution {
  resolved: DiscoveryResult;
  isResolving: boolean;
}

export function useResolveMissingSources(entity: DiscoveryResult): Resolution {
  const needsSources = entity.sources.length === 0;
  const { data: found, isLoading, error } = useResolveSearch(entity, needsSources);
  useLoggedResolveFailure(entity, error);
  if (!needsSources) return { resolved: entity, isResolving: false };
  if (found === undefined || found.length === 0)
    return { resolved: entity, isResolving: isLoading };
  return { resolved: withSourcesFrom(entity, findMatch(entity, found)), isResolving: false };
}
