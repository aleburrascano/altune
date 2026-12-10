import { act } from '@testing-library/react-native';
import fc from 'fast-check';

import {
  aggregatePhase,
  type DownloadEntry,
  type DownloadPhase,
} from '@features/download/core/downloadStore';
import { useActiveDownloadItems } from '@features/download/view/useAcquisitionState';
import { freshAcquisition, renderWithAcquisition } from '@features/download/__tests__/fakes';
import { asTrackId } from '@shared/catalog';
import { runSignOutCleanups } from '@testing/test/services';

const acquisition = freshAcquisition();
const useDownloadStore = acquisition.downloads;

const FINISHING_DWELL_MS = 500;
const DONE_HOLD_MS = 1_200;
const FAILED_HOLD_MS = 4_000;
const SHORT_WAIT_MS = 100;
const HOLDS_ELAPSED = 3;

function entry(trackId: string, phase: DownloadPhase): DownloadEntry {
  return { trackId: asTrackId(trackId), phase, title: null, artist: null, artworkUrl: null };
}

function seedPhase(rawTrackId: string, target: DownloadPhase): void {
  const trackId = asTrackId(rawTrackId);
  useDownloadStore.getState().start(trackId);
  if (target === 'finding') return;
  useDownloadStore.getState().progress(trackId, 'downloading');
  if (target === 'downloading') return;
  useDownloadStore.getState().progress(trackId, 'finishing');
  if (target === 'finishing') return;
  useDownloadStore.getState().progress(trackId, target);
}

beforeEach(() => {
  jest.useFakeTimers();
  useDownloadStore.getState().reset();
});

afterEach(() => {
  useDownloadStore.getState().reset();
  jest.useRealTimers();
});

describe('sign-out', () => {
  it('drops the entries the previous account left in flight', () => {
    seedPhase('t1', 'downloading');
    seedPhase('t2', 'finding');

    runSignOutCleanups();

    expect(useDownloadStore.getState().entries).toEqual({});
  });
});

describe('progress', () => {
  it.each<[DownloadPhase, DownloadPhase, boolean]>([
    ['finding', 'downloading', true],
    ['finding', 'finishing', true],
    ['downloading', 'finding', false],
    ['finishing', 'downloading', false],
    ['finishing', 'done', true],
    ['done', 'failed', false],
    ['failed', 'done', false],
  ])('from %s, a %s event is accepted: %s', (from, to, accepted) => {
    seedPhase('t1', from);

    useDownloadStore.getState().progress(asTrackId('t1'), to);

    expect(useDownloadStore.getState().entries['t1']?.phase).toBe(accepted ? to : from);
  });

  it('rejects a done event that arrives after the track already failed (both share rank 3)', () => {
    seedPhase('t1', 'failed');

    useDownloadStore.getState().progress(asTrackId('t1'), 'done');

    expect(useDownloadStore.getState().entries['t1']?.phase).toBe('failed');
  });

  it('updates meta on a same-phase repeat instead of dropping it (rank guard is strict less-than)', () => {
    useDownloadStore.getState().start(asTrackId('t1'), { title: 'Discovery', artist: 'Daft Punk' });
    useDownloadStore
      .getState()
      .progress(asTrackId('t1'), 'downloading', { artworkUrl: 'first.png' });

    useDownloadStore
      .getState()
      .progress(asTrackId('t1'), 'downloading', { artworkUrl: 'second.png' });

    const current = useDownloadStore.getState().entries['t1'];
    expect(current?.phase).toBe('downloading');
    expect(current?.artworkUrl).toBe('second.png');
    expect(current?.title).toBe('Discovery');
  });

  it('applying the same progress event twice is idempotent', () => {
    useDownloadStore
      .getState()
      .start(asTrackId('t1'), { title: 'Random Access Memories', artist: 'Daft Punk' });
    useDownloadStore
      .getState()
      .progress(asTrackId('t1'), 'downloading', { artworkUrl: 'cover.png' });
    const once = useDownloadStore.getState().entries['t1'];

    useDownloadStore
      .getState()
      .progress(asTrackId('t1'), 'downloading', { artworkUrl: 'cover.png' });
    const twice = useDownloadStore.getState().entries['t1'];

    expect(twice).toEqual(once);
  });

  it('lets a later progress event overwrite an existing title and artist with fresher metadata', () => {
    useDownloadStore
      .getState()
      .start(asTrackId('t1'), { title: 'Working Title', artist: 'Unknown Artist' });

    useDownloadStore
      .getState()
      .progress(asTrackId('t1'), 'downloading', { title: 'Discovery', artist: 'Daft Punk' });

    const current = useDownloadStore.getState().entries['t1'];
    expect(current?.title).toBe('Discovery');
    expect(current?.artist).toBe('Daft Punk');
  });

  it('creates a fresh entry for a trackId with no prior start', () => {
    useDownloadStore
      .getState()
      .progress(asTrackId('t1'), 'downloading', { title: 'Homework', artist: 'Daft Punk' });

    expect(useDownloadStore.getState().entries['t1']).toEqual({
      trackId: 't1',
      phase: 'downloading',
      title: 'Homework',
      artist: 'Daft Punk',
      artworkUrl: null,
    });
  });
});

