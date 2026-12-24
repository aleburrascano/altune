import { namedCases } from '@features/download/__tests__/sharedCases';
import { errorReasonOf, eventReasonOf } from '@features/download/core/errorReason';
import { errorText } from '@features/download/core/shownDownloads';
import { describe, expect, it } from 'vitest';

describe('why a download failed: the cases shared with the Swift app', () => {
  const shapes = [['name', 'sent', 'reason', 'words']];

  it.each(namedCases('error-reason.json', { shapes }))('%s', (_name, test) => {
    const reason = errorReasonOf(test.sent);

    expect(reason).toBe(test.reason);
    expect(errorText({ kind: 'download', reason, refusal: null })).toBe(test.words);
  });
});

describe('the failure reason a usage event carries', () => {
  it.each([
    ['no_match_found', 'no_source'],
    ['no_confident_match: all 3 candidates rejected', 'rejected_all_candidates'],
    ['source_unavailable: ytmusic: 503', 'source_blocked'],
    ['storage_failed', 'store_error'],
    ['download_failed', 'other'],
    ['acquisition_cancelled', 'other'],
    ['acquisition_failed', 'other'],
    ['acquisition_refused', 'other'],
    ['a_code_from_next_year', 'other'],
    [null, 'other'],
  ])('turns the server reason %s into %s', (reason, expected) => {
    expect(eventReasonOf(errorReasonOf(reason))).toBe(expected);
  });
});
