import { testQueue as useQueueStore } from '@testing/fakes/playback/testQueue';
import { trackKey, type PlaybackTrack } from '@shared/catalog';
import { orderedQueueTracks } from '@features/playback/core/queueTypes';
import { loadNativeQueue } from '@features/playback/adapters/native/loadNativeTrack';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { createTestSession } from '@features/playback/__tests__/fakes';
import { previewTrackList } from '@features/playback/__tests__/fixtures';

const NON_ZERO_TARGET = 4;
const ARBITRARY_REPORTED_INDEX = 3;
const QUEUE_SIZE = 10;
const BURST_SKIPS = 6;
const FIRST_LOAD_TARGET = 5;
const SECOND_LOAD_TARGET = 8;
const BACK_SKIPS = 3;
const RESTING_INDEX = SECOND_LOAD_TARGET - BACK_SKIPS;

let session: NativeSession;

beforeEach(() => {
  session = createTestSession();
});

function beginNativeLoad(targetIndex: number): number {
  return session.syncGuard.beginNativeLoad(targetIndex);
}

function endNativeLoad(generation?: number): void {
  session.syncGuard.endNativeLoad(generation);
}

function shouldApplyActiveIndex(index: number): boolean {
  return session.syncGuard.shouldApplyActiveIndex(index);
}

describe('shouldApplyActiveIndex — with no native load in flight', () => {
  it('applies whatever index the native player reports', () => {
    expect(shouldApplyActiveIndex(0)).toBe(true);
    expect(shouldApplyActiveIndex(ARBITRARY_REPORTED_INDEX)).toBe(true);
  });
});

describe('shouldApplyActiveIndex — while a load targeting a non-zero index is in flight', () => {
  it('ignores the priming index-0 event the native add fires first', () => {
    beginNativeLoad(NON_ZERO_TARGET);

    expect(shouldApplyActiveIndex(0)).toBe(false);
  });

  it('keeps ignoring repeated priming index-0 events until the real one arrives', () => {
    beginNativeLoad(NON_ZERO_TARGET);

    expect(shouldApplyActiveIndex(0)).toBe(false);
    expect(shouldApplyActiveIndex(0)).toBe(false);
  });

  it('applies the real target index and then clears the guard', () => {
    beginNativeLoad(NON_ZERO_TARGET);

    expect(shouldApplyActiveIndex(NON_ZERO_TARGET)).toBe(true);
    expect(shouldApplyActiveIndex(0)).toBe(true);
  });
});

describe('shouldApplyActiveIndex — while a load targeting index 0 is in flight', () => {
  it('applies the index-0 event because priming to the first track is the real target', () => {
    beginNativeLoad(0);

    expect(shouldApplyActiveIndex(0)).toBe(true);
  });
});

describe('endNativeLoad — cancelling an in-flight load', () => {
  it('releases the guard so a subsequent index-0 event applies', () => {
    beginNativeLoad(NON_ZERO_TARGET);
    endNativeLoad();

    expect(shouldApplyActiveIndex(0)).toBe(true);
  });
});

describe('the sync guard under rapid skips and overlapping loads', () => {
  function fireActiveTrackChanged(index: number, key: string | undefined): void {
    if (!shouldApplyActiveIndex(index)) return;
    useQueueStore.getState().syncCurrentIndex(index, key);
  }

  function nativePlayer(tracks: readonly PlaybackTrack[]) {
    const ordered = orderedQueueTracks({
      tracks,
      playOrder: tracks.map((_, i) => i),
    });
    let index = 0;
    return {
      get index() {
        return index;
      },
      seekTo(next: number) {
        index = next;
        fireActiveTrackChanged(index, trackKey(ordered[index]!));
      },
      skipNext() {
        if (index < ordered.length - 1) this.seekTo(index + 1);
      },
      skipPrevious() {
        if (index > 0) this.seekTo(index - 1);
      },
    };
  }

  beforeEach(() => {
    useQueueStore.getState().clearQueue();
  });

  describe('rapid skip burst — store cursor stays glued to the native active track', () => {
    it('tracks every native skip in a fast burst and ends in sync', async () => {
      const tracks = previewTrackList(QUEUE_SIZE);
      useQueueStore.getState().loadQueue(tracks, 0, null);
      await loadNativeQueue(session, tracks, 0, { autoplay: false });

      const native = nativePlayer(tracks);
      for (let i = 0; i < BURST_SKIPS; i++) native.skipNext();

      expect(native.index).toBe(BURST_SKIPS);
      expect(useQueueStore.getState().currentIndex).toBe(BURST_SKIPS);
      expect(useQueueStore.getState().currentTrack()).toBe(tracks[BURST_SKIPS]);
    });
  });

  describe('a load whose target event is lost to a skip burst — no wedge', () => {
    it('still applies a later skip-to-top index-0 event instead of suppressing it', async () => {
      const tracks = previewTrackList(QUEUE_SIZE);
      const startIndex = 5;
      useQueueStore.getState().loadQueue(tracks, startIndex, null);

      await loadNativeQueue(session, tracks, startIndex, { autoplay: false });

      fireActiveTrackChanged(0, trackKey(tracks[0]!));

      expect(useQueueStore.getState().currentIndex).toBe(0);
      expect(useQueueStore.getState().currentTrack()).toBe(tracks[0]);
    });
  });

  describe('overlapping loads — each keeps its own suppression', () => {
    it('suppresses priming index-0 until every in-flight load has released', () => {
      useQueueStore.getState().loadQueue(previewTrackList(QUEUE_SIZE), 0, null);

      const first = beginNativeLoad(FIRST_LOAD_TARGET);
      const second = beginNativeLoad(SECOND_LOAD_TARGET);

      expect(shouldApplyActiveIndex(0)).toBe(false);

      endNativeLoad(first);
      expect(shouldApplyActiveIndex(0)).toBe(false);

      endNativeLoad(second);
      expect(shouldApplyActiveIndex(0)).toBe(true);
    });

    it('reconciles the store to the native resting track after overlapping loads settle', () => {
      const tracks = previewTrackList(QUEUE_SIZE);
      useQueueStore.getState().loadQueue(tracks, 0, null);

      const first = beginNativeLoad(FIRST_LOAD_TARGET);
      const second = beginNativeLoad(SECOND_LOAD_TARGET);
      endNativeLoad(first);
      endNativeLoad(second);

      const native = nativePlayer(tracks);
      native.seekTo(SECOND_LOAD_TARGET);
      for (let i = 0; i < BACK_SKIPS; i++) native.skipPrevious();

      expect(native.index).toBe(RESTING_INDEX);
      expect(useQueueStore.getState().currentIndex).toBe(RESTING_INDEX);
    });
  });
});
