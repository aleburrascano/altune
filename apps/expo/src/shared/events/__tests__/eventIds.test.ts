import {
  asPlaylistIdOrNull,
  asTrackIdOrNull,
  asTrackIdsOrNull,
} from '@shared/events/shell/eventIds';

const UUID = '0b7c9a4e-1f2d-4c3b-9a8e-7d6f5e4c3b2a';
const TOO_LONG_ID_LENGTH = 129;
const NOT_STRINGS = [true, null, undefined, {}, ['t1']];
const UNSAFE = ['', 'a/b', '..', 'x'.repeat(TOO_LONG_ID_LENGTH)];

describe.each([
  ['asTrackIdOrNull', asTrackIdOrNull],
  ['asPlaylistIdOrNull', asPlaylistIdOrNull],
])('%s', (_name, parse) => {
  it('keeps a safe id', () => {
    expect(parse(UUID)).toBe(UUID);
    expect(parse('t1')).toBe('t1');
  });

  it.each([...NOT_STRINGS, ...UNSAFE])('reads nothing from %p', (value) => {
    expect(parse(value)).toBeNull();
  });
});

describe('asTrackIdsOrNull', () => {
  it('keeps the safe ids in order and drops the unsafe or non-string ones', () => {
    expect(asTrackIdsOrNull(['t1', 'a/b', true, UUID, ''])).toEqual(['t1', UUID]);
  });

  it('is empty for an empty list', () => {
    expect(asTrackIdsOrNull([])).toEqual([]);
  });

  it.each([...NOT_STRINGS.filter((value) => !Array.isArray(value)), 't1'])(
    'reads nothing from %p, which is not a list',
    (value) => {
      expect(asTrackIdsOrNull(value)).toBeNull();
    },
  );
});
