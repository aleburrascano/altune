import type { DiscoveryResult } from '@shared/catalog';
import type { DetailHandoff } from '@shared/navigation';
import { detailHref, readDetailHandoff } from '@testing/test/services';

export function handoffFor(
  result: DiscoveryResult,
  route: '/discover/detail' | '/library/detail' | '/discover/unreleased' = '/discover/detail',
  searchId?: string,
): DetailHandoff {
  const handoff = readDetailHandoff(detailHref(route, result, searchId).params.handoff);
  if (handoff === null) throw new Error('the handoff just stored was not found');
  return handoff;
}
