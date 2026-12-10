#!/usr/bin/env node
import { readdirSync, readFileSync } from "node:fs";
import { join, posix } from "node:path";

const usage = "usage: shared-cases.mjs [root]   fails when a packages/test-cases/**/*.json is not loaded by both the web tests (apps/web, under __tests__ or *.test.ts[x]) and the Swift tests (apps/ios/AltuneKit/Tests); a file is loaded only when a loader call in comment-stripped test code names it as a literal argument, so a comment or a list of expected names does not count; exit 0 pass, 1 fail, 2 usage or unreadable tree";
if (process.argv.length > 3) {
  console.error(usage);
  process.exit(2);
}
const root = process.argv[2] ?? process.cwd();

const SKIP_DIRS = new Set(["node_modules", ".build", ".git", "dist"]);

function walk(dir, keep, out = []) {
  let entries;
  try {
    entries = readdirSync(dir, { withFileTypes: true });
  } catch (err) {
    if (err.code === "ENOENT") return out;
    console.error(`shared-cases: cannot read ${dir}, so nothing was checked: ${err.message}`);
    process.exit(2);
  }
  for (const entry of entries) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) {
      if (!SKIP_DIRS.has(entry.name)) walk(path, keep, out);
    } else if (entry.isFile() && keep(path)) {
      out.push(path);
    }
  }
  return out;
}

const caseDir = join(root, "packages/test-cases");
const cases = walk(caseDir, (path) => path.endsWith(".json"))
  .map((path) => path.slice(caseDir.length + 1).split("\\").join("/"))
  .sort();

if (cases.length === 0) {
  console.error("shared-cases: packages/test-cases holds no .json file, so there is nothing to check; the folder moved or the root is wrong");
  process.exit(2);
}

const isWebTest = (path) => /(^|\/)__tests__\//.test(path) || /\.test\.tsx?$/.test(path);
const webSources = walk(join(root, "apps/web"), (path) => /\.tsx?$/.test(path) && isWebTest(path.slice(root.length + 1)));
const swiftSources = walk(join(root, "apps/ios/AltuneKit/Tests"), (path) => path.endsWith(".swift"));

// Blanks out comments and leaves string literals alone, so a case name inside a comment can
// never look like a loader call.
function withoutComments(source, nestedBlocks) {
  let out = "";
  let i = 0;
  while (i < source.length) {
    const two = source.slice(i, i + 2);
    const ch = source[i];
    if (two === "//") {
      while (i < source.length && source[i] !== "\n") i += 1;
    } else if (two === "/*") {
      let depth = 1;
      i += 2;
      while (i < source.length && depth > 0) {
        const pair = source.slice(i, i + 2);
        if (pair === "*/") {
          depth -= 1;
          i += 2;
        } else if (nestedBlocks && pair === "/*") {
          depth += 1;
          i += 2;
        } else {
          if (source[i] === "\n") out += "\n";
          i += 1;
        }
      }
      out += " ";
    } else if (ch === '"' || ch === "'" || ch === "`") {
      let j = i + 1;
      while (j < source.length && source[j] !== ch && source[j] !== "\n") j += source[j] === "\\" ? 2 : 1;
      out += source.slice(i, j + 1);
      i = j + 1;
    } else {
      out += ch;
      i += 1;
    }
  }
  return out;
}

const escape = (text) => text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

// A loader call has the literal as its first argument, optionally after the folder as its own
// literal (web `loadCases('account', 'x.json')`), or labelled `at:` (Swift `decode(T.self, at: "x")`).
function loaderPattern(path, quote) {
  const folder = posix.dirname(path);
  const file = posix.basename(path);
  const literal = (text) => `${quote}${escape(text)}${quote}`;
  const bare = folder === "." ? literal(file) : `(?:${literal(posix.basename(folder))}\\s*,\\s*)?${literal(file)}`;
  return new RegExp(`(?:\\(|\\bat:)\\s*(?:${literal(path)}|${bare})`);
}

const basenames = new Map();
for (const path of cases) {
  const base = posix.basename(path);
  basenames.set(base, [...(basenames.get(base) ?? []), path]);
}

const web = webSources.map((path) => withoutComments(readFileSync(path, "utf8"), false));
const swift = swiftSources.map((path) => withoutComments(readFileSync(path, "utf8"), true));

const problems = [];
for (const [base, paths] of basenames) {
  if (paths.length > 1) {
    problems.push(`${base} exists at ${paths.join(" and ")}; give each case file a unique name so a loader call names exactly one`);
  }
}

for (const path of cases) {
  const webPattern = loaderPattern(path, "['\"`]");
  const swiftPattern = loaderPattern(path, '"');
  const missing = [];
  if (!web.some((source) => webPattern.test(source))) missing.push("web");
  if (!swift.some((source) => swiftPattern.test(source))) missing.push("swift");
  if (missing.length > 0) {
    problems.push(`packages/test-cases/${path} is not loaded by the ${missing.join(" and ")} tests; load it with a test that runs every case in it`);
  }
}

if (problems.length > 0) {
  for (const problem of problems) console.log(`shared-cases: ${problem}`);
  console.log(`shared-cases: ${problems.length} problem(s) in ${cases.length} case files`);
  process.exit(1);
}
console.log(`shared-cases: all ${cases.length} case files are loaded by both the web and the Swift tests`);
