import type { DiscoveryResult } from '@shared/catalog';
import { randomBase36, systemRandom } from '@shared/id';

export interface DetailHandoff {
  readonly result: DiscoveryResult;
  readonly searchId: string | null;
}

export interface DetailHref<P extends string> {
  pathname: P;
  params: { handoff: string };
}

export interface DetailHandoffs {
  href<P extends string>(pathname: P, tapped: DiscoveryResult, searchId?: string): DetailHref<P>;
  read(id: string | readonly string[] | undefined): DetailHandoff | null;
}

interface DetailHandoffsDeps {
  onSignOut: (cleanup: () => void) => unknown;
}

const TAPPED_FIELD = 'result';

function handoffOf(tapped: DiscoveryResult, searchId: string | null): DetailHandoff {
  return { [TAPPED_FIELD]: tapped, searchId };
}

const MAX_HANDOFFS = 100;

const PREFIX_LENGTH = 8;

export function createDetailHandoffs({ onSignOut }: DetailHandoffsDeps): DetailHandoffs {
  const prefix = randomBase36(systemRandom, PREFIX_LENGTH);
  const handoffs = new Map<string, DetailHandoff>();
  const byAnyRouteParam: ReadonlyMap<unknown, DetailHandoff> = handoffs;
  let nextSeq = 0;

  onSignOut(() => {
    handoffs.clear();
  });

  function register(tapped: DiscoveryResult, searchId?: string): string {
    nextSeq += 1;
    const id = `${prefix}-${nextSeq}`;
    handoffs.set(id, handoffOf(tapped, searchId ?? null));
    for (const oldest of handoffs.keys()) {
      if (handoffs.size <= MAX_HANDOFFS) break;
      handoffs.delete(oldest);
    }
    return id;
  }

  return {
    href: (pathname, tapped, searchId) => ({
      pathname,
      params: { handoff: register(tapped, searchId) },
    }),
    read: (id) => byAnyRouteParam.get(id) ?? null,
  };
}
