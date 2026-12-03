import { expectType, type IsAssignable, type Not } from '@testing/typeAssertions';
import { parseJson, recordedRequests } from '@testing/typedDoubles';

import {
  useTrackIdForIdentity,
  useTrackStatus,
} from '@features/acquisition/view/useAcquisitionState';
import { freshAcquisition, renderWithAcquisition } from '@features/acquisition/__tests__/fakes';
import {
  type AcquisitionStatus,
  type TrackStatus,
  asTrackId,
  isReady,
  trackIdentityKey,
  type TrackId,
  toFailed,
  toPending,
  toReady,
  toTrackStatus,
} from '@shared/catalog';
import { runSignOutCleanups } from '@shared/session';
import { flushOutbox } from '@shared/telemetry';
import { signInTestUser } from '@testing/signInTestUser';
import { flushPromises } from '@testing/flushPromises';
import { isEventPath } from '@testing/eventRoutes';

const { __http } = require('@testing/doubles/fetch.js');

const acquisition = freshAcquisition();
const useTrackStatusStore = acquisition.trackStatus;

function patchTrackStatus(
  trackId: TrackId,
  status: TrackStatus,
  source?: 'optimistic' | 'response' | 'sse' | 'poll',
): void {
  useTrackStatusStore.getState().patch(trackId, status, source);
}

function linkTrackIdentity(identity: string | null, trackId: TrackId): void {
  useTrackStatusStore.getState().link(identity, trackId);
}

function removeTrackStatus(trackId: TrackId): void {
  useTrackStatusStore.getState().remove(trackId);
}

function isTrackStatusReady(trackId: TrackId): boolean {
  return isReady(useTrackStatusStore.getState().statuses[trackId]?.acquisitionStatus);
}

const READY_STATUS_LIMIT = 512;

interface SentEvent {
  payload: Record<string, unknown>;
}

interface HttpRequest {
  path: string;
  body: string;
}

async function delivered(): Promise<SentEvent[]> {
  await flushOutbox();
  await flushPromises();
  return recordedRequests<HttpRequest>()
    .filter((request) => isEventPath(request.path))
    .map((request) => parseJson<SentEvent>(request.body));
}

type StatusFields = { acquisitionStatus: AcquisitionStatus; failureMessage: string | null };

function status({
  acquisitionStatus = 'pending',
  failureMessage = null,
}: Partial<StatusFields> = {}): TrackStatus {
  switch (acquisitionStatus) {
    case 'pending':
      return toTrackStatus(toPending());
    case 'ready':
      return toTrackStatus(toReady());
    case 'failed':
      return toTrackStatus(toFailed(null, failureMessage));
  }
}

beforeEach(() => {
  useTrackStatusStore.getState().reset();
});

beforeEach(async () => {
  __http.reset();
  await signInTestUser();
  __http.replyAll({ status: 202 });
});

describe('sign-out', () => {
  it("drops the previous account's statuses and identity links", () => {
    patchTrackStatus(asTrackId('t-1'), status({ acquisitionStatus: 'ready' }));
    linkTrackIdentity(trackIdentityKey('Track Title', 'The Artist'), asTrackId('t-1'));

    runSignOutCleanups();

    expect(useTrackStatusStore.getState().statuses).toEqual({});
    expect(useTrackStatusStore.getState().identities).toEqual({});
    expect(useTrackStatusStore.getState().readyTrackIds).toEqual([]);
  });
});

