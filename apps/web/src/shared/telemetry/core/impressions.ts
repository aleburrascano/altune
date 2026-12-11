import { buildResultsShown } from '@generated/events.generated';
import type { ClientEvent, Row } from '@shared/telemetry/core/events';

export const VISIBLE_FROM = 0.5;

export interface ImpressionHit {
  readonly resultSignature: string | null;
  readonly provider: string | null;
  readonly confidence: string | null;
}

export function isVisible(ratio: number): boolean {
  return ratio >= VISIBLE_FROM;
}

function impressionRows(hits: readonly ImpressionHit[]): Row[] {
  return hits.map((hit, position) => ({
    result_signature: hit.resultSignature ?? '',
    position,
    provider: hit.provider,
    confidence: hit.confidence,
  }));
}

export interface EmitCheck {
  readonly searchId: string | null;
  readonly emittedFor: string | null;
  readonly resultCount: number;
  readonly visibleCount: number;
}

export function shouldEmitImpression(check: EmitCheck): boolean {
  if (check.searchId === null || check.searchId === '') return false;
  if (check.visibleCount === 0 || check.resultCount === 0) return false;
  return check.emittedFor !== check.searchId;
}

export function impressionEvent(searchId: string, hits: readonly ImpressionHit[]): ClientEvent {
  return buildResultsShown({ results: impressionRows(hits) }, searchId);
}
