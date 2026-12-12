import type { beginResultsShown } from '@generated/events.generated';
import {
  enumOf,
  optionalId,
  RESULTS_SHOWN_RESULTS_ROW_CONFIDENCE,
} from '@generated/events.generated';

export type ImpressionFields = NonNullable<Parameters<typeof beginResultsShown>[1]>;

export const VISIBLE_FROM = 0.5;

export interface ImpressionHit {
  readonly resultSignature: string | null;
  readonly provider: string | null;
  readonly confidence: string | null;
}

export function isVisible(ratio: number): boolean {
  return ratio >= VISIBLE_FROM;
}

function impressionRows(hits: readonly ImpressionHit[]) {
  return hits.map((hit, position) => ({
    result_signature: hit.resultSignature ?? '',
    position,
    provider: optionalId('provider', hit.provider),
    confidence: enumOf(RESULTS_SHOWN_RESULTS_ROW_CONFIDENCE, hit.confidence),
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

export function impressionFields(hits: readonly ImpressionHit[]): ImpressionFields {
  return { results: impressionRows(hits) };
}