describe('patch', () => {
  it('patching a second trackId leaves the first trackId status intact', () => {
    useTrackStatusStore
      .getState()
      .patch(asTrackId('t-1'), status({ acquisitionStatus: 'pending' }));
    useTrackStatusStore.getState().patch(asTrackId('t-2'), status({ acquisitionStatus: 'ready' }));

    expect(useTrackStatusStore.getState().statuses).toEqual({
      't-1': status({ acquisitionStatus: 'pending' }),
      't-2': status({ acquisitionStatus: 'ready' }),
    });
  });

  it('patching two distinct trackIds in the reverse order still leaves both intact', () => {
    useTrackStatusStore.getState().patch(asTrackId('t-2'), status({ acquisitionStatus: 'ready' }));
    useTrackStatusStore
      .getState()
      .patch(asTrackId('t-1'), status({ acquisitionStatus: 'pending' }));

    expect(useTrackStatusStore.getState().statuses).toEqual({
      't-1': status({ acquisitionStatus: 'pending' }),
      't-2': status({ acquisitionStatus: 'ready' }),
    });
  });

  it('patching the same trackId twice with the same status is idempotent', () => {
    const s = status({ acquisitionStatus: 'failed', failureMessage: 'no_candidates' });

    useTrackStatusStore.getState().patch(asTrackId('t-1'), s);
    const once = useTrackStatusStore.getState().statuses;
    useTrackStatusStore.getState().patch(asTrackId('t-1'), s);
    const twice = useTrackStatusStore.getState().statuses;

    expect(twice).toEqual(once);
  });

  it('overwrites an existing status for the same trackId', () => {
    useTrackStatusStore
      .getState()
      .patch(asTrackId('t-1'), status({ acquisitionStatus: 'pending' }));
    useTrackStatusStore
      .getState()
      .patch(
        asTrackId('t-1'),
        status({ acquisitionStatus: 'failed', failureMessage: 'no_source' }),
      );

    expect(useTrackStatusStore.getState().statuses['t-1']).toEqual(
      status({ acquisitionStatus: 'failed', failureMessage: 'no_source' }),
    );
  });
});

describe('remove', () => {
  it('removes a present trackId and leaves other entries untouched', () => {
    useTrackStatusStore.getState().patch(asTrackId('t-1'), status());
    useTrackStatusStore.getState().patch(asTrackId('t-2'), status({ acquisitionStatus: 'ready' }));

    useTrackStatusStore.getState().remove(asTrackId('t-1'));

    expect(useTrackStatusStore.getState().statuses).toEqual({
      't-2': status({ acquisitionStatus: 'ready' }),
    });
  });

  it('is a true no-op for a trackId that was never present', () => {
    useTrackStatusStore.getState().patch(asTrackId('t-2'), status({ acquisitionStatus: 'ready' }));
    const before = useTrackStatusStore.getState().statuses;

    expect(() => useTrackStatusStore.getState().remove(asTrackId('t-absent'))).not.toThrow();

    expect(useTrackStatusStore.getState().statuses).toBe(before);
  });

  it('removing the same trackId twice behaves identically to removing it once', () => {
    useTrackStatusStore.getState().patch(asTrackId('t-1'), status());

    useTrackStatusStore.getState().remove(asTrackId('t-1'));
    const afterFirstRemove = useTrackStatusStore.getState().statuses;
    useTrackStatusStore.getState().remove(asTrackId('t-1'));

    expect(useTrackStatusStore.getState().statuses).toBe(afterFirstRemove);
    expect(useTrackStatusStore.getState().statuses).toEqual({});
  });
});

describe('link', () => {
  it('links an identity to a trackId', () => {
    useTrackStatusStore.getState().link('song title the artist', asTrackId('t-1'));

    expect(useTrackStatusStore.getState().identities['song title the artist']).toBe('t-1');
  });

  it('linking a second identity leaves the first identity mapping intact', () => {
    useTrackStatusStore.getState().link('identity-a', asTrackId('t-1'));
    useTrackStatusStore.getState().link('identity-b', asTrackId('t-2'));

    expect(useTrackStatusStore.getState().identities).toEqual({
      'identity-a': 't-1',
      'identity-b': 't-2',
    });
  });

  it('relinking the same identity to a new trackId overwrites the mapping', () => {
    useTrackStatusStore.getState().link('identity-a', asTrackId('optimistic-1'));
    useTrackStatusStore.getState().link('identity-a', asTrackId('server-1'));

    expect(useTrackStatusStore.getState().identities['identity-a']).toBe('server-1');
  });
});

describe('reset', () => {
  it('clears both statuses and identities', () => {
    useTrackStatusStore.getState().patch(asTrackId('t-1'), status());
    useTrackStatusStore.getState().link('identity-a', asTrackId('t-1'));

    useTrackStatusStore.getState().reset();

    expect(useTrackStatusStore.getState().statuses).toEqual({});
    expect(useTrackStatusStore.getState().identities).toEqual({});
  });
});

type SavedTrack = { trackId: TrackId; identity: string };

function completeSavedTrack(n: number): SavedTrack {
  const trackId = asTrackId(`t-${n}`);
  const identity = `identity-${n}`;
  patchTrackStatus(trackId, status());
  linkTrackIdentity(identity, trackId);
  patchTrackStatus(trackId, status({ acquisitionStatus: 'ready' }));
  return { trackId, identity };
}

