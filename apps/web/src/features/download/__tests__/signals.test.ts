import {
  caseEventOf,
  exactly,
  frameOf,
  namedCases,
} from '@features/download/__tests__/sharedCases';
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

describe('news that is lost: the cases for a frame without its song', () => {
  const shapes = [['name', 'frame', 'expect']];

  it.each(namedCases('signals.json', { key: 'lostCases', shapes }))('%s', (_name, test) => {
    const { isLost } = exactly(test.expect, 'expect', ['isLost']);

    expect(readSignal(frameOf(test.frame, 'frame')).kind === 'eventsLost').toBe(isLost);
  });
});

describe('the attempt a frame names: the shared cases', () => {
  const shapes = [['name', 'attempt', 'expect']];

  it.each(namedCases('signals.json', { key: 'attemptCases', shapes }))(
    'reads %s',
    (_name, test) => {
      const frame = serverFrameOf(acquisitionFailedFrameFactory.build());

      const signal = readSignal({ ...frame, data: { ...frame.data, attempt: test.attempt } });

      expect(signal).toMatchObject({ kind: 'lifecycle', event: { attempt: test.expect } });
    },
  );

  it.each([
    'track_acquisition_started',
    'track_acquisition_completed',
    'track_acquisition_failed',
    'track_replace_failed',
  ])('is read from %s', (event) => {
    const signal = readSignal({ id: '1', event, data: { track_id: 'track-1', attempt: 4 } });

    expect(signal).toMatchObject({ kind: 'lifecycle', event: { attempt: 4 } });
  });
});

describe('what a frame means', () => {
  it.each([
    ['with its detail left out', 'storage_failed: disk full', 'storage_failed'],
    ['as unknown when the server gives none', undefined, 'unknown'],
    ['as unknown when it is not text', false, 'unknown'],
  ])('reads the reason of a failed download %s', (_what, given, reason) => {
    const frame = serverFrameOf(acquisitionFailedFrameFactory.build());

    const signal = readSignal({ ...frame, data: { ...frame.data, reason: given } });

    expect(signal).toEqual({
      kind: 'lifecycle',
      event: { type: 'failed', trackId: 'track-1', reason, attempt: null },
    });
  });
});