describe('complete', () => {
  it('holds finishing for the dwell window, then done for the hold window, then removes the entry', () => {
    useDownloadStore.getState().start(asTrackId('t1'), { title: 'Voyage', artist: 'Daft Punk' });

    useDownloadStore.getState().complete(asTrackId('t1'));
    expect(useDownloadStore.getState().entries['t1']?.phase).toBe('finishing');

    jest.advanceTimersByTime(FINISHING_DWELL_MS - 1);
    expect(useDownloadStore.getState().entries['t1']?.phase).toBe('finishing');

    jest.advanceTimersByTime(1);
    expect(useDownloadStore.getState().entries['t1']?.phase).toBe('done');

    jest.advanceTimersByTime(DONE_HOLD_MS - 1);
    expect(useDownloadStore.getState().entries['t1']?.phase).toBe('done');

    jest.advanceTimersByTime(1);
    expect(useDownloadStore.getState().entries['t1']).toBeUndefined();
  });

  it('preserves title, artist and artworkUrl through the done transition', () => {
    useDownloadStore.getState().start(asTrackId('t1'), {
      title: 'Discovery',
      artist: 'Daft Punk',
      artworkUrl: 'discovery.png',
    });

    useDownloadStore.getState().complete(asTrackId('t1'));
    expect(useDownloadStore.getState().entries['t1']?.artworkUrl).toBe('discovery.png');

    jest.advanceTimersByTime(FINISHING_DWELL_MS);

    const current = useDownloadStore.getState().entries['t1'];
    expect(current?.phase).toBe('done');
    expect(current?.title).toBe('Discovery');
    expect(current?.artist).toBe('Daft Punk');
    expect(current?.artworkUrl).toBe('discovery.png');
  });

  it("does not wipe a different track's entry when one track's dwell timer removes it", () => {
    useDownloadStore.getState().start(asTrackId('t1'));
    useDownloadStore.getState().start(asTrackId('t2'));
    useDownloadStore.getState().complete(asTrackId('t1'));

    jest.advanceTimersByTime(FINISHING_DWELL_MS + DONE_HOLD_MS);

    expect(useDownloadStore.getState().entries['t1']).toBeUndefined();
    expect(useDownloadStore.getState().entries['t2']?.phase).toBe('finding');
  });

  it("a second complete() call cancels the first call's pending done/remove timers instead of racing them", () => {
    useDownloadStore.getState().start(asTrackId('t1'));
    useDownloadStore.getState().complete(asTrackId('t1'));

    jest.advanceTimersByTime(SHORT_WAIT_MS);
    useDownloadStore.getState().complete(asTrackId('t1'));

    jest.advanceTimersByTime(FINISHING_DWELL_MS + DONE_HOLD_MS - SHORT_WAIT_MS + 1);
    expect(useDownloadStore.getState().entries['t1']?.phase).toBe('done');

    jest.advanceTimersByTime(SHORT_WAIT_MS);
    expect(useDownloadStore.getState().entries['t1']).toBeUndefined();
  });

  it('cancels a pending removal timer when the track restarts mid-dwell', () => {
    useDownloadStore.getState().start(asTrackId('t1'));
    useDownloadStore.getState().complete(asTrackId('t1'));

    jest.advanceTimersByTime(SHORT_WAIT_MS);
    useDownloadStore.getState().start(asTrackId('t1'));

    jest.advanceTimersByTime(FINISHING_DWELL_MS + DONE_HOLD_MS);

    const current = useDownloadStore.getState().entries['t1'];
    expect(current?.phase).toBe('finding');
  });
});

