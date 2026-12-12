#!/usr/bin/env bash
set -euo pipefail

[ $# -ge 1 ] || { echo "usage: test-home-tree.sh DIR..." >&2; exit 2; }
here=$(cd "$(dirname "$0")/../../../scripts/check" && pwd)
bash "$here/history-complete.sh" || exit 3

node --input-type=module - "$here/test-home.mjs" "$@" <<'NODE'
import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { posix } from "node:path";
import { pathToFileURL } from "node:url";

const [testHomePath, ...dirs] = process.argv.slice(2);
const { violations } = await import(pathToFileURL(testHomePath).href);
const prefixes = dirs.map((d) => `${d.replace(/\/+$/, "")}/`);
const raw = execFileSync(
  "git",
  ["ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", ...dirs],
  { encoding: "utf8", maxBuffer: 64 << 20 },
);
const files = raw.split("\0").filter(Boolean);
const byDir = new Map();
for (const p of files) {
  const d = posix.dirname(p);
  if (!byDir.has(d)) byDir.set(d, []);
  byDir.get(d).push(posix.basename(p));
}
const readCache = new Map();
const trees = new Map();
const exported = new Map();
const TS_SRC = /\.(ts|tsx|js|jsx|mjs|cjs)$/;
const TS_TEST = /^(.+?)\.(test|spec)\.[cm]?[jt]sx?$/;

const readFile = (p) => {
  if (!readCache.has(p)) {
    try {
      readCache.set(p, readFileSync(p, "utf8"));
    } catch {
      readCache.set(p, "");
    }
  }
  return readCache.get(p);
};

const repo = {
  list: (dir) => byDir.get(dir) || [],
  tree: (dir) => {
    if (!trees.has(dir)) trees.set(dir, files.filter((p) => p.startsWith(`${dir}/`)));
    return trees.get(dir);
  },
  read: readFile,
  exports: (dir, name) => {
    const key = `${dir}\0${name}`;
    if (!exported.has(key)) {
      const re = new RegExp(`export (default )?(async )?(function|const|class|let) ${name}\\b`);
      const hit = repo.tree(dir).some(
        (p) => TS_SRC.test(p) && !TS_TEST.test(posix.basename(p)) && re.test(readFile(p)),
      );
      exported.set(key, hit);
    }
    return exported.get(key);
  },
};

const found = violations(files, repo).filter((line) => prefixes.some((pre) => line.startsWith(pre)));
if (found.length > 0) {
  for (const line of found) console.log(line);
  console.log(
    `test-home-tree: test files under ${dirs.join(" ")} that do not live with their unit; name each for the source file it tests, or merge it into that unit's first test file`,
  );
  process.exit(1);
}
console.log(`test-home-tree: every test file under ${dirs.join(" ")} lives with its unit`);
NODE
