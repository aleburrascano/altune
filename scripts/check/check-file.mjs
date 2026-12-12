import { execFileSync, spawnSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join, relative, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const MISE_MISSING = 3;
const MAX_REPORTED_PER_FILE = 20;
const ERROR = 2;

const CHECKS = { eslint: eslintFindings, prettier: prettierFindings };

const USAGE = `usage: node scripts/check/check-file.mjs <${Object.keys(CHECKS).join('|')}> <js-project-dir> <file>... | --files-from <list-file>`;

function fileArguments(rest) {
  if (rest[0] === '--files-from') {
    if (rest.length !== 2) return [];
    return readFileSync(rest[1], 'utf8').split('\n').filter(Boolean);
  }
  return rest;
}

const [checkName, projectArg, ...rest] = process.argv.slice(2);
const fileArgs = fileArguments(rest);
if (!Object.hasOwn(CHECKS, checkName ?? '') || !projectArg || fileArgs.length === 0) {
  console.error(USAGE);
  process.exit(2);
}
const projectDir = resolve(projectArg);
const files = fileArgs.map((file) => resolve(file));
const requireFromProject = createRequire(join(projectDir, 'package.json'));

const shownPath = (file) => relative(process.cwd(), file);

function load(name) {
  try {
    return requireFromProject(name);
  } catch (error) {
    if (error.code !== 'MODULE_NOT_FOUND') throw error;
    return null;
  }
}

function committedSource(file) {
  try {
    return execFileSync('git', ['show', `HEAD:./${relative(projectDir, file)}`], {
      cwd: projectDir,
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore'],
      maxBuffer: 64 << 20,
    });
  } catch {
    return null;
  }
}

const findingKey = (message) => `${message.ruleId}\0${message.message}`;

function withoutCommitted(now, before) {
  const left = new Map();
  for (const message of before)
    left.set(findingKey(message), (left.get(findingKey(message)) ?? 0) + 1);
  return now.filter((message) => {
    const count = left.get(findingKey(message)) ?? 0;
    if (count === 0) return true;
    left.set(findingKey(message), count - 1);
    return false;
  });
}

const errorsOf = (result) => result.messages.filter((m) => m.fatal || m.severity === ERROR);

async function eslintFindings() {
  const eslintModule = load('eslint');
  if (!eslintModule) {
    return { missing: `eslint is not installed in ${shownPath(projectDir)}/node_modules` };
  }
  const tsPlugin = load('@typescript-eslint/eslint-plugin');
  const untyped = tsPlugin?.configs['flat/disable-type-checked'];
  const eslint = new eslintModule.ESLint({
    cwd: projectDir,
    ...(untyped && { overrideConfig: untyped }),
  });
  const linted = [];
  for (const file of files) {
    if (!(await eslint.isPathIgnored(file))) linted.push(file);
  }
  if (linted.length === 0) return { findings: [] };
  const findings = [];
  for (const result of await eslint.lintFiles(linted)) {
    let errors = errorsOf(result);
    const before = errors.length > 0 ? committedSource(result.filePath) : null;
    if (before !== null) {
      const [old] = await eslint.lintText(before, { filePath: result.filePath });
      errors = withoutCommitted(errors, errorsOf(old));
    }
    const shown = shownPath(result.filePath);
    for (const m of errors) {
      findings.push({
        shown,
        text: `${shown}:${m.line ?? 0}:${m.column ?? 0}  ${m.message}  (${m.ruleId ?? 'parse'})`,
      });
    }
  }
  return { findings };
}

const MISE_RUN = join(dirname(fileURLToPath(import.meta.url)), 'mise-run.sh');

function resolveBiome() {
  const res = spawnSync('bash', [MISE_RUN, 'which', 'biome'], { encoding: 'utf8' });
  if (res.error?.code === 'ENOENT' || res.status === MISE_MISSING) {
    return { missing: true, detail: String(res.stderr || '').trim() };
  }
  const bin = String(res.stdout || '').trim();
  if (res.status !== 0 || !bin) {
    return { missing: true, detail: String(res.stderr || '').trim() };
  }
  return { bin };
}

function biomeFormatCheck(bin, file, source) {
  const res = spawnSync(bin, ['format', `--stdin-file-path=${file}`], {
    input: source,
    encoding: 'utf8',
  });
  if (res.error?.code === 'ENOENT') {
    return { missing: true, detail: res.error.message };
  }
  if (res.status !== 0) return { error: String(res.stderr || res.stdout).split('\n')[0] };
  return { formatted: res.stdout === source };
}

async function prettierFindings() {
  const resolved = resolveBiome();
  if (resolved.missing) {
    return {
      missing: resolved.detail || 'mise-run.sh could not run biome',
      hint: 'Run: mise install',
    };
  }
  const batch = spawnSync(resolved.bin, ['format', ...files], { encoding: 'utf8' });
  if (batch.status === 0) return { findings: [] };
  const findings = [];
  for (const file of files) {
    const shown = shownPath(file);
    const source = readFileSync(file, 'utf8');
    const current = biomeFormatCheck(resolved.bin, file, source);
    if (current.missing) {
      return {
        missing: current.detail || 'mise-run.sh could not run biome',
        hint: 'Run: mise install',
      };
    }
    if (current.error) {
      findings.push({ shown, text: `${shown}: Biome cannot parse it: ${current.error}` });
      continue;
    }
    if (current.formatted) continue;
    const before = committedSource(file);
    if (before !== null) {
      const prev = biomeFormatCheck(resolved.bin, file, before);
      if (prev.formatted === false) continue;
    }
    const generated = /(^|\/)generated\/|\.generated\./.test(shown);
    findings.push({
      shown,
      text: generated
        ? `${shown}: is generated and no longer matches its generator, so do not format it by hand; regenerate it with the command the stale-output check prints (see scripts/check/README.md, "Before you push")`
        : `${shown}: not Biome-formatted. Fix: biome format --write ${shown}`,
    });
  }
  return { findings };
}

const { findings = [], missing, hint } = await CHECKS[checkName]();

if (missing) {
  console.error(
    `${missing}. ${hint ?? `Run: bash scripts/runner/worktree-deps.sh ${shownPath(projectDir)}`}`,
  );
  process.exit(3);
}
if (findings.length > 0) {
  const perFile = new Map();
  for (const { shown, text } of findings) perFile.set(shown, [...(perFile.get(shown) ?? []), text]);
  for (const [shown, lines] of perFile) {
    console.error(lines.slice(0, MAX_REPORTED_PER_FILE).join('\n'));
    if (lines.length > MAX_REPORTED_PER_FILE)
      console.error(`${shown}: ...and ${lines.length - MAX_REPORTED_PER_FILE} more`);
  }
  process.exit(1);
}