describe('fail', () => {
  it('preserves title, artist and artworkUrl through the failed transition', () => {
    useDownloadStore.getState().start(asTrackId('t1'), {
      title: 'Homework',
      artist: 'Daft Punk',
      artworkUrl: 'homework.png',
    });

    useDownloadStore.getState().fail(asTrackId('t1'));

    const current = useDownloadStore.getState().entries['t1'];
    expect(current?.phase).toBe('failed');
    expect(current?.title).toBe('Homework');
    expect(current?.artist).toBe('Daft Punk');
    expect(current?.artworkUrl).toBe('homework.png');
  });

  it("cancels a pending complete() done timer, so a track that fails mid-finishing doesn't flip back to done", () => {
    useDownloadStore.getState().start(asTrackId('t1'));
    useDownloadStore.getState().complete(asTrackId('t1'));

    jest.advanceTimersByTime(SHORT_WAIT_MS);
    useDownloadStore.getState().fail(asTrackId('t1'));

    jest.advanceTimersByTime(FINISHING_DWELL_MS - SHORT_WAIT_MS);
    expect(useDownloadStore.getState().entries['t1']?.phase).toBe('failed');

    jest.advanceTimersByTime(DONE_HOLD_MS);
    expect(useDownloadStore.getState().entries['t1']?.phase).toBe('failed');

    jest.advanceTimersByTime(FAILED_HOLD_MS);
    expect(useDownloadStore.getState().entries['t1']).toBeUndefined();
  });

  it('creates a failed entry for a trackId that never called start (a late-connecting client)', () => {
    useDownloadStore.getState().fail(asTrackId('unknown-track'));

    const current = useDownloadStore.getState().entries['unknown-track'];
    expect(current?.phase).toBe('failed');
    expect(current?.title).toBeNull();
    expect(current?.artist).toBeNull();
  });

  it('removes the entry after the failed hold window, not before', () => {
    useDownloadStore.getState().fail(asTrackId('t1'));

    jest.advanceTimersByTime(FAILED_HOLD_MS - 1);
    expect(useDownloadStore.getState().entries['t1']?.phase).toBe('failed');

    jest.advanceTimersByTime(1);
    expect(useDownloadStore.getState().entries['t1']).toBeUndefined();
  });
});

describe('fail within a batch', () => {
  it('holds a failed entry while another track is still in flight, then removes it once settled', () => {
    useDownloadStore.getState().start(asTrackId('slow'));
    useDownloadStore.getState().fail(asTrackId('broken'));

    jest.advanceTimersByTime(FAILED_HOLD_MS * HOLDS_ELAPSED);
    expect(useDownloadStore.getState().entries['broken']?.phase).toBe('failed');

    useDownloadStore.getState().complete(asTrackId('slow'));
    jest.advanceTimersByTime(FAILED_HOLD_MS);

    expect(useDownloadStore.getState().entries['broken']).toBeUndefined();
    expect(useDownloadStore.getState().entries['slow']).toBeUndefined();
  });
});

describe('reset', () => {
  it("cancels pending timers, so a stale done/remove callback can't corrupt a track restarted after reset", () => {
    useDownloadStore.getState().start(asTrackId('t1'));
    useDownloadStore.getState().complete(asTrackId('t1'));

    jest.advanceTimersByTime(SHORT_WAIT_MS);
    useDownloadStore.getState().reset();
    useDownloadStore.getState().start(asTrackId('t1'));

    jest.advanceTimersByTime(FINISHING_DWELL_MS + DONE_HOLD_MS);

    const current = useDownloadStore.getState().entries['t1'];
    expect(current?.phase).toBe('finding');
  });
});

