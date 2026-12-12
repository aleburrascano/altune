import assert from 'node:assert/strict';
import { test } from 'node:test';
import { parseSource } from '../src/source.mjs';
import { sourceFilter, usageProblems } from '../src/usage.mjs';

const ENTRIES = parseSource([
  {
    area: 'library',
    text: JSON.stringify({
      'library.delete.confirm.title': { text: 'Delete {t}?', args: { t: 'string' } },
      'library.delete.action': 'Delete',
      'library.lyrics.hint': { text: 'Seeks', platforms: ['ios'], why: 'VoiceOver only' },
      'library.working.status': { text: 'Working', platforms: ['web'], why: 'web only' },
    }),
  },
]);

const WEB =
  'strings.library.delete.confirm.title({ t });\nstrings.library.delete.action;\nstrings.library.working.status;';
const IOS =
  'Text(Strings.Library.Delete.Confirm.title(t: x))\nButton(Strings.Library.Delete.action) {}\nText(Strings.Library.Lyrics.hint)';

function problems(web, ios) {
  return usageProblems(ENTRIES, [
    { platform: 'web', text: web },
    { platform: 'ios', text: ios },
  ]);
}

test('keys used as declared on each platform have no problem', () => {
  assert.deepEqual(problems(WEB, IOS), []);
});

test('a key used by neither platform is unused', () => {
  const found = problems(
    WEB.replace('strings.library.delete.action;', ''),
    IOS.replace('Strings.Library.Delete.action', 'x'),
  );
  assert.equal(found.length, 1);
  assert.match(found[0], /library\.delete\.action: unused/);
});

test('a key one platform lacks fails unless it is marked', () => {
  const found = problems(WEB, IOS.replace('Button(Strings.Library.Delete.action) {}', ''));
  assert.match(found.join('\n'), /library\.delete\.action: only web uses it; use it on ios/);
});

test('a key marked for one platform fails when the other uses it, or when it does not use it', () => {
  assert.match(
    problems(`${WEB}\nstrings.library.lyrics.hint;`, IOS).join('\n'),
    /library\.lyrics\.hint: marked for ios but used by web and ios/,
  );
  assert.match(
    problems(WEB, IOS.replace('Text(Strings.Library.Lyrics.hint)', '')).join('\n'),
    /library\.lyrics\.hint: unused/,
  );
});

test('a longer name that starts with the key does not count as a use', () => {
  const found = problems(
    WEB.replace('strings.library.delete.action;', 'strings.library.delete.actionLater;'),
    IOS,
  );
  assert.match(found.join('\n'), /library\.delete\.action: only ios uses it/);
});

test('an alias is not a use, which is why the ast-grep rule bans it', () => {
  const found = problems(
    WEB.replace('strings.library.delete.action;', 'const s = strings; s.library.delete.action;'),
    IOS,
  );
  assert.match(found.join('\n'), /library\.delete\.action: only ios uses it/);
});

test('tests, generated files and fakes are not uses', () => {
  assert.equal(sourceFilter('web', 'features/a/view/A.tsx'), true);
  assert.equal(sourceFilter('web', 'features/a/__tests__/A.test.tsx'), false);
  assert.equal(sourceFilter('web', 'generated/strings.ts'), false);
  assert.equal(sourceFilter('web', 'features/a/view/A.css'), false);
  assert.equal(sourceFilter('ios', 'Altune/Screens/Library/LibraryScreen.swift'), true);
  assert.equal(sourceFilter('ios', 'AltuneKit/Sources/AltuneStrings/Strings.swift'), false);
  assert.equal(sourceFilter('ios', 'AltuneKit/Tests/AltuneAuthTests/A.swift'), false);
  assert.equal(sourceFilter('ios', 'AltuneTests/Captures/A.swift'), false);
  assert.equal(sourceFilter('ios', 'AltuneKit/Sources/AltuneAuthTesting/A.swift'), false);
  assert.equal(sourceFilter('ios', 'AltuneKit/.build/x/A.swift'), false);
});
