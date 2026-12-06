import type { DetailHandoffs, DetailHref } from '@shared/navigation';
import type { DiscoveryResult } from '@shared/catalog';

export function stashHandoffForDetail(
  handoffs: DetailHandoffs,
  picked: DiscoveryResult,
  searchId?: string,
): DetailHref<'/discover/detail'> {
  return handoffs.href('/discover/detail', picked, searchId);
}
