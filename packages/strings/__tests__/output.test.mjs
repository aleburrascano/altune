import assert from 'node:assert/strict';
import { test } from 'node:test';
import { parseSource } from '../src/source.mjs';
import { renderSwift } from '../src/swift.mjs';
import { renderTypescript } from '../src/typescript.mjs';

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
  assert.match(ts, /^export const strings = \{\n {2}library: \{\n/);
  assert.match(ts, /\n {6}action: 'Delete',\n/);
  assert.match(
    ts,
    /title: \(a: \{ readonly title: string \}\) => `Delete \$\{a\.title\} from your library\?`,/,
  );
  assert.match(
    ts,
    /count: \(a: \{ readonly count: number \}\) =>\s+a\.count === 1 \? `\$\{a\.count\} song` : `\$\{a\.count\} songs`,/,
  );
  assert.match(ts, /\(a: \{ readonly updated: number; readonly scanned: number \}\)/);
  assert.ok(ts.endsWith('} as const;\n'));
});

test('typescript quotes by the fewer escapes and escapes what a literal cannot hold', () => {
  const ts = renderTypescript(SAMPLE);
  assert.match(ts, /body: 'Couldn\\'t say "hi" \\\\ `x`',/);
  assert.match(ts, /=> `Use \\`\$\{a\.name\}\\` \\\\ "\$\{a\.name\}"`,/);
  assert.match(renderSwift(SAMPLE), /"Use `\\\(name\)` \\\\ \\"\\\(name\)\\""/);
  assert.equal(renderTypescript(entriesOf({ 'library.a.title': "Don't" })).includes(`"Don't"`), true);
});

test('typescript leaves out a key marked for ios only, and swift a key marked for web only', () => {
  assert.equal(renderTypescript(SAMPLE).includes('Seeks to this line'), false);
  assert.equal(renderSwift(SAMPLE).includes('Couldn'), false);
  assert.equal(renderSwift(SAMPLE).includes('Seeks to this line'), true);
});

test('swift nests enums, interpolates args and picks the plural by count', () => {
  const swift = renderSwift(SAMPLE);
  assert.match(swift, /^public enum Strings \{\n {4}public enum Library \{\n/);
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

test('a signature longer than the line is refused rather than written unformatted', () => {
  const args = Object.fromEntries(
    Array.from({ length: 8 }, (_, index) => [`argumentNumber${index}`, 'string']),
  );
  const text = Object.keys(args)
    .map((name) => `{${name}}`)
    .join(' ');
  assert.throws(
    () => renderTypescript(entriesOf({ 'library.a.title': { text, args } })),
    /longer than 100 columns/,
  );
});

test('the same source renders the same bytes twice', () => {
  assert.equal(renderTypescript(SAMPLE), renderTypescript(SAMPLE));
  assert.equal(renderSwift(SAMPLE), renderSwift(SAMPLE));
});
