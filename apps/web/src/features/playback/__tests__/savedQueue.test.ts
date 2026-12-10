import { describe, expect, it } from 'vitest';
import { fieldsOf, flagOf, listOf, numberOf, oneOf, textOf, textOrNull } from '@shared/apiClient';
import { libraryQueueTrack } from '@features/playback/core/track';
import type { QueueTrack } from '@features/playback/core/track';
import { queueToSave, restoredQueue } from '@features/playback/core/savedQueue';
import type { QueueState, RepeatMode } from '@features/playback/core/queue';
import type { SavedQueue } from '@features/playback/ports/playbackPorts';
import { namedPlaybackRows } from '@features/playback/__tests__/sharedCases';
import type { CaseRow } from '@features/playback/__tests__/sharedCases';

const REPEAT_MODES: readonly RepeatMode[] = ['off', 'all', 'one'];
const FILE = 'saved-queue.json';
const MAX_SAVED_IDS = 10_000;

function keysOf(value: unknown, at: string): string[] {
  return listOf(value, at, textOf);
}

function stateOf(value: unknown, at: string): QueueState {
  const fields = fieldsOf(value, at);
  return {
    order: keysOf(fields['order'], `${at}.order`),
    natural: keysOf(fields['natural'], `${at}.natural`),
    current: numberOf(fields['current'], `${at}.current`),
    repeat: oneOf(fields['repeat'], REPEAT_MODES, 'off'),
    shuffled: flagOf(fields['shuffled'], `${at}.shuffled`),
  };
}

function entriesOf(value: unknown): Map<string, QueueTrack> {
  const entries = new Map<string, QueueTrack>();
  for (const [key, id] of Object.entries(fieldsOf(value, 'entries'))) {
    const trackId = textOrNull(id, `entries.${key}`);
    entries.set(
      key,
      trackId === null
        ? { ...libraryQueueTrack(trackFor(key)), key, trackId: null }
        : libraryQueueTrack(trackFor(trackId)),
    );
  }
  return entries;
}

function trackFor(trackId: string) {
  return { trackId, title: trackId, artist: null, artworkUrl: null, durationSeconds: null };
}

function savedOf(value: unknown): SavedQueue {
  const fields = fieldsOf(value, 'saved');
  return {
    trackIds: keysOf(fields['trackIds'], 'trackIds'),
    naturalOrder: keysOf(fields['naturalOrder'], 'naturalOrder'),
    currentIndex: numberOf(fields['currentIndex'], 'currentIndex'),
    positionMs: numberOf(fields['positionMs'], 'positionMs'),
    shuffled: flagOf(fields['shuffled'], 'shuffled'),
    repeat: oneOf(fields['repeat'], REPEAT_MODES, 'off'),
    source: null,
    currentTrack: null,
  };
}

function savedExpectation(value: unknown) {
  if (value === null) return null;
  const fields = fieldsOf(value, 'expect');
  return {
    trackIds: keysOf(fields['trackIds'], 'trackIds'),
    naturalOrder: keysOf(fields['naturalOrder'], 'naturalOrder'),
    currentIndex: numberOf(fields['currentIndex'], 'currentIndex'),
    positionMs: numberOf(fields['positionMs'], 'positionMs'),
    shuffled: flagOf(fields['shuffled'], 'shuffled'),
    repeat: oneOf(fields['repeat'], REPEAT_MODES, 'off'),
    source: null,
  };
}

function restoredExpectation(value: unknown) {
  if (value === null) return null;
  const fields = fieldsOf(value, 'expect');
  return {
    state: stateOf(fields['state'], 'expect.state'),
    positionMs: numberOf(fields['positionMs'], 'expect.positionMs'),
  };
}

function rows(key: string): (readonly [string, CaseRow])[] {
  return namedPlaybackRows(FILE, key);
}

describe('the shared saved queue cases', () => {
  it.each(rows('toSave'))('saves: %s', (_name, row) => {
    const saved = queueToSave(
      stateOf(row['state'], 'state'),
      entriesOf(row['entries']),
      numberOf(row['positionMs'], 'positionMs'),
      null,
    );

    expect(saved).toEqual(savedExpectation(row['expect']));
  });

  it.each(rows('restored'))('restores: %s', (_name, row) => {
    const restored = restoredQueue(
      savedOf(row['saved']),
      new Set(keysOf(row['available'], 'available')),
    );

    expect(restored).toEqual(restoredExpectation(row['expect']));
  });
});

describe('the saved queue limit', () => {
  function queueOf(count: number) {
    const keys = Array.from({ length: count }, (_, at) => `t${String(at)}`);
    const entries = new Map(keys.map((key) => [key, libraryQueueTrack(trackFor(key))] as const));
    const state: QueueState = {
      order: keys,
      natural: keys,
      current: 0,
      repeat: 'off',
      shuffled: false,
    };
    return queueToSave(state, entries, 0, null);
  }

  it('saves a queue of exactly the most the server holds', () => {
    expect(queueOf(MAX_SAVED_IDS)?.trackIds).toHaveLength(MAX_SAVED_IDS);
  });

  it('saves nothing for one more', () => {
    expect(queueOf(MAX_SAVED_IDS + 1)).toBeNull();
  });
});
