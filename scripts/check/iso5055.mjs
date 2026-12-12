#!/usr/bin/env node
import { execFileSync } from 'node:child_process';
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { homedir } from 'node:os';
import { join } from 'node:path';

const usage =
  "usage: iso5055.mjs [--report]   run from the repo root: holds scripts/check/iso5055/ (cwe-5055.csv, map.csv, README.md) in step with the lint configs: both CSVs well formed, every map row's rule enabled in its tool's config (a candidate row's rule still off), and the README coverage lines and Gaps list equal to what the map computes; --report prints the coverage lines only; exit 0 pass, 1 fail, 2 usage or unreadable file";
const args = process.argv.slice(2);
if (args.length > 1 || (args.length === 1 && args[0] !== '--report')) {
  console.error(usage);
  process.exit(2);
}

const DIR = 'scripts/check/iso5055';
const AST_GREP_RULES = 'tools/ast-grep/rules';
const MEASURES = ['reliability', 'maintainability', 'security', 'performance_efficiency'];
const LANGUAGES = ['go', 'ts', 'swift'];
const TOOLS = ['golangci', 'eslint', 'biome', 'swiftlint', 'ast-grep', 'repo-check'];
const CONFIG = {
  golangci: 'apps/api/.golangci.strict.yml',
  eslint: 'apps/web/eslint.config.js',
  biome: 'biome.json',
  swiftlint: 'apps/ios/.swiftlint.yml',
};
const problems = [];

function fail(message) {
  problems.push(message);
}

function read(path) {
  try {
    return readFileSync(path, 'utf8');
  } catch (err) {
    console.error(`iso5055: cannot read ${path} (${err.code}), so nothing was checked`);
    process.exit(2);
  }
}

function parseCsv(path) {
  const rows = [];
  let row = [];
  let field = '';
  let quoted = false;
  const text = read(path);
  for (let i = 0; i < text.length; i += 1) {
    const ch = text[i];
    if (quoted) {
      if (ch === '"' && text[i + 1] === '"') {
        field += '"';
        i += 1;
      } else if (ch === '"') {
        quoted = false;
      } else {
        field += ch;
      }
    } else if (ch === '"') {
      quoted = true;
    } else if (ch === ',') {
      row.push(field);
      field = '';
    } else if (ch === '\n') {
      row.push(field);
      rows.push(row);
      row = [];
      field = '';
    } else {
      field += ch;
    }
  }
  if (quoted || field !== '' || row.length > 0)
    fail(`${path}: the file must end with a newline and have no open quote`);
  return rows;
}

function table(path, header) {
  const [first, ...rows] = parseCsv(path);
  if (!first || first.join(',') !== header.join(',')) {
    fail(`${path}: the header must be exactly ${header.join(',')}`);
    return [];
  }
  return rows.flatMap((cells, index) => {
    if (cells.length !== header.length) {
      fail(`${path}:${index + 2} has ${cells.length} columns, want ${header.length}`);
      return [];
    }
    return [Object.fromEntries(header.map((name, at) => [name, cells[at]]))];
  });
}

function loadCwes() {
  const path = `${DIR}/cwe-5055.csv`;
  const rows = table(path, ['cwe_id', 'name', 'measure', 'languages']);
  const seen = new Set();
  const languagesOf = new Map();
  for (const row of rows) {
    const at = `${path}: CWE-${row.cwe_id} ${row.measure}`;
    if (!/^[1-9]\d*$/.test(row.cwe_id)) fail(`${path}: cwe_id '${row.cwe_id}' is not a number`);
    if (row.name.trim() === '') fail(`${at} has no name`);
    if (!MEASURES.includes(row.measure))
      fail(`${at}: measure must be one of ${MEASURES.join(', ')}`);
    const key = `${row.cwe_id}/${row.measure}`;
    if (seen.has(key)) fail(`${at} is listed twice`);
    seen.add(key);
    const languages = row.languages === 'none' ? [] : row.languages.split(';');
    if (
      languages.some((lang) => !LANGUAGES.includes(lang)) ||
      new Set(languages).size !== languages.length
    ) {
      fail(`${at}: languages must be none or ; joined unique values of ${LANGUAGES.join(', ')}`);
    }
    const before = languagesOf.get(row.cwe_id);
    if (before !== undefined && before !== row.languages)
      fail(`${at}: languages '${row.languages}' differ from '${before}' in another measure`);
    languagesOf.set(row.cwe_id, row.languages);
  }
  return { rows, languagesOf };
}