function completeSavedTracks(count: number, from = 0): void {
  for (let i = from; i < from + count; i += 1) completeSavedTrack(i);
}

describe('pruning settled entries', () => {
  it('caps both maps when a session completes far more tracks than the limit', () => {
    completeSavedTracks(READY_STATUS_LIMIT * 3);

    const { statuses, identities } = useTrackStatusStore.getState();
    expect(Object.keys(statuses)).toHaveLength(READY_STATUS_LIMIT);
    expect(Object.keys(identities)).toHaveLength(READY_STATUS_LIMIT);
  });

  it('evicts the oldest completed track and its identity link, keeping the newest', () => {
    const oldest = completeSavedTrack(0);
    completeSavedTracks(READY_STATUS_LIMIT - 1, 1);
    const newest = completeSavedTrack(READY_STATUS_LIMIT);

    const { statuses, identities } = useTrackStatusStore.getState();
    expect(statuses[newest.trackId]).toEqual(status({ acquisitionStatus: 'ready' }));
    expect(identities[newest.identity]).toBe(newest.trackId);
    expect(statuses[oldest.trackId]).toBeUndefined();
    expect(identities[oldest.identity]).toBeUndefined();
  });

  it('leaves a track short of ready in place however many others complete around it', () => {
    const downloading = asTrackId('t-downloading');
    patchTrackStatus(downloading, status());
    linkTrackIdentity('identity-downloading', downloading);

    completeSavedTracks(READY_STATUS_LIMIT * 2);

    const { statuses, identities } = useTrackStatusStore.getState();
    expect(statuses[downloading]).toEqual(status());
    expect(identities['identity-downloading']).toBe(downloading);
  });

  it('spends one eviction slot on a track whose completion is replayed', () => {
    const replayed = completeSavedTrack(0);
    patchTrackStatus(replayed.trackId, status({ acquisitionStatus: 'ready' }));

    completeSavedTracks(READY_STATUS_LIMIT - 1, 1);

    expect(useTrackStatusStore.getState().statuses[replayed.trackId]).toEqual(
      status({ acquisitionStatus: 'ready' }),
    );
  });

  it('spends one eviction slot on a track removed and then restored to ready', () => {
    const restored = completeSavedTrack(0);
    removeTrackStatus(restored.trackId);
    patchTrackStatus(restored.trackId, status({ acquisitionStatus: 'ready' }));

    completeSavedTracks(READY_STATUS_LIMIT - 1, 1);

    expect(useTrackStatusStore.getState().statuses[restored.trackId]).toEqual(
      status({ acquisitionStatus: 'ready' }),
    );
  });
});

describe('trackIdentityKey', () => {
  it.each<[string, string, string]>([
    ['empty title', '', 'The Artist'],
    ['empty artist', 'Song Title', ''],
    ['both empty', '', ''],
    ['whitespace-only title', '   ', 'The Artist'],
    ['whitespace-only artist', 'Song Title', '   '],
  ])('%s returns null', (_label, title, artist) => {
    expect(trackIdentityKey(title, artist)).toBeNull();
  });

  it.each<[string, string, string, string]>([
    ['normal title and artist', 'Song Title', 'The Artist', '10:song title:the artist'],
    ['leading/trailing whitespace', '  Song Title  ', '  The Artist  ', '10:song title:the artist'],
    ['differing case', 'SONG TITLE', 'the artist', '10:song title:the artist'],
  ])('%s normalizes with a length-prefixed key', (_label, title, artist, expected) => {
    expect(trackIdentityKey(title, artist)).toBe(expected);
  });

  it('does not collide when distinct (title, artist) pairs share a space-joined string', () => {
    const a = trackIdentityKey('Encore', 'Jay Z Interlude');
    const b = trackIdentityKey('Encore Jay Z', 'Interlude');

    expect(a).not.toBeNull();
    expect(b).not.toBeNull();
    expect(a).not.toBe(b);
  });

  it('folds a title carrying İ and I the English way, whatever the device locale is', () => {
    const title = 'İyi Işık';
    const artist = 'Sanatçı';
    const englishTitle = title.toLocaleLowerCase('en-US');
    const englishArtist = artist.toLocaleLowerCase('en-US');

    expect(trackIdentityKey(title, artist)).toBe(
      `${englishTitle.length}:${englishTitle}:${englishArtist}`,
    );
    expect(englishTitle).not.toBe(title.toLocaleLowerCase('tr-TR'));
  });
});

