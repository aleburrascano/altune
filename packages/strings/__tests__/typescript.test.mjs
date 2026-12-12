import assert from 'node:assert/strict';
import { test } from 'node:test';
import { renderTypescript } from '../src/typescript.mjs';
import { entriesOf, SAMPLE } from './sample.mjs';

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
  assert.equal(
    renderTypescript(entriesOf({ 'library.abc.title': "Don't" })).includes(`"Don't"`),
    true,
  );
});

test('a text too long for its line moves under its key, as the formatter prints it', () => {
  const text = 'word '.repeat(18).trim();
  const ts = renderTypescript(entriesOf({ 'library.abc.title': text }));
  assert.match(ts, new RegExp(`\\n {6}title:\\n {8}'${text}',\\n`));
});

test('a text too long even on its own line stays beside a key of four letters or fewer, as the formatter prints it', () => {
  const text = 'word '.repeat(30).trim();
  const ts = renderTypescript(entriesOf({ 'library.abc.body': text }));
  assert.match(ts, new RegExp(`\\n {6}body: '${text}',\\n`));
});

test('a text too long even on its own line goes under a longer key, as the formatter prints it', () => {
  const text = 'word '.repeat(30).trim();
  const ts = renderTypescript(entriesOf({ 'library.abc.failed': text }));
  assert.match(ts, new RegExp(`\\n {6}failed:\\n {8}'${text}',\\n`));
});

test('typescript leaves out a key marked for ios only', () => {
  assert.equal(renderTypescript(SAMPLE).includes('Seeks to this line'), false);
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
    () =>
      renderTypescript(entriesOf({ 'library.abC.ddd.title': text, 'library.abCDdd.title': text })),
    /would both be the type/,
  );
});

test('the same source renders the same typescript twice', () => {
  assert.equal(renderTypescript(SAMPLE), renderTypescript(SAMPLE));
});