describe('useActiveDownloadItems', () => {
  it('keeps failed entries, so the bar can count them, in the order the downloads started', () => {
    seedPhase('zebra', 'finding');
    seedPhase('alpha', 'downloading');
    seedPhase('middle', 'finishing');
    seedPhase('delta', 'done');
    seedPhase('omega', 'failed');

    const { result } = renderWithAcquisition(acquisition, () => useActiveDownloadItems());

    expect(result.current.map((e) => e.trackId)).toEqual([
      'zebra',
      'alpha',
      'middle',
      'delta',
      'omega',
    ]);
    expect(result.current.map((e) => e.phase)).toEqual([
      'finding',
      'downloading',
      'finishing',
      'done',
      'failed',
    ]);
  });

  it('reflects a live phase change after mount without a remount', () => {
    useDownloadStore.getState().start(asTrackId('t1'));
    const { result } = renderWithAcquisition(acquisition, () => useActiveDownloadItems());

    expect(result.current.map((e) => e.phase)).toEqual(['finding']);

    act(() => {
      useDownloadStore.getState().progress(asTrackId('t1'), 'downloading');
    });

    expect(result.current.map((e) => e.phase)).toEqual(['downloading']);
  });
});

describe('isStaleStart', () => {
  it('reports a track with no entry as not stale, whatever the phase asked about', () => {
    expect(acquisition.isStaleStart(asTrackId('unknown-track'))).toBe(false);
  });

  it.each<[DownloadPhase, boolean]>([
    ['finding', false],
    ['downloading', true],
    ['finishing', true],
    ['done', true],
    ['failed', true],
  ])('from %s, a finding event is stale: %s', (from, stale) => {
    seedPhase('t1', from);

    expect(acquisition.isStaleStart(asTrackId('t1'))).toBe(stale);
  });
});

describe('aggregatePhase', () => {
  it('returns undefined for an empty list', () => {
    expect(aggregatePhase([])).toBeUndefined();
  });

  it('returns done when every item is done', () => {
    const items = [entry('a', 'done'), entry('b', 'done')];
    expect(aggregatePhase(items)).toBe('done');
  });

  it('returns the minimum-rank phase among non-done items, ignoring done entries', () => {
    const items = [entry('a', 'done'), entry('b', 'finishing'), entry('c', 'finding')];
    expect(aggregatePhase(items)).toBe('finding');
  });

  it('treats failed as an active (non-done) phase competing on rank', () => {
    const items = [entry('a', 'failed'), entry('b', 'downloading')];
    expect(aggregatePhase(items)).toBe('downloading');
  });

  it('returns failed when it is the only non-done phase left', () => {
    const items = [entry('a', 'done'), entry('b', 'failed')];
    expect(aggregatePhase(items)).toBe('failed');
  });

  it('is order-independent over a fixed multiset of phases', () => {
    const phases: DownloadPhase[] = [
      'finding',
      'downloading',
      'finishing',
      'done',
      'failed',
      'downloading',
    ];
    const baseline = aggregatePhase(phases.map((phase, i) => entry(`t${i}`, phase)));

    fc.assert(
      fc.property(
        fc.shuffledSubarray(phases, { minLength: phases.length, maxLength: phases.length }),
        (shuffled) => {
          const items = shuffled.map((phase, i) => entry(`t${i}`, phase));
          expect(aggregatePhase(items)).toBe(baseline);
        },
      ),
    );
  });
});