describe('linkTrackIdentity', () => {
  it('links the computed identity to the trackId in the store', () => {
    linkTrackIdentity('song title the artist', asTrackId('t-1'));

    expect(useTrackStatusStore.getState().identities['song title the artist']).toBe('t-1');
  });

  it('is a no-op when identity is null', () => {
    linkTrackIdentity(null, asTrackId('t-1'));

    expect(useTrackStatusStore.getState().identities).toEqual({});
  });
});

describe('useTrackIdForIdentity', () => {
  it('resolves the trackId linked to an identity', () => {
    useTrackStatusStore.getState().link('song title the artist', asTrackId('t-1'));

    const { result } = renderWithAcquisition(acquisition, () =>
      useTrackIdForIdentity('song title the artist'),
    );

    expect(result.current).toBe('t-1');
  });

  it('returns undefined when identity is null', () => {
    const { result } = renderWithAcquisition(acquisition, () => useTrackIdForIdentity(null));

    expect(result.current).toBeUndefined();
  });
});

describe('useTrackStatus', () => {
  it('resolves the status for a trackId', () => {
    useTrackStatusStore.getState().patch(asTrackId('t-1'), status({ acquisitionStatus: 'ready' }));

    const { result } = renderWithAcquisition(acquisition, () => useTrackStatus(asTrackId('t-1')));

    expect(result.current).toEqual(status({ acquisitionStatus: 'ready' }));
  });

  it('returns undefined when trackId is null', () => {
    const { result } = renderWithAcquisition(acquisition, () => useTrackStatus(null));

    expect(result.current).toBeUndefined();
  });
});

describe('isTrackStatusReady', () => {
  it.each<[TrackStatus['acquisitionStatus'], boolean]>([
    ['ready', true],
    ['pending', false],
    ['failed', false],
  ])('a %s status reads as ready: %s', (acquisitionStatus, expected) => {
    patchTrackStatus(asTrackId('t-1'), status({ acquisitionStatus }));

    expect(isTrackStatusReady(asTrackId('t-1'))).toBe(expected);
  });

  it('reports a trackId the store never saw as not ready', () => {
    expect(isTrackStatusReady(asTrackId('t-unknown'))).toBe(false);
  });
});

describe('patchTrackStatus / removeTrackStatus', () => {
  it('patchTrackStatus writes through to the store', () => {
    patchTrackStatus(asTrackId('t-1'), status({ acquisitionStatus: 'ready' }));

    expect(useTrackStatusStore.getState().statuses['t-1']).toEqual(
      status({ acquisitionStatus: 'ready' }),
    );
  });

  it('removeTrackStatus deletes through to the store', () => {
    patchTrackStatus(asTrackId('t-1'), status());

    removeTrackStatus(asTrackId('t-1'));

    expect(useTrackStatusStore.getState().statuses['t-1']).toBeUndefined();
  });
});

describe('track id branding', () => {
  it('refuses a bare string where a TrackId belongs', () => {
    expectType<Not<IsAssignable<string, Parameters<typeof linkTrackIdentity>[1]>>>();
    expectType<Not<IsAssignable<string, Parameters<typeof patchTrackStatus>[0]>>>();
  });
});

describe('patchTrackStatus — status_changed telemetry', () => {
  async function lastPayload(): Promise<Record<string, unknown>> {
    const payload = { ...(await delivered()).at(-1)?.payload };
    delete payload['session_id'];
    return payload;
  }

  it('records the transition with the given source, defaulting to response', async () => {
    patchTrackStatus(asTrackId('t-1'), status({ acquisitionStatus: 'pending' }));

    expect(await lastPayload()).toEqual({
      track_id: 't-1',
      action: 'status_changed',
      from: null,
      to: 'pending',
      source: 'response',
    });
  });

  it('carries the source it is given', async () => {
    patchTrackStatus(asTrackId('t-1'), status({ acquisitionStatus: 'pending' }), 'optimistic');

    expect((await lastPayload())['source']).toBe('optimistic');
  });

  it('does not record when the acquisition status does not change', async () => {
    patchTrackStatus(asTrackId('t-1'), status({ acquisitionStatus: 'ready' }));
    const before = (await delivered()).length;

    patchTrackStatus(asTrackId('t-1'), status({ acquisitionStatus: 'ready' }));

    expect(await delivered()).toHaveLength(before);
  });
});
