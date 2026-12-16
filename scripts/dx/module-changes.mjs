#!/usr/bin/env node
import { execFileSync } from 'node:child_process';
import { pathToFileURL } from 'node:url';

const USAGE =
  'usage: module-changes.mjs [--ref <ref>] [--since <date>] [--module <app:module>]   how far each merged change spreads over modules, which modules change together, and how many fixes each module had; a place to look, never a gate; exit 0 printed, 2 usage or git error';
const APPS = [
  {
    app: 'api',
    path: /^apps\/api\/((?:shared|platform)\/[^/]+|(?!cmd\/|scripts\/|migrations\/|deploy\/|_rules\/|checks\/)[^/]+)\//,
  },
  { app: 'web', path: /^apps\/web\/src\/((?:features|shared)\/[^/]+|web)\// },
  { app: 'ios', path: /^apps\/ios\/AltuneKit\/Sources\/([^/]+)\// },
];
const NOT_WRITTEN_BY_HAND = /(?:^|\/)(?:generated|testdata|__snapshots__)\/|\.generated\./;
const TEST =
  /_test\.go$|(?:^|\/)(?:__tests__|contracttest|[a-z]+test)\/|\.test\.|\/Altune[A-Za-z]*Test[A-Za-z]*\//;
const KIND = /\b(feat|fix|refactor|perf)(?:\([^)]*\))?!?:/;
const SWEEP_MODULES = 8;
const MIN_TOGETHER = 3;
const ROWS_SHOWN = 10;
const FIELD = '\u001f';
const RECORD = '\u001e';

export function moduleOf(file) {
  if (NOT_WRITTEN_BY_HAND.test(file) || TEST.test(file)) return null;
  for (const { app, path } of APPS) {
    const found = path.exec(file);
    if (found) return `${app}:${found[1]}`;
  }
  return null;
}

export function changesFrom(log) {
  return log
    .split(RECORD)
    .slice(1)
    .map((record) => {
      const [head, ...files] = record.trim().split('\n');
      const [, subject] = head.split(FIELD);
      const modules = [...new Set(files.map(moduleOf).filter((name) => name !== null))].sort();
      return { kind: KIND.exec(subject)?.[1] ?? 'other', modules };
    })
    .filter(({ modules }) => modules.length > 0);
}

function appOf(module) {
  return module.split(':')[0];
}

function at(sorted, share) {
  return sorted[Math.min(sorted.length - 1, Math.floor(sorted.length * share))];
}

export function spreadOf(changes, app) {
  const counts = changes
    .filter(({ kind }) => kind === 'feat')
    .map(({ modules }) => modules.filter((name) => appOf(name) === app).length)
    .filter((count) => count > 0)
    .sort((a, b) => a - b);
  if (counts.length === 0) return null;
  return {
    features: counts.length,
    middle: at(counts, 0.5),
    worstTenth: at(counts, 0.9),
    inOneModule: counts.filter((count) => count === 1).length,
  };
}

export function togetherIn(changes) {
  const alone = new Map();
  const pairs = new Map();
  for (const { modules } of changes) {
    if (modules.length > SWEEP_MODULES) continue;
    for (const [index, name] of modules.entries()) {
      alone.set(name, (alone.get(name) ?? 0) + 1);
      for (const other of modules.slice(index + 1)) {
        if (appOf(other) !== appOf(name)) continue;
        const pair = `${name} + ${other}`;
        pairs.set(pair, (pairs.get(pair) ?? 0) + 1);
      }
    }
  }
  return [...pairs]
    .filter(([, count]) => count >= MIN_TOGETHER)
    .map(([pair, count]) => {
      const least = Math.min(...pair.split(' + ').map((name) => alone.get(name)));
      return { pair, count, share: count / least };
    })
    .sort((a, b) => b.share - a.share || b.count - a.count);
}

export function fixesOf(changes) {
  const perModule = new Map();
  for (const { kind, modules } of changes) {
    for (const name of modules) {
      const seen = perModule.get(name) ?? { fixes: 0, others: 0 };
      if (kind === 'fix') seen.fixes += 1;
      else seen.others += 1;
      perModule.set(name, seen);
    }
  }
  return [...perModule]
    .map(([name, seen]) => ({ name, ...seen }))
    .sort((a, b) => b.fixes - a.fixes || a.others - b.others);
}

function percent(share) {
  return `${Math.round(share * 100)}%`;
}

export function reportOn(changes, only) {
  const lines = [`${changes.length} merged changes touched a module`, '', 'Spread of a feature'];
  for (const { app } of APPS) {
    const spread = spreadOf(changes, app);
    if (spread === null) continue;
    lines.push(
      `  ${app}: middle ${spread.middle} modules, worst tenth ${spread.worstTenth}, ${spread.inOneModule} of ${spread.features} stayed in one module`,
    );
  }
  const wanted = (text) => only === undefined || text.split(' + ').includes(only);
  lines.push('', `Change together (sweeps over ${SWEEP_MODULES} modules left out)`);
  for (const { pair, count, share } of togetherIn(changes)
    .filter(({ pair }) => wanted(pair))
    .slice(0, ROWS_SHOWN)) {
    lines.push(`  ${pair}: ${count} times, ${percent(share)} of the rarer one's changes`);
  }
  lines.push('', 'Fixes beside other changes');
  for (const { name, fixes, others } of fixesOf(changes)
    .filter(({ name, fixes }) => wanted(name) && (only !== undefined || fixes > 0))
    .slice(0, ROWS_SHOWN)) {
    lines.push(`  ${name}: ${fixes} fixes, ${others} other changes`);
  }
  return lines.join('\n');
}

function optionsFrom(args) {
  const options = { ref: 'origin/main', since: '90 days ago' };
  for (let index = 0; index < args.length; index += 2) {
    const name = /^--(ref|since|module)$/.exec(args[index])?.[1];
    const value = args[index + 1];
    if (name === undefined || value === undefined || value.startsWith('-')) return null;
    options[name] = value;
  }
  return options;
}

function main(args) {
  const options = optionsFrom(args);
  if (options === null) {
    console.error(USAGE);
    return 2;
  }
  let log;
  try {
    log = execFileSync(
      'git',
      [
        'log',
        options.ref,
        '--first-parent',
        '-m',
        '--name-only',
        `--since=${options.since}`,
        '--format=%x1e%h%x1f%s',
        '--',
      ],
      { encoding: 'utf8', maxBuffer: 1 << 28, stdio: ['ignore', 'pipe', 'pipe'] },
    );
  } catch (error) {
    console.error(
      `module-changes: git log failed: ${String(error.stderr ?? error.message).trim()}`,
    );
    return 2;
  }
  console.log(reportOn(changesFrom(log), options.module));
  return 0;
}

if (import.meta.url === pathToFileURL(process.argv[1] ?? '').href) {
  process.exitCode = main(process.argv.slice(2));
}
