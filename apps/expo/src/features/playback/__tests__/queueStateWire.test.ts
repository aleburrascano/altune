import { ContractError } from '@shared/failure';
import { partialOf, pick } from '@testing/typedDoubles';
import { trackResponseFactory } from '@testing/factories';
import { asPlaylistId, canPlay } from '@shared/catalog';
import { type QueueSource } from '@features/playback/core/queueTypes';

import type { QueueSourceWire, QueueStateResponse } from '@shared/apiClient';
import {
  parseQueueState,
  toSavedQueue,
  toWireQueue,
} from '@features/playback/adapters/http/mapping';
import { asRepeatMode, type QueueToSave } from '@features/playback/core/savedQueue';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';

function currentTrackWire(overrides: Record<string, unknown> = {}): Record<string, unknown> {
  const track = pick(
    trackResponseFactory.build({
      artist: 'Artist',
      artwork_url: null,
      duration_seconds: 120,
      acquisition_status: 'ready',
    }),
    ['id', 'title', 'artist', 'artwork_url', 'duration_seconds', 'acquisition_status'],
  );
  return { ...track, ...overrides };
}

const NO_QUEUE: Omit<QueueToSave, 'source'> = {
  trackIds: [],
  naturalOrder: [],
  currentIndex: 0,
  positionMs: 0,
  shuffled: false,
  repeatMode: 'off',
};

function toWireSource(source: QueueSource | null) {
  return toWireQueue({ ...NO_QUEUE, source }).source;
}

function fromWireSource(source: QueueSourceWire | null | undefined): QueueSource | null {
  const wire = partialOf<QueueStateResponse>({
    track_ids: [],
    natural_order: [],
    current_index: 0,
    position_ms: 0,
    shuffled: false,
    repeat_mode: 'off',
    source,
  });
  return toSavedQueue(wire).source;
}

describe('toWireSource — store source to snake_case wire shape', () => {
  it('maps null to an omitted source', () => {
    expect(toWireSource(null)).toBeUndefined();
  });

  it('maps a playlist source to playlist_id and name', () => {
    expect(
      toWireSource({ kind: 'playlist', playlistId: asPlaylistId('p1'), name: 'Chill' }),
    ).toEqual({ kind: 'playlist', playlist_id: 'p1', name: 'Chill' });
  });

  it('maps search and library sources', () => {
    expect(toWireSource({ kind: 'search', query: 'jazz' })).toEqual({
      kind: 'search',
      query: 'jazz',
    });
    expect(toWireSource({ kind: 'library' })).toEqual({ kind: 'library' });
  });
});

describe('fromWireSource — wire shape back to a store source', () => {
  it('maps null and undefined to null', () => {
    expect(fromWireSource(null)).toBeNull();
    expect(fromWireSource(undefined)).toBeNull();
  });

  it('round-trips a playlist source', () => {
    expect(fromWireSource({ kind: 'playlist', playlist_id: 'p1', name: 'Chill' })).toEqual({
      kind: 'playlist',
      playlistId: 'p1',
      name: 'Chill',
    });
  });

  it('defaults a missing name and query to empty strings', () => {
    expect(fromWireSource({ kind: 'playlist', playlist_id: 'p1' })).toEqual({
      kind: 'playlist',
      playlistId: 'p1',
      name: '',
    });
    expect(fromWireSource({ kind: 'search' })).toEqual({ kind: 'search', query: '' });
  });

  it('logs and drops a playlist source whose id is malformed instead of keeping an empty id', () => {
    const logged = recordLogs();

    expect(fromWireSource({ kind: 'playlist', playlist_id: '' })).toBeNull();
    expect(logged.warnings).toContainEqual([expect.stringContaining('malformed playlist id')]);
  });

  it('maps library', () => {
    expect(fromWireSource({ kind: 'library' })).toEqual({ kind: 'library' });
  });
});

describe('asRepeatMode — narrowing an untrusted repeat mode', () => {
  it.each(['off', 'all', 'one'])('accepts %s', (mode) => {
    expect(asRepeatMode(mode)).toBe(mode);
  });

  it.each(['ALL', '', null, undefined, 1])('rejects %p', (value) => {
    expect(asRepeatMode(value)).toBeNull();
  });
});

describe('fromWireSource — unrecognized kind', () => {
  it('logs and drops an unrecognized kind instead of reporting the library', () => {
    const logged = recordLogs();
    const wire = partialOf<Parameters<typeof fromWireSource>[0]>({ kind: 'album' });

    expect(fromWireSource(wire)).toBeNull();
    expect(logged.warnings).toContainEqual([expect.stringContaining('unrecognized kind')]);
  });
});

const NUMERIC_ID = 2;

