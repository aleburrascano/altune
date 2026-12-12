#!/usr/bin/env node
import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

const usage =
  'usage: case-event-ids.mjs [root]   fails when two rows of spec/cases/**/*.json carry the same "eventId", because a test that looks an event up by its id then finds the other row; exit 0 pass, 1 fail, 2 usage or unreadable tree';
if (process.argv.length > 3) {
  console.error(usage);
  process.exit(2);
}
const root = process.argv[2] ?? process.cwd();
const caseDir = join(root, 'spec/cases');
const KEY = 'eventId';

function caseFiles(dir) {
  let entries;
  try {
    entries = readdirSync(dir, { withFileTypes: true });
  } catch (err) {
    console.error(`case-event-ids: cannot read ${dir}, so nothing was checked: ${err.message}`);
    process.exit(2);
  }
  return entries.flatMap((entry) => {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) return caseFiles(path);
    return entry.isFile() && entry.name.endsWith('.json') ? [path] : [];
  });
}

function idsIn(value, found = []) {
  if (Array.isArray(value)) {
    for (const item of value) idsIn(item, found);
  } else if (value !== null && typeof value === 'object') {
    for (const [key, item] of Object.entries(value)) {
      if (key === KEY && typeof item === 'string') found.push(item);
      else idsIn(item, found);
    }
  }
  return found;
}

const files = caseFiles(caseDir).sort();
if (files.length === 0) {
  console.error(
    'case-event-ids: spec/cases holds no .json file, so there is nothing to check; the folder moved or the root is wrong',
  );
  process.exit(2);
}

const seen = new Map();
const problems = [];
let total = 0;
for (const file of files) {
  const shown = file.slice(root.length + 1);
  let parsed;
  try {
    parsed = JSON.parse(readFileSync(file, 'utf8'));
  } catch (err) {
    console.error(`case-event-ids: cannot read ${shown}, so nothing was checked: ${err.message}`);
    process.exit(2);
  }
  for (const id of idsIn(parsed)) {
    total += 1;
    if (seen.has(id))
      problems.push(
        `${KEY} ${id} is used in ${seen.get(id)} and in ${shown}; give every event row its own id`,
      );
    else seen.set(id, shown);
  }
}

if (problems.length > 0) {
  for (const problem of problems) console.log(`case-event-ids: ${problem}`);
  console.log(`case-event-ids: ${problems.length} duplicate id(s) in ${total} event ids`);
  process.exit(1);
}
console.log(`case-event-ids: all ${total} event ids in spec/cases are unique`);
