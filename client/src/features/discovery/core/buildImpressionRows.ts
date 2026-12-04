import type { DiscoveryResult } from '@shared/catalog';
import type { JsonObject } from '@shared/files';

interface ImpressionRow extends JsonObject {
  result_signature: string;
  position: number;
  provider: string | null;
  confidence: string;
}

export function buildImpressionRows(results: readonly DiscoveryResult[]): ImpressionRow[] {
  return results.map((r, position) => ({
    result_signature: r.result_signature ?? '',
    position,
    provider: r.sources[0]?.provider ?? null,
    confidence: r.confidence,
  }));
}
