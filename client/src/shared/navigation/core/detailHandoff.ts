import type { DiscoveryResult } from '@shared/catalog';
import { randomBase36, systemRandom } from '@shared/id';
import { onSignOut } from '@shared/session';

export interface DetailHandoff {
  readonly result: DiscoveryResult;
  readonly searchId: string | null;
}

export interface DetailHref<P extends string> {
  pathname: P;
  params: { handoff: string };
}

const MAX_HANDOFFS = 100;

const PREFIX_LENGTH = 8;

const SESSION_PREFIX = randomBase36(systemRandom, PREFIX_LENGTH);

const handoffs = new Map<string, DetailHandoff>();
let nextSeq = 0;

function registerDetailHandoff(result: DiscoveryResult, searchId?: string): string {
  nextSeq += 1;
  const id = `${SESSION_PREFIX}-${nextSeq}`;
  handoffs.set(id, { result, searchId: searchId ?? null });
  for (const oldest of handoffs.keys()) {
    if (handoffs.size <= MAX_HANDOFFS) break;
    handoffs.delete(oldest);
  }
  return id;
}

export function detailHref<P extends string>(
  pathname: P,
  result: DiscoveryResult,
  searchId?: string,
): DetailHref<P> {
  return { pathname, params: { handoff: registerDetailHandoff(result, searchId) } };
}

const handoffsByAnyRouteParam: ReadonlyMap<unknown, DetailHandoff> = handoffs;

export function readDetailHandoff(
  id: string | readonly string[] | undefined,
): DetailHandoff | null {
  return handoffsByAnyRouteParam.get(id) ?? null;
}

function clearDetailHandoffs(): void {
  handoffs.clear();
}

onSignOut(clearDetailHandoffs);