describe('parseQueueState — the queue-state parse boundary', () => {
  function wire() {
    return {
      track_ids: ['t1', 't2'],
      current_index: 1,
      position_ms: 1500,
      shuffled: true,
      repeat_mode: 'all',
      source: { kind: 'search', query: 'jazz' },
      natural_order: ['t2', 't1'],
      current_track: currentTrackWire({ id: 't2', title: 'Two' }),
    };
  }

  it('returns the typed state for a well-formed body', () => {
    expect(parseQueueState(wire())).toEqual({ ok: true, value: wire() });
  });

  it.each(['off', 'all', 'one'])('keeps the repeat mode %s as the server sent it', (mode) => {
    const parsed = parseQueueState({ ...wire(), repeat_mode: mode });

    expect(parsed.ok && parsed.value.repeat_mode).toBe(mode);
  });

  it('reads a repeat mode the client does not know as off instead of failing the resume', () => {
    const parsed = parseQueueState({ ...wire(), repeat_mode: 'shuffle_all' });

    expect(parsed.ok && parsed.value.repeat_mode).toBe('off');
  });

  it.each<[string, Record<string, unknown>]>([
    ['track_ids', { track_ids: ['t1', 'a/b'] }],
    ['natural_order', { natural_order: ['t2', ''] }],
    ['current_track.id', { current_track: { ...wire().current_track, id: '../x' } }],
  ])('refuses the whole state when %s holds a malformed id', (field, override) => {
    const result = parseQueueState({ ...wire(), ...override });

    expect(result.ok).toBe(false);
    expect(!result.ok && result.error).toBeInstanceOf(ContractError);
    expect(!result.ok && result.error.message).toContain(field);
  });

  it('keeps playlist source fields and drops unknown extra fields', () => {
    const result = parseQueueState({
      ...wire(),
      source: { kind: 'playlist', playlist_id: 'p1', name: 'Chill', extra: 1 },
      source_id: 'playlist:p1',
    });
    expect(result.ok && result.value.source).toEqual({
      kind: 'playlist',
      playlist_id: 'p1',
      name: 'Chill',
    });
    expect(result.ok && 'source_id' in result.value).toBe(false);
  });

  it('defaults an absent natural_order, source and current_track for legacy rows', () => {
    const legacy: Record<string, unknown> = wire();
    delete legacy.natural_order;
    delete legacy.source;
    delete legacy.current_track;
    const result = parseQueueState({ ...legacy, natural_order: null });
    expect(result).toEqual({ ok: true, value: { ...legacy, natural_order: [] } });
  });

  it.each<[string, unknown]>([
    ['a kind a newer app version added', { kind: 'album', name: 'Kind of Blue' }],
    ['a non-string kind', { kind: 5 }],
    ['a source carrying no kind', { playlist_id: 'p1' }],
  ])('keeps the saved queue and drops just the source for %s', (_label, source) => {
    const logged = recordLogs();

    const result = parseQueueState({ ...wire(), source });

    expect(result).toEqual({ ok: true, value: { ...wire(), source: undefined } });
    expect(result.ok && 'source' in result.value).toBe(false);
    expect(logged.warnings).toContainEqual([expect.stringContaining('unrecognized kind')]);
  });

  it.each<[string, unknown, string]>([
    ['a non-object body', null, 'QueueStateResponse'],
    ['non-array track_ids', { ...wire(), track_ids: null }, 'QueueStateResponse.track_ids'],
    [
      'a non-string id',
      { ...wire(), track_ids: ['t1', NUMERIC_ID] },
      'QueueStateResponse.track_ids[1]',
    ],
    ['a fractional index', { ...wire(), current_index: 1.5 }, 'QueueStateResponse.current_index'],
    ['a negative position', { ...wire(), position_ms: -1 }, 'QueueStateResponse.position_ms'],
    ['a string shuffled', { ...wire(), shuffled: 'yes' }, 'QueueStateResponse.shuffled'],
    ['a non-string repeat_mode', { ...wire(), repeat_mode: 1 }, 'QueueStateResponse.repeat_mode'],
    [
      'a non-string source name',
      { ...wire(), source: { kind: 'playlist', name: 3 } },
      'QueueStateResponse.source.name',
    ],
    [
      'a bad current_track',
      { ...wire(), current_track: { ...wire().current_track, title: null } },
      'QueueStateResponse.current_track.title',
    ],
  ])('rejects %s with a ContractError naming the field', (_label, body, at) => {
    const result = parseQueueState(body);
    expect(result.ok).toBe(false);
    expect(!result.ok && result.error).toBeInstanceOf(ContractError);
    expect(!result.ok && result.error.at).toBe(at);
  });

  it('rethrows a failure that is not a contract violation', () => {
    const body = Object.defineProperty({}, 'track_ids', {
      get() {
        throw new TypeError('boom');
      },
    });
    expect(() => parseQueueState(body)).toThrow(TypeError);
  });
});

function acquisitionStatusParsedFrom(value: unknown) {
  const result = parseQueueState({
    track_ids: ['t1'],
    current_index: 0,
    position_ms: 0,
    shuffled: false,
    repeat_mode: 'off',
    natural_order: [],
    current_track: currentTrackWire({ id: 't1', title: 'One', acquisition_status: value }),
  });
  if (!result.ok) throw result.error;
  return result.value.current_track?.acquisition_status;
}

describe('asAcquisitionStatus', () => {
  it('keeps the known statuses', () => {
    expect(acquisitionStatusParsedFrom('ready')).toBe('ready');
    expect(acquisitionStatusParsedFrom('pending')).toBe('pending');
    expect(acquisitionStatusParsedFrom('failed')).toBe('failed');
  });

  it('carries an unrecognized status as not playable instead of throwing', () => {
    const status = acquisitionStatusParsedFrom('transcoding');
    expect(status).toBe('failed');
    expect(status !== undefined && canPlay(status)).toBe(false);
  });

  it('rejects a non-string status', () => {
    expect(() => acquisitionStatusParsedFrom(null)).toThrow();
  });
});