function section(text, header) {
  const lines = text.split('\n');
  const start = lines.findIndex((line) => header.test(line));
  if (start < 0) return [];
  const indent = lines[start].search(/\S/);
  const body = [];
  for (const line of lines.slice(start + 1)) {
    if (line.trim() !== '' && line.search(/\S/) <= indent) break;
    body.push(line);
  }
  return body;
}

function listAfter(text, header) {
  return section(text, header)
    .map((line) => line.trim())
    .filter((line) => line.startsWith('- '))
    .map((line) =>
      line
        .slice(2)
        .replace(/^name:\s*/, '')
        .replace(/^['"]|['"]$/g, ''),
    );
}

function escapeRegex(text) {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

function silencedEverywhere(text, linter) {
  const entries = [];
  for (const line of section(text, /^ {4}rules:\s*$/)) {
    if (/^ {6}- /.test(line)) entries.push([]);
    entries.at(-1)?.push(line);
  }
  return entries.some((lines) => {
    const body = lines.join('\n');
    const names = new RegExp(
      `(^|\\s)(- )?${escapeRegex(linter)}\\s*$|linters:\\s*\\[[^\\]]*\\b${escapeRegex(linter)}\\b`,
      'm',
    ).test(body);
    const scoped = [
      ...body.matchAll(/^\s+(?:- )?(?:path|path-except|text|source):\s*['"]?([^\n'"]*)['"]?\s*$/gm),
    ].some((match) => !/^(\.\*|\.\+|\.|\^|\$)?$/.test(match[1].trim()));
    return names && !scoped;
  });
}

function reviveRuleSwitchedOff(text, sub) {
  const lines = section(text, /^ {4}revive:\s*$/);
  const start = lines.findIndex((line) =>
    new RegExp(`- name:\\s*${escapeRegex(sub)}\\s*$`).test(line),
  );
  if (start < 0) return false;
  const next = lines.findIndex((line, at) => at > start && /- name:/.test(line));
  return lines
    .slice(start + 1, next < 0 ? undefined : next)
    .some((line) => /^\s+(disabled:\s*true|severity:\s*(warning|off|ignore))/.test(line));
}

function golangciOn(rule, text) {
  const [linter, sub] = rule.split(':');
  const enabled = listAfter(text, /^ {2}enable:\s*$/);
  const disabled = listAfter(text, /^ {2}disable:\s*$/);
  const settings = (name) => section(text, new RegExp(`^    ${name}:\\s*$`)).join('\n');
  const on = (name) => enabled.includes(name) && !disabled.includes(name);
  if (linter === 'ruleguard') {
    const rules = readdirSync('apps/api/_rules').filter((file) => file.endsWith('.rules'));
    const defined = rules.some((file) =>
      new RegExp(`^func ${escapeRegex(sub)}\\(`, 'm').test(read(`apps/api/_rules/${file}`)),
    );
    return on('gocritic') && /^ {10}rules: /m.test(text) && defined;
  }
  if (!on(linter) || silencedEverywhere(text, linter)) return false;
  if (linter === 'gosec') {
    const gosec = settings('gosec');
    return (
      listAfter(gosec, /^ {6}includes:\s*$/).includes(sub) &&
      !listAfter(gosec, /^ {6}excludes:\s*$/).includes(sub)
    );
  }
  if (linter === 'govet') return !listAfter(settings('govet'), /^ {6}disable:\s*$/).includes(sub);
  if (linter === 'staticcheck') return !new RegExp(`['"]-${escapeRegex(sub)}['"]`).test(text);
  if (linter === 'revive')
    return (
      listAfter(settings('revive'), /^ {6}rules:\s*$/).includes(sub) &&
      !reviveRuleSwitchedOff(text, sub)
    );
  if (linter === 'forbidigo') {
    const dotThatMayBeEscaped = escapeRegex(sub).replaceAll('\\.', '\\\\?\\.');
    return new RegExp(`- pattern: .*${dotThatMayBeEscaped}`).test(settings('forbidigo'));
  }
  return true;
}

function eslintOn(rule, text) {
  const key = new RegExp(
    `(?<![\\w/@-])['"]?${escapeRegex(rule)}['"]?\\s*:\\s*(?:\\[\\s*)?['"]?(\\w+)['"]?`,
    'g',
  );
  const severities = [...text.matchAll(key)].map((match) => match[1]);
  return (
    severities.length > 0 &&
    severities.every((severity) => severity === 'error' || severity === '2')
  );
}

function biomeOn(rule, text) {
  const [group, name] = rule.split('/');
  let config;
  try {
    config = JSON.parse(text);
  } catch (err) {
    fail(`${CONFIG.biome} is not valid JSON: ${err.message}`);
    return false;
  }
  const levelIn = (linter) => {
    const value = linter?.rules?.[group]?.[name];
    return typeof value === 'object' && value !== null ? value.level : value;
  };
  const switchedOff = (config.overrides ?? []).some(
    (entry) =>
      entry.linter?.enabled === false ||
      entry.linter?.rules?.[group] === 'off' ||
      levelIn(entry.linter) === 'off',
  );
  const level = levelIn(config.linter);
  return !switchedOff && typeof level === 'string' && level !== 'off';
}

function swiftlintBinary() {
  const pin = read('apps/ios/scripts/swiftlint.pin').match(/^swiftlint_version=(\S+)$/m);
  if (!pin) return null;
  const cache =
    process.env.SWIFTLINT_CACHE ??
    join(process.env.XDG_CACHE_HOME ?? join(homedir(), '.cache'), 'altune/swiftlint');
  const bin = join(cache, pin[1], 'swiftlint');
  return existsSync(bin) ? bin : null;
}

let swiftlintTable;
function swiftlintEnabledByTool(id) {
  if (swiftlintTable === undefined) {
    const bin = swiftlintBinary();
    swiftlintTable = null;
    if (bin) {
      let out;
      try {
        out = execFileSync(bin, ['rules', '--config', CONFIG.swiftlint], {
          encoding: 'utf8',
          maxBuffer: 1 << 26,
        });
      } catch (err) {
        console.error(
          `iso5055: ${bin} rules failed (${err.message.split('\n')[0]}), so nothing was checked`,
        );
        process.exit(2);
      }
      swiftlintTable = new Map(
        out
          .split('\n')
          .map((line) => line.split('|').map((cell) => cell.trim()))
          .filter((cells) => cells.length > 5)
          .map((cells) => [cells[1], cells[4] === 'yes']),
      );
    }
  }
  return swiftlintTable?.get(id);
}

function swiftlintOn(rule, text) {
  const isDefault = rule.startsWith('default:');
  const id = rule.replace(/^default:/, '');
  const byText = isDefault
    ? !listAfter(text, /^disabled_rules:/).includes(id)
    : listAfter(text, /^opt_in_rules:/).includes(id);
  const byTool = swiftlintEnabledByTool(id);
  if (byTool !== undefined && byTool !== byText)
    fail(
      `swiftlint: ${id} is ${byTool ? 'on' : 'off'} by 'swiftlint rules' but the map row reads the config as ${byText ? 'on' : 'off'}; tag a built-in rule 'default:<id>' and an opt-in rule plain`,
    );
  return byText;
}

function astGrepOn(rule) {
  if (
    !new RegExp(
      `^ruleDirs:\\s*\\n(\\s+- .*\\n)*\\s+- ${escapeRegex(AST_GREP_RULES)}\\s*$`,
      'm',
    ).test(read('sgconfig.yml'))
  )
    return false;
  return readdirSync(AST_GREP_RULES)
    .filter((file) => file.endsWith('.yml'))
    .flatMap((file) => read(`${AST_GREP_RULES}/${file}`).split(/^---\s*$/m))
    .some(
      (doc) =>
        new RegExp(`^id: ${escapeRegex(rule)}\\s*$`, 'm').test(doc) &&
        /^severity: error\s*$/m.test(doc),
    );
}

function repoCheckOn(rule) {
  const path = rule.includes('/')
    ? rule.replace(/\/([^/]+)$/, '/checks/$1.sh')
    : `scripts/check/checks/${rule}.sh`;
  if (!existsSync(path)) return false;
  return /^export tiers="[^"]*\bci\b[^"]*"/m.test(read(path));
}

const configs = {};
function configText(tool) {
  configs[tool] ??= read(CONFIG[tool]);
  return configs[tool];
}

function ruleOn(tool, rule) {
  if (tool === 'golangci') return golangciOn(rule, configText(tool));
  if (tool === 'eslint') return eslintOn(rule, configText(tool));
  if (tool === 'biome') return biomeOn(rule, configText(tool));
  if (tool === 'swiftlint') return swiftlintOn(rule, configText(tool));
  if (tool === 'ast-grep') return astGrepOn(rule);
  return repoCheckOn(rule);
}

function loadMap(languagesOf) {
  const path = `${DIR}/map.csv`;
  const rows = table(path, ['cwe_id', 'language', 'status', 'tool', 'rule', 'basis', 'source']);
  const seen = new Set();
  const verified = new Map();
  for (const [index, row] of rows.entries()) {
    const at = `${path}:${index + 2} (CWE-${row.cwe_id} ${row.language} ${row.tool} ${row.rule})`;
    const applicable = languagesOf.get(row.cwe_id);
    if (applicable === undefined) {
      fail(`${at}: CWE-${row.cwe_id} is not in cwe-5055.csv`);
      continue;
    }
    if (!applicable.split(';').includes(row.language)) {
      fail(
        `${at}: ${row.language} is not an applicable language of CWE-${row.cwe_id} (${applicable}); change the languages column first`,
      );
      continue;
    }
    if (!['enabled', 'candidate'].includes(row.status)) {
      fail(`${at}: status must be enabled or candidate`);
      continue;
    }
    if (!TOOLS.includes(row.tool)) {
      fail(`${at}: tool must be one of ${TOOLS.join(', ')}`);
      continue;
    }
    if (!['metadata', 'semantic'].includes(row.basis)) {
      fail(
        `${at}: basis must be metadata (the tool's own metadata names this CWE) or semantic (judged from the rule's documentation)`,
      );
      continue;
    }
    if (!/^https:\/\/\S+$/.test(row.source) && !existsSync(row.source)) {
      fail(`${at}: source must be an https URL or a path that exists in the repo`);
      continue;
    }
    const key = [row.cwe_id, row.language, row.tool, row.rule].join('/');
    if (seen.has(key)) {
      fail(`${at} is listed twice`);
      continue;
    }
    seen.add(key);
    if (row.rule === '') {
      fail(`${at} has no rule`);
      continue;
    }
    const on = ruleOn(row.tool, row.rule);
    if (row.status === 'enabled' && !on)
      fail(
        `${at} is mapped as enabled, but the rule is disabled or missing in ${CONFIG[row.tool] ?? row.tool}: turn it on, or mark the row candidate`,
      );
    if (row.status === 'candidate' && on)
      fail(
        `${at} is mapped as a candidate, but the rule is now on in ${CONFIG[row.tool] ?? row.tool}: mark the row enabled`,
      );
    verified.set(key, row);
  }
  return [...verified.values()];
}

function coverage(cwes, map) {
  const covered = new Set(
    map.filter((row) => row.status === 'enabled').map((row) => `${row.cwe_id}/${row.language}`),
  );
  const counts = Object.fromEntries(
    MEASURES.map((name) => [name, { mapped: 0, unmapped: 0, na: 0 }]),
  );
  const unmapped = new Set();
  for (const row of cwes.rows) {
    const languages = row.languages === 'none' ? [] : row.languages.split(';');
    const tally = counts[row.measure];
    if (!tally) continue;
    if (languages.length === 0) tally.na += 1;
    else if (languages.every((lang) => covered.has(`${row.cwe_id}/${lang}`))) tally.mapped += 1;
    else {
      tally.unmapped += 1;
      unmapped.add(row.cwe_id);
    }
  }
  const lines = MEASURES.map(
    (name) =>
      `${name}: mapped ${counts[name].mapped}, unmapped ${counts[name].unmapped}, n/a ${counts[name].na}`,
  );
  return { lines, unmapped };
}

function checkReadme({ lines, unmapped }, cwes) {
  const path = `${DIR}/README.md`;
  const text = read(path);
  for (const line of lines) {
    if (!text.split('\n').includes(line))
      fail(
        `${path}: the coverage line '${line}' is missing or stale; run node scripts/check/iso5055.mjs --report and paste it`,
      );
  }
  const gaps = text.split(/^## /m).find((part) => part.startsWith('Gaps'));
  if (gaps === undefined)
    return fail(`${path}: it needs a '## Gaps' section naming every unmapped CWE`);
  const named = new Set([...gaps.matchAll(/CWE-(\d+)/g)].map((match) => match[1]));
  const known = new Set(cwes.rows.map((row) => row.cwe_id));
  for (const id of unmapped)
    if (!named.has(id))
      fail(`${path}: '## Gaps' does not name unmapped CWE-${id} with its cheapest cover`);
  for (const id of named)
    if (known.has(id) && !unmapped.has(id))
      fail(`${path}: '## Gaps' names CWE-${id}, which is mapped or n/a, so drop it`);
}

const cwes = loadCwes();
const map = loadMap(cwes.languagesOf);
const report = coverage(cwes, map);
if (args[0] === '--report') {
  console.log(report.lines.join('\n'));
  process.exit(problems.length === 0 ? 0 : 1);
}
checkReadme(report, cwes);

if (problems.length > 0) {
  for (const message of problems) console.error(`iso5055: ${message}`);
  console.error(`iso5055: ${problems.length} problem(s)`);
  process.exit(1);
}
console.log(report.lines.join('\n'));
console.log(
  `iso5055: ${map.length} map rows hold, every enabled rule is on and every candidate is still off`,
);
