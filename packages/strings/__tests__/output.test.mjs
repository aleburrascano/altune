import assert from 'node:assert/strict';
import { test } from 'node:test';
import { parseSource } from '../src/source.mjs';
import { renderSwift } from '../src/swift.mjs';
import { renderTypescript } from '../src/typescript.mjs';

function swiftText() {
  return renderSwift(SAMPLE).get('Strings+Library.swift');
}

function entriesOf(value) {
  return parseSource([{ area: 'library', text: JSON.stringify(value) }]);
}

const SAMPLE = entriesOf({
  'library.delete.action': 'Delete',
  'library.delete.confirm.title': { text: 'Delete {title} from your library?', args: { title: 'string' } },
  'library.tracks.count': { one: '{count} song', other: '{count} songs', args: { count: 'int' } },
  'library.backfill.status': {
    text: 'Updated {updated} of {scanned} songs.',
    args: { updated: 'int', scanned: 'int' },
  },
  'library.quote.body': { text: "Couldn't say \"hi\" \\ `x`", platforms: ['web'], why: 'web only' },
  'library.tick.title': { text: 'Use `{name}` \\ "{name}"', args: { name: 'string' } },
  'library.lyrics.hint': { text: 'Seeks to this line', platforms: ['ios'], why: 'VoiceOver only' },
});

test('typescript nests the path, types the args and picks the plural by count', () => {
  const ts = renderTypescript(SAMPLE);
  assert.match(ts, /\nexport const strings = \{\n {2}library: \{\n/);
  assert.match(ts, /\n {6}action: 'Delete',\n/);
  assert.match(
    ts,
    /title: \(a: LibraryDeleteConfirmTitleArgs\) => `Delete \$\{a\.title\} from your library\?`,/,
  );
  assert.match(
    ts,
    /count: \(a: LibraryTracksCountArgs\) =>\s+a\.count === 1 \? `\$\{a\.count\} song` : `\$\{a\.count\} songs`,/,
  );
  assert.match(
    ts,
    /interface LibraryBackfillStatusArgs \{\n {2}readonly updated: number;\n {2}readonly scanned: number;\n\}\n/,
  );
  assert.doesNotMatch(ts, /a: \{/);
  assert.ok(ts.endsWith('} as const;\n'));
});

test('typescript quotes by the fewer escapes and escapes what a literal cannot hold', () => {
  const ts = renderTypescript(SAMPLE);
  assert.match(ts, /body: 'Couldn\\'t say "hi" \\\\ `x`',/);
  assert.match(ts, /=> `Use \\`\$\{a\.name\}\\` \\\\ "\$\{a\.name\}"`,/);
  assert.match(swiftText(), /"Use `\\\(name\)` \\\\ \\"\\\(name\)\\""/);
  assert.equal(renderTypescript(entriesOf({ 'library.abc.title': "Don't" })).includes(`"Don't"`), true);
});

test('typescript leaves out a key marked for ios only, and swift a key marked for web only', () => {
  assert.equal(renderTypescript(SAMPLE).includes('Seeks to this line'), false);
  assert.equal(swiftText().includes('Couldn'), false);
  assert.equal(swiftText().includes('Seeks to this line'), true);
});

test('swift writes one file per area, each group an extension, with the root enum alone', () => {
  const files = renderSwift(SAMPLE);
  assert.deepEqual([...files.keys()], ['Strings.swift', 'Strings+Library.swift']);
  assert.equal(files.get('Strings.swift'), 'public enum Strings {}\n');
  const swift = files.get('Strings+Library.swift');
  assert.match(swift, /^extension Strings \{\n {4}public enum Library \{\}\n\}\n/);
  assert.match(swift, /\nextension Strings\.Library \{\n(?: {4}public enum \w+ \{\}\n)*? {4}public enum Delete \{\}/);
  assert.match(swift, /\nextension Strings\.Library\.Delete\.Confirm \{\n/);
});

test('swift splits an area that outgrows a file, and refuses a group too big to split', () => {
  const many = Object.fromEntries(
    Array.from({ length: 120 }, (_, index) => [`library.item${index}.title`, `Item ${index}`]),
  );
  const files = renderSwift(entriesOf(many));
  assert.deepEqual([...files.keys()].slice(0, 3), [
    'Strings.swift',
    'Strings+Library.swift',
    'Strings+Library2.swift',
  ]);
  const huge = Object.fromEntries(
    Array.from({ length: 320 }, (_, index) => [`library.item${index}.title`, `Item ${index}`]),
  );
  assert.throws(() => renderSwift(entriesOf(huge)), /one group needs \d+ lines/);
});

test('swift writes a text too long for a line as a continued literal', () => {
  const long = 'word '.repeat(40).trim();
  const swift = renderSwift(entriesOf({ 'library.abc.body': long })).get('Strings+Library.swift');
  assert.match(swift, /public static let body = """\n(\s+word [^\n]*\\\n)+\s+[^\n]*\n\s+"""/);
  assert.ok(swift.split('\n').every((line) => line.length <= 100));
});

test('swift nests enums, interpolates args and picks the plural by count', () => {
  const swift = swiftText();
  assert.match(swift, /public static let action = "Delete"/);
  assert.match(
    swift,
    /public static func title\(title: String\) -> String \{\n\s+"Delete \\\(title\) from your library\?"\n\s+\}/,
  );
  assert.match(
    swift,
    /public static func count\(count: Int\) -> String \{\n\s+count == 1 \? "\\\(count\) song" : "\\\(count\) songs"\n/,
  );
  assert.match(swift, /func status\(updated: Int, scanned: Int\) -> String/);
  assert.ok(swift.endsWith('}\n'));
});

test('a text that starts or ends with a space is refused', () => {
  assert.throws(() => entriesOf({ 'library.abc.title': 'Hi ' }), /starts or ends with a space/);
});

test('many args stay one short signature, because the shape is a named interface', () => {
  const args = Object.fromEntries(
    Array.from({ length: 8 }, (_, index) => [`argumentNumber${index}`, 'string']),
  );
  const text = Object.keys(args)
    .map((name) => `{${name}}`)
    .join(' ');
  const ts = renderTypescript(entriesOf({ 'library.abc.title': { text, args } }));
  assert.match(ts, /\n {6}title: \(a: LibraryAbcTitleArgs\) =>/);
  assert.equal((ts.match(/readonly argumentNumber\d: string;/g) ?? []).length, 8);
});

test('two keys that would share a type name are refused', () => {
  const text = { text: '{name}', args: { name: 'string' } };
  assert.throws(
    () => renderTypescript(entriesOf({ 'library.abC.ddd.title': text, 'library.abCDdd.title': text })),
    /would both be the type/,
  );
});

test('the same source renders the same bytes twice', () => {
  assert.equal(renderTypescript(SAMPLE), renderTypescript(SAMPLE));
  assert.deepEqual(renderSwift(SAMPLE), renderSwift(SAMPLE));
});
