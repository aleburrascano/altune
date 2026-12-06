import { ContractError, isRetryable } from '@shared/failure';
import {
  asArray,
  asBoolean,
  asNumber,
  asRecord,
  asString,
  nullableBoolean,
  nullableNumber,
  nullableString,
  parseErrorBody,
  parseKnownOrFallback,
} from '@shared/apiClient';

const SOME_NUMBER = 5;
const ANOTHER_NUMBER = 7;
const NUMBER_IN_PLACE_OF_OBJECT = 42;

describe('primitive narrowers return the value or throw a ContractError', () => {
  it('asRecord accepts a plain object and rejects a number, null, and an array', () => {
    expect(asRecord({ a: 1 }, 'r')).toEqual({ a: 1 });
    expect(() => asRecord(NUMBER_IN_PLACE_OF_OBJECT, 'r')).toThrow(ContractError);
    expect(() => asRecord(null, 'r')).toThrow(ContractError);
    expect(() => asRecord([], 'r')).toThrow(ContractError);
  });

  it('asArray accepts an array and rejects an object', () => {
    expect(asArray(['x', 'y'], 'a')).toEqual(['x', 'y']);
    expect(() => asArray({}, 'a')).toThrow(ContractError);
  });

  it('asString accepts a string and rejects a number', () => {
    expect(asString('x', 's')).toBe('x');
    expect(() => asString(SOME_NUMBER, 's')).toThrow(ContractError);
  });

  it('asNumber accepts a number and rejects a string', () => {
    expect(asNumber(SOME_NUMBER, 'n')).toBe(SOME_NUMBER);
    expect(() => asNumber('x', 'n')).toThrow(ContractError);
  });

  it('asBoolean accepts a boolean and rejects a string', () => {
    expect(asBoolean(true, 'b')).toBe(true);
    expect(() => asBoolean('x', 'b')).toThrow(ContractError);
  });

  it('nullableString maps null and undefined to null, carries a string, and rejects a number', () => {
    expect(nullableString(null, 'ns')).toBeNull();
    expect(nullableString(undefined, 'ns')).toBeNull();
    expect(nullableString('x', 'ns')).toBe('x');
    expect(() => nullableString(SOME_NUMBER, 'ns')).toThrow(ContractError);
  });

  it('nullableNumber maps null and undefined to null, carries a number, and rejects a string', () => {
    expect(nullableNumber(null, 'nn')).toBeNull();
    expect(nullableNumber(undefined, 'nn')).toBeNull();
    expect(nullableNumber(ANOTHER_NUMBER, 'nn')).toBe(ANOTHER_NUMBER);
    expect(() => nullableNumber('x', 'nn')).toThrow(ContractError);
  });

  it('nullableBoolean maps null and undefined to null, carries true and false, and rejects a string', () => {
    expect(nullableBoolean(null, 'nb')).toBeNull();
    expect(nullableBoolean(undefined, 'nb')).toBeNull();
    expect(nullableBoolean(true, 'nb')).toBe(true);
    expect(nullableBoolean(false, 'nb')).toBe(false);
    expect(() => nullableBoolean('x', 'nb')).toThrow(ContractError);
  });

  it('parseKnownOrFallback returns a declared value', () => {
    expect(parseKnownOrFallback('ready', ['pending', 'ready', 'failed'] as const, 'pending')).toBe(
      'ready',
    );
  });

  it('parseKnownOrFallback returns the fallback for an undeclared value', () => {
    expect(parseKnownOrFallback('nope', ['pending', 'ready', 'failed'] as const, 'pending')).toBe(
      'pending',
    );
  });

  it('parseKnownOrFallback returns the fallback for a non-string', () => {
    expect(
      parseKnownOrFallback(SOME_NUMBER, ['pending', 'ready', 'failed'] as const, 'pending'),
    ).toBe('pending');
  });

  it('parseKnownOrFallback accepts null as the fallback', () => {
    expect(parseKnownOrFallback('nope', ['pending', 'ready', 'failed'] as const, null)).toBeNull();
  });

  it('classifies a ContractError as non-retryable (an off-contract body will not heal on retry)', () => {
    expect(isRetryable(new ContractError('x', 'y'))).toBe(false);
  });
});

describe('parseErrorBody — lenient extraction of the machine-readable error code', () => {
  it('pulls code and detail from a well-formed error body', () => {
    expect(parseErrorBody({ detail: 'track not found', code: 'library.track_not_found' })).toEqual({
      detail: 'track not found',
      code: 'library.track_not_found',
    });
  });

  it.each([
    ['catalog.track_not_found', 'library.track_not_found'],
    ['library.track_not_found', 'library.track_not_found'],
    ['discovery.provider_timeout', 'search.provider_timeout'],
    ['search.provider_timeout', 'search.provider_timeout'],
    ['acquisition.paused', 'download.paused'],
    ['download.paused', 'download.paused'],
    ['request.invalid_body', 'request.invalid_body'],
  ])('reads %s, the old or the new spelling, as %s', (sent, current) => {
    expect(parseErrorBody({ code: sent })).toEqual({ code: current });
  });

  it('omits code when absent, still returning the detail (a usable body)', () => {
    expect(parseErrorBody({ detail: 'message required' })).toEqual({ detail: 'message required' });
  });

  it('returns an empty object for a non-object, null, or array body rather than throwing', () => {
    expect(parseErrorBody(null)).toEqual({});
    expect(parseErrorBody('boom')).toEqual({});
    expect(parseErrorBody(['x', 'y'])).toEqual({});
  });

  it('drops a code the client does not know, keeping the detail, so a newer server never types a bogus code', () => {
    expect(parseErrorBody({ detail: 'new rule', code: 'catalog.not_yet_in_this_build' })).toEqual({
      detail: 'new rule',
      rawCode: 'catalog.not_yet_in_this_build',
    });
  });

  it('ignores a non-string code or detail rather than throwing, unlike the strict narrowers', () => {
    expect(parseErrorBody({ code: 42, detail: true })).toEqual({});
  });
});
