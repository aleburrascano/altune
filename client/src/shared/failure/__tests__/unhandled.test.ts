import { unhandled } from '@shared/failure';

describe('unhandled', () => {
  it('throws an error that names the value it was given', () => {
    const value = 'surprise' as never;

    expect(() => unhandled(value)).toThrow(Error);
    expect(() => unhandled(value)).toThrow('unhandled value "surprise"');
  });

  it('names an object value in JSON form', () => {
    const value = { kind: 'odd' } as never;

    expect(() => unhandled(value)).toThrow('unhandled value {"kind":"odd"}');
  });
});
