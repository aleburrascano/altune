import type { DiscoveryResult } from '@shared/catalog';
import type { JsonObject } from '@shared/files';

export function buildImpressionRows(results: readonly DiscoveryResult[]): JsonObject[] {
  return results.map((r, position) => ({
    result_signature: r.result_signature ?? '',
    position,
    provider: r.sources[0]?.provider ?? null,
    confidence: r.confidence,
  }));
}
