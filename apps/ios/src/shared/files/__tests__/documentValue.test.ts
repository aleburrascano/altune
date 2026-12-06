import { documentValueOf } from '@shared/files/core/documentValue';

describe('documentValueOf', () => {
  it.each([
    ['null', 'null', null],
    ['a string', '"a"', 'a'],
    ['a number', String(Math.PI), Math.PI],
    ['a boolean', 'false', false],
    ['nested arrays and objects', '{"a":[1,{"b":null}],"c":"d"}', { a: [1, { b: null }], c: 'd' }],
  ])('returns %s as written', (_label, text, expected) => {
    expect(documentValueOf(JSON.parse(text))).toEqual(expected);
  });

  it('keeps a __proto__ key as an own property without touching the prototype', () => {
    const parsed = documentValueOf(JSON.parse('{"__proto__":{"polluted":true}}'));

    expect(Object.getOwnPropertyNames(Object(parsed))).toEqual(['__proto__']);
    expect(Reflect.get({}, 'polluted')).toBeUndefined();
  });

  it.each<[string, unknown]>([
    ['undefined', undefined],
    ['a function', () => 1],
    ['a symbol', Symbol('s')],
    ['a bigint', BigInt(1)],
    ['undefined nested in an array', [1, undefined]],
    ['a function nested in an object', { a: { b: () => 1 } }],
  ])('rejects %s, which JSON cannot hold', (_label, value) => {
    expect(() => documentValueOf(value)).toThrow(TypeError);
  });
});
