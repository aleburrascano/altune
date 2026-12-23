import { caseEventOf, frameOf, namedCases } from '@features/download/__tests__/sharedCases';
import type { ServerFrame } from '@features/download/core/frames';
import { changesLibrary, signalOf as readSignal } from '@features/download/core/signals';
import { fieldsOf } from '@shared/apiClient';
import { serverFrameOf } from '@testing/downloadFakes';
import { acquisitionFailedFrameFactory } from '@testing/factories';
import { describe, expect, it } from 'vitest';

function signalOf(frame: ServerFrame) {
  const signal = readSignal(frame);
  const event = signal.kind === 'lifecycle' ? signal.event : null;
  const { kind } = signal;
  return {
    recognised: kind !== 'unknown',
    lifecycle: event === null ? null : caseEventOf(event),
    libraryChanged:
      kind === 'library' || kind === 'eventsLost' || (event !== null && changesLibrary(event)),
  };
}

describe('what a frame means: the cases shared with the Swift app', () => {
  it.each(namedCases('signals.json', { shapes: [['name', 'frame', 'expect']] }))(
    '%s',
    (_name, test) => {
      expect(signalOf(frameOf(test.frame, 'frame'))).toEqual(fieldsOf(test.expect, 'expect'));
    },
  );
});

describe('what a frame means', () => {
  it.each([
    ['with its detail left out', { reason: 'storage_failed: disk full' }, 'storage_failed'],
    ['as unknown when the server gives none', {}, 'unknown'],
    ['as unknown when it is not text', { reason: 7 }, 'unknown'],
  ])('reads the reason of a failed download %s', (_what, given, reason) => {
    const { id, event } = serverFrameOf(acquisitionFailedFrameFactory.build());

    const signal = readSignal({ id, event, data: { track_id: 'track-1', ...given } });

    expect(signal).toEqual({
      kind: 'lifecycle',
      event: { type: 'failed', trackId: 'track-1', reason },
    });
  });
});
