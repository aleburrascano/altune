#!/usr/bin/env node
import { dirname, join, resolve as resolvePath } from 'node:path';
import { fileURLToPath } from 'node:url';
import { createContext, readConfig } from './context.mjs';
import { draft } from './draft.mjs';
import { Unreadable } from './files.mjs';
import { loadFeatures } from './model.mjs';
import { lines, redList, summary, todo } from './report.mjs';
import { resolve } from './resolve.mjs';

const usage = `usage: cli.mjs [--root <dir>] [--only <id> | --todo <id> | --report]
       cli.mjs --validate <dir> [--config <file>]
       cli.mjs --draft <dir> [--root <dir>]
  no mode        checks every feature file: each name a feature declares exists and is wired on each platform it is present on, and every screen, event, route, error code, string, case, SLO and icon has an owner; exit 0 pass, 1 a rule is broken
  --only <id>    the same for one feature, without the owner checks
  --todo <id>    lists what one feature still misses, exit 1 when it misses anything
  --report       prints the red list of every feature and exits 0
  --validate     checks only that each file in <dir> is a well-formed feature file; the config defaults to <dir>/../catalog.config.json
  --draft        writes the feature files named in the seed into <dir>, and never overwrites a file
  exit 2: a usage error, or a tree or tool that could not be read, so nothing was checked`;

function fail(message, code) {
  console.error(message);
  process.exit(code);
}

function parseArgs(argv) {
  const options = { root: process.cwd() };
  const modes = [];
  for (let i = 0; i < argv.length; i += 1) {
    const arg = argv[i];
    const takesValue = ['--root', '--only', '--todo', '--validate', '--draft', '--config'].includes(
      arg,
    );
    if (takesValue) {
      const value = argv[i + 1];
      if (value === undefined || value.startsWith('--'))
        fail(`cli: ${arg} needs a value\n${usage}`, 2);
      i += 1;
      if (arg === '--root') options.root = resolvePath(value);
      else if (arg === '--config') options.config = resolvePath(value);
      else modes.push([arg.slice(2), value]);
    } else if (arg === '--report') {
      modes.push(['report', true]);
    } else {
      fail(`cli: unknown argument ${arg}\n${usage}`, 2);
    }
  }
  if (modes.length > 1) fail(`cli: choose one mode\n${usage}`, 2);
  return { options, mode: modes[0] ?? ['check', true] };
}

function validate(dir, configFile) {
  const config = readConfig(configFile ?? join(dirname(resolvePath(dir)), 'catalog.config.json'));
  const { features, problems } = loadFeatures(dir, config.platforms);
  if (features.size === 0 && problems.length === 0)
    throw new Unreadable(`${dir} holds no feature file, so nothing was checked`);
  if (problems.length > 0) {
    for (const problem of problems) console.error(problem);
    console.error(`features: ${problems.length} problem(s) in ${dir}`);
    return 1;
  }
  console.log(`features: ${features.size} feature file(s) in ${dir} are well formed`);
  return 0;
}

async function check(options, [mode, value]) {
  const ctx = await createContext(options.root, options.config);
  const { features, problems: shape } = loadFeatures(
    join(options.root, ctx.config.featuresDir),
    ctx.config.platforms,
  );
  if (shape.length > 0) {
    for (const problem of shape) console.error(problem);
    console.error(`features: ${shape.length} problem(s), so no name was resolved`);
    return 1;
  }
  if (features.size === 0)
    throw new Unreadable(`${ctx.config.featuresDir} holds no feature file, so nothing was checked`);
  if ((mode === 'only' || mode === 'todo') && !features.has(value))
    throw new Unreadable(`${ctx.config.featuresDir}/${value}.json does not exist`);

  const all = resolve({ features, kinds: ctx.kinds, platforms: ctx.config.platforms, ctx });
  if (mode === 'report') {
    console.log(redList(all, features));
    console.log(`\n${summary(all, features)}`);
    return 0;
  }
  if (mode === 'todo') {
    const items = todo(all, value);
    console.log(
      items.length > 0 ? `${value} still misses:\n${items.join('\n')}` : `${value} misses nothing`,
    );
    return items.length > 0 ? 1 : 0;
  }
  const problems = mode === 'only' ? all.filter((entry) => entry.feature === value) : all;
  if (problems.length > 0) {
    for (const line of lines(problems)) console.error(line);
    console.error(summary(problems, features));
    return 1;
  }
  console.log(`features: ${features.size} feature(s) are wired and every item has an owner`);
  return 0;
}

async function main() {
  const { options, mode } = parseArgs(process.argv.slice(2));
  const [name, value] = mode;
  if (name === 'validate') return validate(value, options.config);
  if (name === 'draft') {
    const ctx = await createContext(options.root, options.config);
    const result = draft(ctx, resolvePath(value));
    console.log(
      `features: wrote ${result.written.length} file(s) into ${value}, kept ${result.kept.length} that already existed`,
    );
    return 0;
  }
  return check(options, mode);
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  try {
    process.exitCode = await main();
  } catch (err) {
    if (err instanceof Unreadable) fail(`features: ${err.message}`, 2);
    if (err?.name === 'CatalogProblems') fail(err.problems.join('\n'), 2);
    fail(
      `features: an unexpected error stopped the check, so nothing was checked: ${err?.stack ?? err}`,
      2,
    );
  }
}
