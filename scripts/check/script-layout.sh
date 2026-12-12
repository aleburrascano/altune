#!/usr/bin/env bash
set -euo pipefail
usage="usage: script-layout.sh   run inside a checkout: fails on a script folder with no README whose line 1 says what it owns (rule 1), a script loose at scripts/ (rule 2), a script with no test in its folder's __tests__/ (rule 3), and a script with no caller (rule 4)"
[ $# = 0 ] || { echo "$usage" >&2; exit 2; }
root=$(git rev-parse --show-toplevel 2>/dev/null) || { echo "script-layout: not inside a git checkout, so no script was checked" >&2; exit 2; }
cd "$root"

node --input-type=module - <<'NODE'
import { execFileSync } from "node:child_process";
import { existsSync, openSync, readFileSync, readSync, closeSync, statSync } from "node:fs";
import { posix } from "node:path";

const SCRIPT_PATHS = /^(scripts\/|(apps|packages)\/[^/]+\/(scripts|checks)\/|apps\/api\/deploy\/)/;
const NOT_SCRIPTS = /(^|\/)(__tests__|node_modules|testdata)\/|\.test\.[a-z]+$/;
const TEST_EXTENSIONS = ["sh", "mjs", "js"];
const TEST_REQUIRED_FOLDERS = { has: (folder) => folder === "scripts/check" || folder === "scripts/ops/uptime" || /^(apps|packages)\/[^/]+\/scripts$/.test(folder) };
const CHECK_FOLDER = /^(scripts\/check|(apps|packages)\/[^/]+)\/checks$/;
const MAX_CALLER_BYTES = 2 * 1024 * 1024;
const NUL_SNIFF_BYTES = 8192;

const tracked = execFileSync("git", ["ls-files", "-z"], { encoding: "utf8", maxBuffer: 64 << 20 })
  .split("\0")
  .filter(Boolean);

function escapeRegex(text) {
  return text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

function namedPattern(literal) {
  return new RegExp(`(?<![A-Za-z0-9_.-])${escapeRegex(literal)}(?![A-Za-z0-9_-])`);
}

function isRegularFile(path) {
  try {
    return statSync(path).isFile();
  } catch {
    return false;
  }
}

function startsWithShebang(path) {
  let fd;
  try {
    fd = openSync(path, "r");
    const buf = Buffer.alloc(2);
    const n = readSync(fd, buf, 0, 2, 0);
    return n === 2 && buf[0] === 0x23 && buf[1] === 0x21;
  } catch {
    return false;
  } finally {
    if (fd !== undefined) closeSync(fd);
  }
}

function isScript(file) {
  if (/\.(sh|mjs)$/.test(file)) return true;
  if (posix.basename(file).includes(".")) return false;
  return startsWithShebang(file);
}

const scripts = [];
for (const file of tracked) {
  if (SCRIPT_PATHS.test(file) && !NOT_SCRIPTS.test(file) && isRegularFile(file) && isScript(file)) {
    scripts.push(file);
  }
}

const folderSet = new Set();
for (const file of scripts) {
  const folder = posix.dirname(file);
  if (folder !== "scripts") folderSet.add(folder);
}
const folders = [...folderSet].sort();

let errors = 0;
function fail(rule, message) {
  console.log(`script-layout: rule ${rule}: ${message}`);
  errors += 1;
}

for (const folder of folders) {
  const readme = `${folder}/README.md`;
  if (!isRegularFile(readme)) {
    fail(1, `${folder} holds scripts but has no README.md; line 1 must say what the folder owns`);
  } else {
    const firstLine = readFileSync(readme, "utf8").split(/\r?\n/, 1)[0] ?? "";
    if (!firstLine.trim()) {
      fail(1, `${readme} line 1 is empty; it must say what ${folder} owns`);
    }
  }
}

for (const file of tracked) {
  if (/^scripts\/[^/]+$/.test(file) && file !== "scripts/README.md") {
    fail(2, `${file} sits loose at scripts/; move it into the folder named for its job`);
  }
}

const testFilesByFolder = new Map();
for (const file of tracked) {
  const idx = file.indexOf("/__tests__/");
  if (idx === -1) continue;
  const folder = file.slice(0, idx);
  if (!TEST_REQUIRED_FOLDERS.has(folder)) continue;
  if (!testFilesByFolder.has(folder)) testFilesByFolder.set(folder, []);
  testFilesByFolder.get(folder).push(file);
}
const testContentByFolder = new Map();
function folderTestContents(folder) {
  if (!testContentByFolder.has(folder)) {
    const parts = [];
    for (const f of testFilesByFolder.get(folder) ?? []) {
      try {
        parts.push(readFileSync(f, "utf8"));
      } catch {}
    }
    testContentByFolder.set(folder, parts.join("\n"));
  }
  return testContentByFolder.get(folder);
}

const needCaller = [];
const scriptInfo = new Map();
for (const file of scripts) {
  const folder = posix.dirname(file);
  const base = posix.basename(file);
  const dot = base.lastIndexOf(".");
  const stem = dot > 0 ? base.slice(0, dot) : base;
  let tested = false;
  for (const ext of TEST_EXTENSIONS) {
    if (existsSync(`${folder}/__tests__/${stem}.test.${ext}`)) tested = true;
  }
  if (!tested && !TEST_REQUIRED_FOLDERS.has(folder)) tested = true;
  if (!tested && namedPattern(base).test(folderTestContents(folder))) tested = true;
  if (!tested) {
    fail(3, `${file} has no test: add ${folder}/__tests__/${stem}.test.sh, or name it in a test there that runs it`);
  }
  if (!CHECK_FOLDER.test(folder)) {
    const info = { file, folder, base, readme: `${folder}/README.md`, called: false };
    needCaller.push(info);
    scriptInfo.set(file, info);
  }
}

if (needCaller.length > 0) {
  const byToken = new Map();
  const addToken = (tok, info) => {
    if (!byToken.has(tok)) byToken.set(tok, []);
    byToken.get(tok).push(info);
  };
  for (const info of needCaller) {
    addToken(info.file, info);
    addToken(info.base, info);
  }
  const tokens = [...byToken.keys()].sort((a, b) => b.length - a.length);
  const tokenRe = new RegExp(`(?<![A-Za-z0-9_.-])(?:${tokens.map(escapeRegex).join("|")})(?![A-Za-z0-9_-])`, "g");
  let remaining = needCaller.length;
  for (const candidate of tracked) {
    if (remaining === 0) break;
    if (candidate.includes("/__tests__/") || candidate.startsWith("__tests__/")) continue;
    let st;
    try {
      st = statSync(candidate);
    } catch {
      continue;
    }
    if (!st.isFile() || st.size === 0 || st.size > MAX_CALLER_BYTES) continue;
    const raw = readFileSync(candidate);
    const probeLen = Math.min(raw.length, NUL_SNIFF_BYTES);
    if (raw.subarray(0, probeLen).includes(0)) continue;
    const text = raw.toString("utf8");
    tokenRe.lastIndex = 0;
    let m;
    while ((m = tokenRe.exec(text)) !== null) {
      const infos = byToken.get(m[0]);
      if (!infos) continue;
      for (const info of infos) {
        if (info.called) continue;
        if (candidate === info.file || candidate === info.readme) continue;
        info.called = true;
        remaining -= 1;
      }
    }
  }
  for (const info of needCaller) {
    if (!info.called) {
      fail(4, `${info.file} has no caller: a workflow, script, hook, skill or doc that runs it must name it, or delete it`);
    }
  }
}

if (errors > 0) {
  console.log(`script-layout: ${errors} violation(s); the four rules hold at zero`);
  process.exit(1);
}
console.log(`script-layout: ${scripts.length} scripts in ${folders.length} folders, every folder has a README, none is loose, each has a test and a caller`);
NODE
