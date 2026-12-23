import { caseEventOf, frameOf, namedCases } from '@features/download/__tests__/sharedCases';
import type { ServerFrame } from '@features/download/core/frames';
import { changesLibrary, signalOf as readSignal } from '@features/download/core/signals';
import { fieldsOf } from '@shared/apiClient';
import { serverFrameOf } from '@testing/downloadFakes';
import {
  acquisitionCompletedFrameFactory,
  acquisitionFailedFrameFactory,
  acquisitionProgressFrameFactory,
  acquisitionStartedFrameFactory,
  replaceFailedFrameFactory,
  resyncFrameFactory,
  trackDeletedFrameFactory,
} from '@testing/factories';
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

describe('signalOf: the cases shared with the Swift app', () => {
  it.each(namedCases('signals.json', { shapes: [['name', 'frame', 'expect']] }))(
    '%s',
    (_name, test) => {
      expect(signalOf(frameOf(test.frame, 'frame'))).toEqual(fieldsOf(test.expect, 'expect'));
    },
  );
});

describe('signalOf', () => {
  it('turns a start into a lifecycle start with the title and artist, and a library refresh', () => {
    const signal = signalOf(acquisitionStartedFrameFactory.build());

    expect(signal).toEqual({
      recognised: true,
      lifecycle: {
        type: 'started',
        trackId: 'track-1',
        meta: { title: 'First Light', artist: 'Ada Artist' },
      },
      libraryChanged: true,
    });
  });

  it.each([
    ['download', 'downloading'],
    ['search', 'finding'],
    ['select', 'finding'],
    ['tag', 'finishing'],
    ['store', 'finishing'],
    ['update_track', 'finishing'],
  ])('maps the stage %s to %s without refreshing the library', (stage, phase) => {
    const frame = acquisitionProgressFrameFactory.build();
    const staged = { ...frame, data: { ...frame.data, stage } };

    const signal = signalOf(staged);

    expect(signal.libraryChanged).toBe(false);
    expect(signal.lifecycle).toMatchObject({ type: 'progressed', phase });
  });

  it('ignores a stage it does not know, quietly', () => {
    const frame: ServerFrame = {
      ...acquisitionProgressFrameFactory.build(),
      data: { track_id: 'track-1', stage: 'transcode' },
    };

    expect(signalOf(frame)).toEqual({ recognised: true, lifecycle: null, libraryChanged: false });
  });

  it.each([
    [acquisitionCompletedFrameFactory.build(), 'completed'],
    [acquisitionFailedFrameFactory.build(), 'failed'],
    [replaceFailedFrameFactory.build(), 'replaceFailed'],
    [trackDeletedFrameFactory.build(), 'deleted'],
  ])('maps %o to the %s event', (frame, type) => {
    expect(signalOf(serverFrameOf(frame)).lifecycle).toEqual({ type, trackId: 'track-1' });
  });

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

  it('only refreshes the library on a resync', () => {
    expect(signalOf(serverFrameOf(resyncFrameFactory.build()))).toEqual({
      recognised: true,
      lifecycle: null,
      libraryChanged: true,
    });
  });

  it('ignores an acquisition frame with no track id', () => {
    const frame: ServerFrame = { ...acquisitionStartedFrameFactory.build(), data: { title: 'x' } };

    expect(signalOf(frame)).toEqual({ recognised: true, lifecycle: null, libraryChanged: false });
  });

  it('does not recognise an event type that is new', () => {
    const frame: ServerFrame = {
      id: '9',
      event: 'track_teleported',
      data: { track_id: 'track-1' },
    };

    expect(signalOf(frame).recognised).toBe(false);
  });
});
