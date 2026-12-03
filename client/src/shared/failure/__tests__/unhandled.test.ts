import { unhandled } from '@shared/failure';
import { partialOf } from '@testing/typedDoubles';

const FAKE_SECRET = 'otp-9f3a1c-not-a-real-credential';
const NUMERIC_VALUE = 42;

function messageOf(value: unknown): string {
  try {
    unhandled(partialOf<never>(value));
  } catch (error) {
    return error instanceof Error ? error.message : String(error);
  }
  throw new Error('unhandled did not throw');
}

describe('unhandled', () => {
  it('throws an Error', () => {
    expect(() => unhandled(partialOf<never>('surprise'))).toThrow(Error);
  });

  it('names the kind of an object that has one', () => {
    expect(messageOf({ kind: 'odd' })).toBe('unhandled value of kind "odd"');
  });

  it('names the type of an object that has no kind', () => {
    expect(messageOf({ type: 'strange' })).toBe('unhandled value of type "strange"');
  });

  it('prefers kind over type', () => {
    expect(messageOf({ kind: 'odd', type: 'strange' })).toBe('unhandled value of kind "odd"');
  });

  it('falls back to the typeof of a value with no string discriminant', () => {
    expect(messageOf({ kind: 7 })).toBe('unhandled value of typeof object');
    expect(messageOf(NUMERIC_VALUE)).toBe('unhandled value of typeof number');
    expect(messageOf(undefined)).toBe('unhandled value of typeof undefined');
    expect(messageOf(null)).toBe('unhandled value of typeof object');
  });

  it('keeps a secret carried by an object out of the message', () => {
    const intent = { kind: 'otp', token: FAKE_SECRET, nested: { password: FAKE_SECRET } };

    expect(messageOf(intent)).not.toContain(FAKE_SECRET);
  });

  it('keeps a secret carried by an object with no discriminant out of the message', () => {
    expect(messageOf({ token: FAKE_SECRET })).not.toContain(FAKE_SECRET);
  });

  it('keeps a secret string out of the message', () => {
    expect(messageOf(FAKE_SECRET)).not.toContain(FAKE_SECRET);
  });
});