describe('rememberMeta', () => {
  beforeEach(() => {
    useDownloadStore.getState().reset();
  });

  afterEach(() => {
    useDownloadStore.getState().reset();
  });

  describe('rememberMeta', () => {
    it('does not create a visible entry on its own', () => {
      useDownloadStore.getState().rememberMeta(asTrackId('t1'), { title: 'Voyage' });

      expect(useDownloadStore.getState().entries['t1']).toBeUndefined();
    });

    it('is picked up by a later start() with no meta of its own', () => {
      useDownloadStore
        .getState()
        .rememberMeta(asTrackId('t1'), { title: 'Voyage', artist: 'Daft Punk' });

      useDownloadStore.getState().start(asTrackId('t1'));

      expect(useDownloadStore.getState().entries['t1']).toEqual({
        trackId: 't1',
        phase: 'finding',
        title: 'Voyage',
        artist: 'Daft Punk',
        artworkUrl: null,
      });
    });

    it('is picked up by a later fail() with no prior entry (a refused save)', () => {
      useDownloadStore.getState().rememberMeta(asTrackId('t1'), { title: 'Homework' });

      useDownloadStore.getState().fail(asTrackId('t1'));

      expect(useDownloadStore.getState().entries['t1']?.title).toBe('Homework');
    });

    it('is picked up by a later complete() with no prior entry (a replayed completion)', () => {
      useDownloadStore.getState().rememberMeta(asTrackId('t1'), { title: 'Around the World' });

      useDownloadStore.getState().complete(asTrackId('t1'));

      expect(useDownloadStore.getState().entries['t1']?.title).toBe('Around the World');
      expect(useDownloadStore.getState().remembered).toEqual({});
    });

    it("loses to the event's own meta rather than overriding it", () => {
      useDownloadStore.getState().rememberMeta(asTrackId('t1'), { title: 'Remembered' });

      useDownloadStore.getState().start(asTrackId('t1'), { title: 'Explicit' });

      expect(useDownloadStore.getState().entries['t1']?.title).toBe('Explicit');
    });

    it('is cleared by reset(), so a stale value cannot leak into the next session', () => {
      useDownloadStore.getState().rememberMeta(asTrackId('t1'), { title: 'Voyage' });

      useDownloadStore.getState().reset();
      useDownloadStore.getState().start(asTrackId('t1'));

      expect(useDownloadStore.getState().entries['t1']?.title).toBeNull();
    });

    it('is cleared once consumed by start(), so it does not linger for a later fail()', () => {
      useDownloadStore.getState().rememberMeta(asTrackId('t1'), { title: 'Voyage' });
      useDownloadStore.getState().start(asTrackId('t1'));

      useDownloadStore.getState().complete(asTrackId('t1'));
      useDownloadStore.getState().remove(asTrackId('t1'));
      useDownloadStore.getState().fail(asTrackId('t1'));

      expect(useDownloadStore.getState().entries['t1']?.title).toBeNull();
    });

    it('remove() drops a remembered-only entry that never became a visible download', () => {
      useDownloadStore.getState().rememberMeta(asTrackId('t1'), { title: 'Voyage' });

      useDownloadStore.getState().remove(asTrackId('t1'));
      useDownloadStore.getState().start(asTrackId('t1'));

      expect(useDownloadStore.getState().entries['t1']?.title).toBeNull();
    });

    it("remove() for one track leaves another track's remembered meta intact", () => {
      useDownloadStore.getState().rememberMeta(asTrackId('t1'), { title: 'Voyage' });
      useDownloadStore.getState().rememberMeta(asTrackId('t2'), { title: 'Homework' });

      useDownloadStore.getState().remove(asTrackId('t1'));
      useDownloadStore.getState().start(asTrackId('t2'));

      expect(useDownloadStore.getState().entries['t2']?.title).toBe('Homework');
    });

    it('remove() of an untracked id is a no-op that leaves every remembered entry as-is', () => {
      useDownloadStore.getState().rememberMeta(asTrackId('t1'), { title: 'Voyage' });

      useDownloadStore.getState().remove(asTrackId('never-seen'));
      useDownloadStore.getState().start(asTrackId('t1'));

      expect(useDownloadStore.getState().entries['t1']?.title).toBe('Voyage');
    });

    it('remove() of an id with no entry and no remembered meta skips the state update entirely', () => {
      const before = useDownloadStore.getState();

      useDownloadStore.getState().remove(asTrackId('never-seen'));

      expect(useDownloadStore.getState()).toBe(before);
    });

    it('start() of a track with no remembered meta leaves the remembered map reference untouched', () => {
      useDownloadStore.getState().rememberMeta(asTrackId('other'), { title: 'Homework' });
      const beforeRemembered = useDownloadStore.getState().remembered;

      useDownloadStore.getState().start(asTrackId('t1'));

      expect(useDownloadStore.getState().remembered).toBe(beforeRemembered);
    });

    it("start()'s consumption of a remembered entry drops just that key, not the whole map", () => {
      useDownloadStore.getState().rememberMeta(asTrackId('t1'), { title: 'Voyage' });
      useDownloadStore.getState().rememberMeta(asTrackId('t2'), { title: 'Homework' });

      useDownloadStore.getState().start(asTrackId('t1'));

      expect(useDownloadStore.getState().remembered).toEqual({ t2: { title: 'Homework' } });
    });
  });
});
