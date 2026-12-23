import { eventReasonOf, failureNoteOf, failureText } from '@features/download/core/failureReason';
import { serverFrameOf } from '@testing/downloadFakes';
import {
  acquisitionCompletedFrameFactory,
  acquisitionFailedFrameFactory,
  replaceFailedFrameFactory,
} from '@testing/factories';
import { describe, expect, it } from 'vitest';

describe('why a download failed, in words', () => {
  it.each([
    ['no_match_found', "Couldn't find this song. Try another version of it."],
    ['no_confident_match', "Couldn't find this song. Try another version of it."],
    ['source_unavailable', "Couldn't reach the music source. Try again."],
    ['download_failed', 'The download failed. Try again.'],
    ['storage_failed', "Couldn't save this song. Try again."],
    ['acquisition_cancelled', 'The download was cancelled. Try again to get it.'],
    ['acquisition_failed', "Couldn't get this song. Try again."],
    ['acquisition_refused', 'Too busy to get this song. Try again.'],
    ['a_code_from_next_year', "Couldn't get this song. Try again."],
    ['', "Couldn't get this song. Try again."],
  ])('words the reason "%s" as "%s", with or without a detail after it', (code, words) => {
    expect(failureText({ kind: 'download', reason: code, refusal: null })).toBe(words);
    expect(failureText({ kind: 'download', reason: `${code}: ytdlp: exit 1`, refusal: null })).toBe(
      words,
    );
  });
});

describe('the reason a frame carries', () => {
  it.each([
    ['a failed download', acquisitionFailedFrameFactory.build(), 'no_match_found'],
    ['a failed replace', replaceFailedFrameFactory.build(), 'storage_failed'],
  ])('is read from %s', (_what, frame, reason) => {
    expect(failureNoteOf(serverFrameOf(frame))).toEqual({ trackId: 'track-1', reason });
  });

  it('is empty when the server gives none, so the row still says it failed', () => {
    const frame = serverFrameOf(acquisitionFailedFrameFactory.build());

    expect(failureNoteOf({ ...frame, data: { track_id: 'track-1' } })).toEqual({
      trackId: 'track-1',
      reason: '',
    });
  });

  it.each([
    ['another event', serverFrameOf(acquisitionCompletedFrameFactory.build())],
    [
      'a failure of no named track',
      { ...serverFrameOf(acquisitionFailedFrameFactory.build()), data: { reason: 'x' } },
    ],
  ])('is not read from %s', (_what, frame) => {
    expect(failureNoteOf(frame)).toBeNull();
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
    expect(eventReasonOf(reason)).toBe(expected);
  });
});
