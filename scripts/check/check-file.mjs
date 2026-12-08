import { execFileSync } from 'node:child_process';
import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { join, relative, resolve } from 'node:path';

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
  for (const message of before) left.set(findingKey(message), (left.get(findingKey(message)) ?? 0) + 1);
  return now.filter((message) => {
    const count = left.get(findingKey(message)) ?? 0;
    if (count === 0) return true;
    left.set(findingKey(message), count - 1);
    return false;
  });
}

const errorsOf = (result) => result.messages.filter((m) => m.fatal || m.severity === ERROR);

async function eslintFindings() {
  process.env.ESLINT_WITHOUT_TYPES = '1';
  const eslintModule = load('eslint');
  if (!eslintModule) {
    return { missing: `eslint is not installed in ${shownPath(projectDir)}/node_modules` };
  }
  const tsPlugin = load('@typescript-eslint/eslint-plugin');
  const untyped = tsPlugin?.configs['flat/disable-type-checked'];
  const eslint = new eslintModule.ESLint({ cwd: projectDir, ...(untyped && { overrideConfig: untyped }) });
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
      findings.push({ shown, text: `${shown}:${m.line ?? 0}:${m.column ?? 0}  ${m.message}  (${m.ruleId ?? 'parse'})` });
    }
  }
  return { findings };
}

async function prettierFindings() {
  const prettier = load('prettier');
  if (!prettier) {
    return { missing: `prettier is not installed in ${shownPath(projectDir)}/node_modules` };
  }
  const findings = [];
  for (const file of files) {
    const shown = shownPath(file);
    const info = await prettier.getFileInfo(file, { ignorePath: join(projectDir, '.prettierignore') });
    const config = await prettier.resolveConfig(file);
    if (info.ignored || !info.inferredParser || config === null) continue;
    const options = { ...config, filepath: file };
    const formatted = (source) => prettier.check(source, options).catch(() => false);
    try {
      if (await prettier.check(readFileSync(file, 'utf8'), options)) continue;
    } catch (error) {
      findings.push({ shown, text: `${shown}: Prettier cannot parse it: ${String(error.message).split('\n')[0]}` });
      continue;
    }
    const before = committedSource(file);
    if (before !== null && !(await formatted(before))) continue;
    findings.push({
      shown,
      text: `${shown}: not Prettier-formatted. Fix: (cd ${shownPath(projectDir)} && npx prettier --write ${relative(projectDir, file)})`,
    });
  }
  return { findings };
}

const { findings = [], missing } = await CHECKS[checkName]();

if (missing) {
  console.error(`${missing}. Run: bash scripts/runner/worktree-deps.sh ${shownPath(projectDir)}`);
  process.exit(3);
}
if (findings.length > 0) {
  const perFile = new Map();
  for (const { shown, text } of findings) perFile.set(shown, [...(perFile.get(shown) ?? []), text]);
  for (const [shown, lines] of perFile) {
    console.error(lines.slice(0, MAX_REPORTED_PER_FILE).join('\n'));
    if (lines.length > MAX_REPORTED_PER_FILE) console.error(`${shown}: ...and ${lines.length - MAX_REPORTED_PER_FILE} more`);
  }
  process.exit(1);
}
