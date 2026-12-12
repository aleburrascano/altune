import assert from 'node:assert/strict';
import { test } from 'node:test';
import { renderSwift } from '../src/swift.mjs';
import { entriesOf, SAMPLE } from './sample.mjs';

function swiftText() {
  return renderSwift(SAMPLE).get('Strings+Library.swift');
}

test('swift escapes what a literal cannot hold', () => {
  assert.match(swiftText(), /"Use `\\\(name\)` \\\\ \\"\\\(name\)\\""/);
});

test('swift leaves out a key marked for web only', () => {
  assert.equal(swiftText().includes('Couldn'), false);
  assert.equal(swiftText().includes('Seeks to this line'), true);
});

test('swift writes one file per area, each group an extension, with the root enum alone', () => {
  const files = renderSwift(SAMPLE);
  assert.deepEqual([...files.keys()], ['Strings.swift', 'Strings+Library.swift']);
  assert.equal(files.get('Strings.swift'), 'public enum Strings {}\n');
  const swift = files.get('Strings+Library.swift');
  assert.match(swift, /^extension Strings \{\n {4}public enum Library \{\}\n\}\n/);
  assert.match(
    swift,
    /\nextension Strings\.Library \{\n(?: {4}public enum \w+ \{\}\n)*? {4}public enum Delete \{\}/,
  );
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

test('the same source renders the same swift twice', () => {
  assert.deepEqual(renderSwift(SAMPLE), renderSwift(SAMPLE));
});
