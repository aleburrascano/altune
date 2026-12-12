import { beginResultsShown } from '@generated/events.generated';
import type { Fields } from '@shared/telemetry/__tests__/sharedCases';
import {
  fieldsAt,
  flagAt,
  listAt,
  load,
  namedCases,
  numberAt,
  textAt,
  textOrNullAt,
} from '@shared/telemetry/__tests__/sharedCases';
import type { ImpressionHit } from '@shared/telemetry/core/impressions';
import {
  impressionFields,
  isVisible,
  shouldEmitImpression,
  VISIBLE_FROM,
} from '@shared/telemetry/core/impressions';
import { describe, expect, it } from 'vitest';

function firstProvider(result: Fields): string | null {
  const first = listAt(result, 'sources')[0];
  return first === undefined ? null : textAt(first, 'provider');
}

function hitsOf(row: Fields): ImpressionHit[] {
  return listAt(row, 'results').map((result) => ({
    resultSignature: textOrNullAt(result, 'result_signature'),
    provider: firstProvider(result),
    confidence: textOrNullAt(result, 'confidence'),
  }));
}

describe('what counts as seen: the cases shared with the Swift app', () => {
  it('starts at the shared threshold', () => {
    expect(VISIBLE_FROM).toBe(numberAt(load('impressions.json'), 'visibleFrom'));
  });

  it.each(namedCases('impressions.json', 'visible'))('%s', (_name, row) => {
    expect(isVisible(numberAt(row, 'ratio'))).toBe(flagAt(row, 'expect'));
  });
});

describe('impressionRows: the cases shared with the Swift app', () => {
  it.each(namedCases('impressions.json', 'rows'))('%s', (_name, row) => {
    expect(impressionFields(hitsOf(row)).results).toEqual(row.expect);
  });
});

describe('shouldEmitImpression: the cases shared with the Swift app', () => {
  it.each(namedCases('impressions.json', 'emit'))('%s', (_name, row) => {
    expect(
      shouldEmitImpression({
        searchId: textOrNullAt(row, 'searchId'),
        emittedFor: textOrNullAt(row, 'emittedFor'),
        resultCount: numberAt(row, 'resultCount'),
        visibleCount: numberAt(row, 'visibleCount'),
      }),
    ).toBe(flagAt(row, 'expect'));
  });
});

describe('impressionEvent: the cases shared with the Swift app', () => {
  it.each(namedCases('impressions.json', 'event'))('%s', (_name, row) => {
    const started = beginResultsShown(
      { nowMs: () => 0, newCorrelationId: () => 'journey-1' },
      impressionFields(hitsOf(row)),
      textAt(row, 'searchId'),
    );
    expect(started.event).toMatchObject(fieldsAt(row, 'expect'));
  });
});
