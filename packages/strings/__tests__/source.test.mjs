import assert from 'node:assert/strict';
import { test } from 'node:test';
import { parseSource } from '../src/source.mjs';

function parse(area, value) {
  return parseSource([{ area, text: JSON.stringify(value, null, 2) }]);
}

function refusal(area, value) {
  try {
    parse(area, value);
  } catch (error) {
    return error.message;
  }
  return assert.fail('the source was accepted');
}

test('a string, a text with args and a plural become typed entries sorted by key', () => {
  const entries = parse('library', {
    'library.tracks.count': {
      one: '{count} song',
      other: '{count} songs',
      args: { count: 'int' },
    },
    'library.delete.confirm.title': { text: 'Delete {title}?', args: { title: 'string' } },
    'library.delete.action': 'Delete',
  });
  assert.deepEqual(
    entries.map(({ key }) => key),
    ['library.delete.action', 'library.delete.confirm.title', 'library.tracks.count'],
  );
  assert.equal(entries[2].plural, true);
  assert.deepEqual(entries[1].args, [{ name: 'title', type: 'string' }]);
  assert.deepEqual(entries[0].platforms, ['web', 'ios']);
});

test('a key outside the grammar is refused with its name', () => {
  assert.match(refusal('library', { 'library.title': 'x' }), /library\.title: not <area>/);
  assert.match(refusal('library', { 'Library.a.title': 'x' }), /Library\.a\.title: not/);
  assert.match(refusal('library', { 'library.a.b.c.d.title': 'x' }), /not <area>/);
});

test('a key must sit in the file of its area and end in a known role', () => {
  assert.match(refusal('search', { 'library.a.title': 'x' }), /belongs in en\/library\.json/);
  assert.match(refusal('library', { 'library.a.button': 'x' }), /role "button"/);
});

test('a Swift reserved word cannot be a segment or an argument name', () => {
  assert.match(
    refusal('library', { 'library.default.title': 'x' }),
    /"default" is a reserved word/,
  );
  assert.match(
    refusal('library', { 'library.a.title': { text: '{in}', args: { in: 'string' } } }),
    /"in" is not a usable argument name/,
  );
});

test('a placeholder missing from args, an unused arg and a stray brace are refused', () => {
  assert.match(
    refusal('library', { 'library.a.title': 'Hi {name}' }),
    /uses \{name\}, which is not in args/,
  );
  assert.match(
    refusal('library', { 'library.a.title': { text: 'Hi', args: { name: 'string' } } }),
    /argument name is not used/,
  );
  assert.match(refusal('library', { 'library.a.title': 'Hi }' }), /not a \{name\} placeholder/);
});

test('an arg type other than string or int is refused', () => {
  assert.match(
    refusal('library', { 'library.a.title': { text: '{n}', args: { n: 'float' } } }),
    /argument n has type "float"/,
  );
});

test('a plural needs one, other and an int count', () => {
  assert.match(
    refusal('library', { 'library.a.count': { one: '{count}' } }),
    /needs both one and other/,
  );
  assert.match(
    refusal('library', {
      'library.a.count': { one: '{n}', other: '{n}', args: { n: 'int' } },
    }),
    /int argument named count/,
  );
  assert.match(
    refusal('library', {
      'library.a.count': { one: '{count}', other: '{count}', args: { count: 'string' } },
    }),
    /int argument named count/,
  );
});

test('platforms need a why, and a why needs platforms', () => {
  assert.match(
    refusal('library', { 'library.a.hint': { text: 'x', platforms: ['ios'] } }),
    /platforms needs a why/,
  );
  assert.match(
    refusal('library', { 'library.a.hint': { text: 'x', why: 'because' } }),
    /why is only for/,
  );
  assert.match(
    refusal('library', { 'library.a.hint': { text: 'x', platforms: ['tv'], why: 'y' } }),
    /platforms must list/,
  );
});

test('a key cannot also be a group', () => {
  assert.match(
    refusal('library', { 'library.a.count': 'x', 'library.a.count.title': 'y' }),
    /library\.a\.count is a key too/,
  );
});

test('a key written twice in one file is refused, because JSON would keep only the last', () => {
  const text = '{\n  "library.a.title": "one",\n  "library.a.title": "two"\n}\n';
  assert.throws(() => parseSource([{ area: 'library', text }]), /library\.a\.title: written twice/);
});

test('every problem is reported at once', () => {
  const message = refusal('library', {
    'library.abc.title': 'Hi {x}',
    'library.bcd.button': 'y',
  });
  assert.match(message, /2 problem\(s\)|3 problem\(s\)/);
  assert.match(message, /library\.abc\.title/);
  assert.match(message, /library\.bcd\.button/);
});

test('invalid JSON and a non-object file are refused with the file name', () => {
  assert.throws(() => parseSource([{ area: 'library', text: '{' }]), /en\/library\.json/);
  assert.throws(
    () => parseSource([{ area: 'library', text: '[]' }]),
    /top level must be an object/,
  );
});

test('a text that starts or ends with a space is refused', () => {
  assert.throws(
    () => parse('library', { 'library.abc.title': 'Hi ' }),
    /starts or ends with a space/,
  );
});
