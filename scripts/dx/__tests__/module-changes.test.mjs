import assert from 'node:assert';
import { execFileSync, spawnSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { after, before, describe, it } from 'node:test';
import { fileURLToPath } from 'node:url';
import { changesFrom, moduleOf, fixesOf, spreadOf, togetherIn } from '../module-changes.mjs';

const SCRIPT = fileURLToPath(new URL('../module-changes.mjs', import.meta.url));

function change(kind, ...modules) {
  return { kind, modules };
}

describe('the module a file belongs to', () => {
  it('names the module in each app', () => {
    assert.equal(moduleOf('apps/api/search/internal/domain/rank.go'), 'api:search');
    assert.equal(moduleOf('apps/api/shared/clock/clock.go'), 'api:shared/clock');
    assert.equal(moduleOf('apps/web/src/features/search/core/a.ts'), 'web:features/search');
    assert.equal(moduleOf('apps/web/src/web/wiring/mount.tsx'), 'web:web');
    assert.equal(
      moduleOf('apps/ios/AltuneKit/Sources/AltuneSearch/Core/A.swift'),
      'ios:AltuneSearch',
    );
  });

  it('leaves out tests, generated files and code outside a module', () => {
    for (const file of [
      'apps/api/search/internal/domain/rank_test.go',
      'apps/api/search/searchtest/builders.go',
      'apps/api/cmd/api/main.go',
      'apps/api/openapi.json',
      'apps/web/src/features/search/__tests__/a.test.ts',
      'apps/web/src/shared/failure/core/codes.generated.ts',
      'apps/ios/AltuneKit/Sources/AltuneSearchTesting/Fake.swift',
      'scripts/check/run.sh',
    ]) {
      assert.equal(moduleOf(file), null, file);
    }
  });
});

describe('the spread of features', () => {
  it('counts modules per app and ignores other kinds of change', () => {
    const changes = [
      change('feat', 'web:a'),
      change('feat', 'api:x', 'web:a', 'web:b', 'web:c'),
      change('feat', 'web:a', 'web:b'),
      change('refactor', 'web:a', 'web:b', 'web:c', 'web:d'),
    ];
    assert.deepEqual(spreadOf(changes, 'web'), {
      features: 3,
      middle: 2,
      worstTenth: 3,
      inOneModule: 1,
    });
    assert.equal(spreadOf(changes, 'ios'), null);
  });
});

describe('modules that change together', () => {
  it('reports a pair of one app seen three times, as a share of the rarer one', () => {
    const changes = [
      ...[1, 2, 3].map(() => change('feat', 'api:x', 'web:a', 'web:b')),
      change('feat', 'web:a'),
      change('feat', 'web:b', 'web:c'),
    ];
    assert.deepEqual(togetherIn(changes), [{ pair: 'web:a + web:b', count: 3, share: 0.75 }]);
  });

  it('leaves out a sweep over many modules', () => {
    const many = Array.from({ length: 9 }, (_, index) => `web:m${index}`);
    assert.deepEqual(togetherIn([1, 2, 3].map(() => change('refactor', ...many))), []);
  });
});

describe('the fixes of a module', () => {
  it('counts fixes apart from every other kind of change', () => {
    const changes = [
      change('feat', 'web:a', 'web:b'),
      change('fix', 'web:a'),
      change('refactor', 'web:a'),
    ];
    assert.deepEqual(fixesOf(changes), [
      { name: 'web:a', fixes: 1, others: 2 },
      { name: 'web:b', fixes: 0, others: 1 },
    ]);
  });
});

describe('module-changes.mjs', () => {
  let repo;
  const git = (...args) => execFileSync('git', args, { cwd: repo, encoding: 'utf8' });
  const run = (...args) => spawnSync('node', [SCRIPT, ...args], { cwd: repo, encoding: 'utf8' });
  before(() => {
    repo = mkdtempSync(join(tmpdir(), 'module-changes-'));
    git('init', '-q', '-b', 'main');
    git('config', 'user.name', 't');
    git('config', 'user.email', 't@example.com');
    const file = join(repo, 'apps/web/src/features/cart/core/a.ts');
    mkdirSync(dirname(file), { recursive: true });
    writeFileSync(file, 'one\n');
    git('add', '-A');
    git('commit', '-q', '-m', 'feat(cart): add a cart');
    git('checkout', '-q', '-b', 'side');
    writeFileSync(file, 'two\n');
    git('commit', '-q', '-am', 'wip');
    git('checkout', '-q', 'main');
    git('merge', '-q', '--no-ff', 'side', '-m', "Merge pull request 'fix(cart): count' (#2)");
  });
  after(() => rmSync(repo, { recursive: true, force: true }));

  it('reads each merge as one change, named by its title', () => {
    const log = git('log', 'main', '--first-parent', '-m', '--name-only', '--format=%x1e%h%x1f%s');
    assert.deepEqual(
      changesFrom(log).map(({ kind, modules }) => [kind, modules]),
      [
        ['fix', ['web:features/cart']],
        ['feat', ['web:features/cart']],
      ],
    );
  });

  it('prints the numbers of one module', () => {
    const ran = run('--ref', 'main', '--module', 'web:features/cart');
    assert.equal(ran.status, 0, ran.stderr);
    assert.match(ran.stdout, /web: middle 1 modules, worst tenth 1, 1 of 1 stayed in one module/);
    assert.match(ran.stdout, /web:features\/cart: 1 fixes, 1 other changes/);
  });

  it('refuses an unknown option and an unknown ref', () => {
    assert.equal(run('--nope', 'x').status, 2);
    assert.equal(run('--since').status, 2);
    const ran = run('--ref', 'no-such-ref');
    assert.equal(ran.status, 2);
    assert.match(ran.stderr, /git log failed/);
  });
});
