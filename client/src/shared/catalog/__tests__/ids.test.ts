import { ContractError } from '@shared/failure';
import {
  asFavoriteKey,
  asPlaylistId,
  asTrackId,
  idPathSegment,
  parsePlaylistId,
  parseTrackId,
  parseTrackIds,
  sourceIdList,
  userIdOrNull,
  asUserId,
} from '@shared/catalog';
import { unvalidatedTrackId } from '@testing/typedDoubles';

const UUID = '0b7c9a4e-1f2d-4c3b-9a8e-7d6f5e4c3b2a';
const MAX_ID_LENGTH = 128;
const HOSTILE = [
  '',
  '.',
  '..',
  '../x',
  'a/b',
  'a?b=1',
  'a#frag',
  'a%2Fb',
  'a b',
  'x'.repeat(MAX_ID_LENGTH + 1),
];
const MAX_FAVORITE_KEY_LENGTH = 512;
const LONGEST_FAVORITE_KEY = 'x'.repeat(MAX_FAVORITE_KEY_LENGTH);
const RESERVED_OBJECT_KEYS = ['__proto__', 'constructor', 'prototype'];

describe.each([
  ['asTrackId', asTrackId],
  ['asPlaylistId', asPlaylistId],
] as const)('%s', (_name, brand) => {
  it('accepts a UUID and short opaque ids unchanged', () => {
    expect(brand(UUID)).toBe(UUID);
    expect(brand('t1')).toBe('t1');
    expect(brand('x'.repeat(MAX_ID_LENGTH))).toBe('x'.repeat(MAX_ID_LENGTH));
  });

  it.each(HOSTILE)('refuses %p at construction', (value) => {
    expect(() => brand(value)).toThrow(ContractError);
  });

  it.each(RESERVED_OBJECT_KEYS)(
    'refuses the inherited property name %p at construction',
    (value) => {
      expect(() => brand(value)).toThrow(ContractError);
    },
  );

  it('still accepts an id that merely contains a reserved name', () => {
    expect(brand('__proto__x')).toBe('__proto__x');
  });
});

describe('idPathSegment', () => {
  it('returns a valid id as its one path segment', () => {
    expect(idPathSegment(asTrackId(UUID))).toBe(UUID);
    expect(idPathSegment(asPlaylistId('p_1'))).toBe('p_1');
  });

  it.each(HOSTILE)('refuses %p smuggled past the brand with a cast', (value) => {
    expect(() => idPathSegment(unvalidatedTrackId(value))).toThrow(ContractError);
  });
});

describe.each([
  ['asTrackId', asTrackId, 'TrackId', 'not a valid id shape'],
  ['asPlaylistId', asPlaylistId, 'PlaylistId', 'not a valid id shape'],
  [
    'idPathSegment',
    (value: string) => idPathSegment(unvalidatedTrackId(value)),
    'IdPathSegment',
    'not a safe URL path segment',
  ],
] as const)('%s names where the contract broke', (_name, check, at, detail) => {
  it(`throws a ContractError at ${at}: ${detail}`, () => {
    let thrown: unknown = null;
    try {
      check('a/b');
    } catch (error) {
      thrown = error;
    }
    expect(thrown).toBeInstanceOf(ContractError);
    expect(thrown).toMatchObject({ at, message: `API contract violation at ${at}: ${detail}` });
  });
});

describe.each([
  ['parseTrackId', parseTrackId, 'invalid-track-id'],
  ['parsePlaylistId', parsePlaylistId, 'invalid-playlist-id'],
] as const)('%s', (_name, parse, kind) => {
  it('returns the id it was given when it is safe', () => {
    expect(parse('t1')).toEqual({ ok: true, value: 't1' });
  });

  it(`returns a ${kind} error carrying the refused value`, () => {
    expect(parse('a/b')).toEqual({ ok: false, error: { kind, value: 'a/b' } });
  });
});

describe('asFavoriteKey', () => {
  it('keeps the key it was given', () => {
    expect(asFavoriteKey('deezer:track:7')).toBe('deezer:track:7');
    expect(asFavoriteKey(LONGEST_FAVORITE_KEY)).toBe(LONGEST_FAVORITE_KEY);
  });

  it.each(['', `${LONGEST_FAVORITE_KEY}x`])(
    'refuses a key of length %#, naming the contract',
    (value) => {
      expect(() => asFavoriteKey(value)).toThrow(ContractError);
    },
  );
});

describe('userIdOrNull and asUserId', () => {
  it('accept a UUID and a short opaque id unchanged', () => {
    expect(userIdOrNull(UUID)).toBe(UUID);
    expect(asUserId('u_1')).toBe('u_1');
  });

  it.each([...HOSTILE, ...RESERVED_OBJECT_KEYS, true, null, undefined, {}])(
    'userIdOrNull reads nothing from %p',
    (value) => {
      expect(userIdOrNull(value)).toBeNull();
    },
  );

  it.each(HOSTILE)('asUserId refuses %p at construction', (value) => {
    expect(() => asUserId(value)).toThrow(ContractError);
  });
});

describe('parseTrackIds', () => {
  it('keeps the valid ids in order and drops the malformed ones', () => {
    expect(parseTrackIds(['t1', 'a/b', '', UUID, '..'])).toEqual(['t1', UUID]);
  });

  it('is empty for no ids', () => {
    expect(parseTrackIds([])).toEqual([]);
  });
});

describe('sourceIdList', () => {
  it('joins each source as provider:external_id, comma separated, in order', () => {
    expect(
      sourceIdList([
        { provider: 'deezer', external_id: '7' },
        { provider: 'musicbrainz', external_id: 'mb-1' },
      ]),
    ).toBe('deezer:7,musicbrainz:mb-1');
  });

  it('is empty for no sources', () => {
    expect(sourceIdList([])).toBe('');
  });
});
