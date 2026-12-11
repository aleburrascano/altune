#!/usr/bin/env node
import { readdirSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";
import { CatalogError, readEventCatalog } from "../spec/events.mjs";
import { swiftCase } from "../spec/iosEvents.mjs";

const usage = "usage: screens.mjs [root]   holds the iOS app to the screens of spec/events/catalog.json: every screen that lists ios is named in apps/ios/Altune, either as .screenView(.name) or as a case of a `var <name>: Screen` property that some `.screenView(...)` call passes, and the app names no other screen; exit 0 pass, 1 a screen is missing or extra, 2 usage or unreadable tree";

if (process.argv.length > 3) {
  console.error(usage);
  process.exit(2);
}
const root = process.argv[2] ?? process.cwd();

const APP_DIR = "apps/ios/Altune";
const SKIP_DIRS = new Set([".build", ".git", "Generated", "generated"]);
const DIRECT_CALL = /\.screenView\(\s*\.(\w+)\s*\)/g;
const PASSED_PROPERTY = /\.screenView\(\s*(?!\.)(?:\w+\.)*(\w+)\s*\)/g;
const SCREEN_PROPERTY = /var (\w+):\s*Screen\s*\{([\s\S]*?)\n    \}/g;
const SCREEN_CASE = /:\s*\.(\w+)\s*$/gm;

function fatal(message) {
  console.error(`screens: ${message}`);
  process.exit(2);
}

function swiftFiles(dir, out = []) {
  let entries;
  try {
    entries = readdirSync(dir, { withFileTypes: true });
  } catch (err) {
    fatal(`cannot read ${dir}, so no screen was checked: ${err.message}`);
  }
  for (const entry of entries) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) {
      if (!SKIP_DIRS.has(entry.name)) swiftFiles(path, out);
    } else if (entry.isFile() && entry.name.endsWith(".swift")) {
      out.push(path);
    }
  }
  return out;
}

function namedScreens(files) {
  const named = new Map();
  const note = (name, path) => named.set(name, [...(named.get(name) ?? []), path]);
  const texts = files.map((path) => ({ path: relative(root, path), text: readFileSync(path, "utf8") }));
  const passed = new Set(texts.flatMap(({ text }) => Array.from(text.matchAll(PASSED_PROPERTY), (call) => call[1])));
  for (const { path, text } of texts) {
    for (const call of text.matchAll(DIRECT_CALL)) note(call[1], path);
    for (const property of text.matchAll(SCREEN_PROPERTY)) {
      if (!passed.has(property[1])) continue;
      for (const row of property[2].matchAll(SCREEN_CASE)) note(row[1], path);
    }
  }
  return named;
}

function main() {
  let catalog;
  try {
    catalog = readEventCatalog(root);
  } catch (err) {
    if (err instanceof CatalogError) fatal(`spec/events/catalog.json is not valid, so nothing was checked: ${err.message}`);
    throw err;
  }
  const files = swiftFiles(join(root, APP_DIR));
  if (files.length === 0) fatal(`${APP_DIR} holds no .swift file, so no screen can be matched; the folder moved or the root is wrong`);
  const named = namedScreens(files);
  const wanted = catalog.screens.filter((screen) => screen.platforms.includes("ios"));
  const problems = [];
  for (const screen of wanted) {
    if (!named.has(swiftCase(screen.name))) {
      problems.push(`the catalog lists the ${screen.name} screen on ios, but ${APP_DIR} never names .${swiftCase(screen.name)}; show it with .screenView(.${swiftCase(screen.name)}), or drop ios from its platforms with a senderReason`);
    }
  }
  const known = new Set(wanted.map((screen) => swiftCase(screen.name)));
  for (const [name, paths] of named) {
    if (!known.has(name)) problems.push(`${paths[0]} names the screen .${name}, which the catalog does not list on ios; add it to spec/events/catalog.json screens, or remove it`);
  }
  if (problems.length > 0) {
    for (const problem of problems) console.error(`screens: ${problem}`);
    console.error(`screens: ${problems.length} rule violation(s)`);
    process.exit(1);
  }
  console.log(`screens: ${wanted.length} iOS screens match the catalog`);
}

main();
