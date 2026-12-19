#!/usr/bin/env node
import { createHash } from 'node:crypto';
import { readFileSync, realpathSync, statSync } from 'node:fs';
import { homedir } from 'node:os';
import { posix } from 'node:path';

const usage =
  'usage: shellcheck-keys.mjs SOURCE_ROOT   run at the checkout root with script paths on stdin, each ended by a NUL: prints one line per script, the key of everything shellcheck -x -P SCRIPTDIR -P SOURCE_ROOT reads for it (the script, the files it sources at any depth, every place a sourced name could resolve to, the shellcheckrc files that apply), or - when that cannot be told, so the script must be checked';
const [sourceRoot, ...extra] = process.argv.slice(2);
if (!sourceRoot || extra.length > 0) {
  console.error(usage);
  process.exit(2);
}

const FORMAT = 'shellcheck-keys 2';
const QUOTING = String.raw`(?:["'\\]|\\\n)*`;
const SOURCE_NAME = ['\\.', [...'source'].join(QUOTING)].join('|');
const SOURCE_COMMAND = new RegExp(
  String.raw`(?<![A-Za-z0-9_])(?:${SOURCE_NAME})${QUOTING}(?=[ \t\\<>&\x80-\xff])`,
  'g',
);
const ENCODED_COMMAND = /\$'[^'\n]*\\[0-7xuUc][^'\n]*'[ \t]/;
const DIRECTIVE_LINE = /#.*shellcheck.*source.*/g;
const STEERS_SOURCING = /source-path|external-sources/;
const COMMAND_TO_PARSE = /\bcase\b|<<|(?:^|\s)#/;
const BLANKS = /(?:[ \t]|\\\n)*/y;
const VARIABLE = /\$(?:[A-Za-z_][A-Za-z0-9_]*|[0-9@*#?$!-])/y;
const REDIRECT = /(?:[0-9]+|\{[A-Za-z0-9_]+\})?(?:&>>?|>>|>\||<>|[<>]&?)(?![<(])/y;
const NESTED_QUOTING = /[$`"'\\]/;
const PLAIN_NAME = /^[\t\n\x20-\x7e]*$/;
const ABSENT = new Set(['ENOENT', 'ENOTDIR', 'ENAMETOOLONG']);
const CONFIG_NAMES = ['.shellcheckrc', 'shellcheckrc'];

class Unclear extends Error {}

const onDisk = (path) => Buffer.from(path, 'latin1');
const asBytes = (path) => Buffer.from(path).toString('latin1');
const sha = (content) => createHash('sha256').update(content).digest('hex');

function memoized(compute) {
  const results = new Map();
  return (argument) => {
    if (!results.has(argument)) {
      try {
        results.set(argument, { value: compute(argument) });
      } catch (error) {
        results.set(argument, { error });
      }
    }
    const { value, error } = results.get(argument);
    if (error) throw error;
    return value;
  };
}

const fileAt = memoized((path) => {
  try {
    const stat = statSync(onDisk(path));
    if (stat.isDirectory() || path === '/dev/null') return { state: 'not a file' };
    if (!stat.isFile()) throw new Unclear(path);
    const content = readFileSync(onDisk(path));
    const real = realpathSync(onDisk(path), 'latin1');
    return { state: sha(content), text: content.toString('latin1'), real };
  } catch (error) {
    if (ABSENT.has(error.code)) return { state: 'absent' };
    throw new Unclear(path);
  }
});

function endOfSingleQuoted(text, start) {
  const end = text.indexOf("'", start + 1);
  if (end < 0) throw new Unclear('an open quote');
  return end + 1;
}

function endOfDoubleQuoted(text, start) {
  let at = start + 1;
  while (text[at] !== '"') {
    if (at >= text.length) throw new Unclear('an open quote');
    at = text[at] === '\\' ? at + 2 : endOfExpansionOrChar(text, at);
  }
  return at + 1;
}

function endOfBraces(text, start) {
  let at = start + 1;
  while (text[at] !== '}') {
    if (at >= text.length || text[at] === '{' || text[at] === "'") throw new Unclear('braces');
    if (text[at] === '\\') at += 2;
    else if (text[at] === '"') at = endOfDoubleQuoted(text, at);
    else at = endOfExpansionOrChar(text, at);
  }
  return at + 1;
}

function endOfParentheses(text, start) {
  let at = start + 1;
  while (text[at] !== ')') {
    if (at >= text.length) throw new Unclear('an open parenthesis');
    if (text[at] === '\\') at += 2;
    else if (text[at] === '"') at = endOfDoubleQuoted(text, at);
    else if (text[at] === "'") at = endOfSingleQuoted(text, at);
    else if (text[at] === '(') at = endOfParentheses(text, at);
    else at = endOfExpansionOrChar(text, at);
  }
  if (COMMAND_TO_PARSE.test(text.slice(start + 1, at))) throw new Unclear('a command to parse');
  return at + 1;
}

function endOfExpansionOrChar(text, at) {
  if (text[at] === '`') throw new Unclear('backticks');
  if (text[at] !== '$') return at + 1;
  if (text[at + 1] === '{') return endOfBraces(text, at + 1);
  if (text[at + 1] === '(') return endOfParentheses(text, at + 1);
  VARIABLE.lastIndex = at;
  const variable = VARIABLE.exec(text)?.[0];
  if (!variable) throw new Unclear('a bare dollar');
  return at + variable.length;
}

function afterBlanks(text, at) {
  BLANKS.lastIndex = at;
  return at + BLANKS.exec(text)[0].length;
}

function readWord(text, start) {
  let at = start;
  let literal = '';
  let expanded = false;
  let quoted = false;
  while (at < text.length) {
    const char = text[at];
    if (!quoted && /[\s;&|()<>]/.test(char)) break;
    if (char === '\\') {
      const escaped = text[at + 1] ?? '\\';
      if (NESTED_QUOTING.test(escaped)) throw new Unclear('an escape');
      if (escaped !== '\n') literal += quoted ? char + escaped : escaped;
      at += 2;
    } else if (char === '"') {
      quoted = !quoted;
      at += 1;
    } else if (char === "'" && !quoted) {
      const end = endOfSingleQuoted(text, at);
      literal += text.slice(at + 1, end - 1);
      at = end;
    } else {
      const end = endOfExpansionOrChar(text, at);
      expanded ||= char === '$';
      literal = char === '$' ? '' : literal + char;
      at = end;
    }
  }
  if (quoted) throw new Unclear('an open quote');
  if (!PLAIN_NAME.test(literal)) throw new Unclear('an odd name');
  return { end: at, name: expanded ? `.${literal}` : literal };
}

function readArgument(text, start) {
  const at = afterBlanks(text, start);
  REDIRECT.lastIndex = at;
  const redirect = REDIRECT.exec(text)?.[0];
  if (redirect) {
    return readArgument(text, readWord(text, afterBlanks(text, at + redirect.length)).end);
  }
  if (/[<>]/.test(text[at])) throw new Unclear('a process or a here document');
  return readWord(text, at);
}

function commandNames(text) {
  return [...text.matchAll(SOURCE_COMMAND)].map(({ 0: command, index }) => {
    const first = readArgument(text, index + command.length);
    if (first.name.startsWith('-p')) throw new Unclear('a search path');
    return first.name === '--' ? readArgument(text, first.end).name : first.name;
  });
}

function directiveNames(text) {
  return [...text.matchAll(DIRECTIVE_LINE)].flatMap(([line]) => {
    if (STEERS_SOURCING.test(line)) throw new Unclear('a directive that steers sourcing');
    return [...line.matchAll(/source=([^ ]*)/g)].map(([, name]) => {
      if (/["'\\]/.test(name) || !PLAIN_NAME.test(name)) throw new Unclear('an odd name');
      return name;
    });
  });
}

const sourcedNames = memoized((path) => {
  const { text } = fileAt(path);
  if (ENCODED_COMMAND.test(text)) throw new Unclear('an encoded command');
  return [...new Set([...commandNames(text), ...directiveNames(text)])].filter(Boolean);
});

function placesOf(name, scriptFolder) {
  const relative = name.replace(/^\/+/, '');
  const fromScriptFolder = relative.replace(/^SCRIPTDIR\//, '');
  const places = [...new Set([relative, fromScriptFolder])].flatMap((path) =>
    ['.', scriptFolder, sourceRoot].map((folder) => `${folder}/${path}`),
  );
  return relative === name ? places : [name, ...places];
}

function statesReachedFrom(script) {
  const states = new Map([[script, fileAt(script).state]]);
  const followed = new Set();
  const waiting = [script];
  while (waiting.length > 0) {
    const path = waiting.pop();
    const { text, real } = fileAt(path);
    if (text === undefined || followed.has(real)) continue;
    followed.add(real);
    const places = sourcedNames(path).flatMap((name) => placesOf(name, posix.dirname(script)));
    for (const place of places) {
      if (states.has(place)) continue;
      states.set(place, fileAt(place).state);
      waiting.push(place);
    }
  }
  return [...states].sort(([a], [b]) => (a < b ? -1 : 1));
}

function configsIn(folder) {
  return CONFIG_NAMES.map((name) => fileAt(posix.join(folder, name)))
    .filter(({ text }) => text !== undefined)
    .map(({ state, text }) => {
      if (text.includes('source')) throw new Unclear('a config that steers sourcing');
      return state;
    });
}

const configsFrom = memoized((folder) => {
  const above = posix.dirname(folder);
  return above === folder ? configsIn(folder) : [...configsIn(folder), ...configsFrom(above)];
});

const checkout = asBytes(process.cwd());
const home = asBytes(homedir());
const configHome = asBytes(process.env.XDG_CONFIG_HOME || posix.join(homedir(), '.config'));

function keyOf(script) {
  try {
    if (fileAt(script).text === undefined) return '-';
    const options = process.env.SHELLCHECK_OPTS ?? '';
    const configs = [
      ...configsFrom(posix.dirname(posix.join(checkout, script))),
      ...configsIn(home),
      ...configsIn(configHome),
    ];
    return sha(JSON.stringify([FORMAT, sourceRoot, options, configs, statesReachedFrom(script)]));
  } catch (error) {
    if (error instanceof Unclear) return '-';
    throw error;
  }
}

const scripts = readFileSync(0, 'latin1').split('\0').filter(Boolean);
process.stdout.write(scripts.map((script) => `${keyOf(script)}\n`).join(''));
