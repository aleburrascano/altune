#!/usr/bin/env node
import { existsSync } from 'node:fs';
import { join } from 'node:path';
import {
  ACTION_EVENT,
  CatalogError,
  FEATURES_DIR,
  readActionsIn,
  readEventCatalog,
} from '../spec/events.mjs';

const usage =
  "usage: actions.mjs [root]   holds the user actions in spec/features/*.json (the actions list of each feature: id, screen, event) to the event catalog: an action names a screen and a non-legacy event of spec/events/catalog.json, an action id is declared once, and the catalog's action_performed event exists and takes its action from the feature files; exit 0 pass, 1 a rule is broken, 2 usage or unreadable tree";

if (process.argv.length > 3) {
  console.error(usage);
  process.exit(2);
}
const root = process.argv[2] ?? process.cwd();

function fatal(message) {
  console.error(`actions: ${message}`);
  process.exit(2);
}

function readActions() {
  if (!existsSync(join(root, FEATURES_DIR)))
    fatal(`${FEATURES_DIR} is missing, so nothing was checked`);
  try {
    return readActionsIn(join(root, FEATURES_DIR));
  } catch (err) {
    if (!(err instanceof CatalogError)) throw err;
    return fatal(`${err.message}, so nothing was checked`);
  }
}

function actionProblems(actions, catalog) {
  const problems = [];
  const events = new Map(catalog.events.map((event) => [event.name, event]));
  const screens = new Set(catalog.screens.map((screen) => screen.name));
  const declaredIn = new Map();
  for (const action of actions) {
    const where = `${action.file}: action ${action.id}`;
    if (declaredIn.has(action.id))
      problems.push(`${where}: the id is already declared in ${declaredIn.get(action.id)}`);
    declaredIn.set(action.id, action.file);
    if (!screens.has(action.screen))
      problems.push(
        `${where}: the screen ${action.screen} is not in the screens of spec/events/catalog.json`,
      );
    const event = events.get(action.event);
    if (event === undefined)
      problems.push(`${where}: the event ${action.event} is not in spec/events/catalog.json`);
    else if (event.status === 'legacy')
      problems.push(
        `${where}: the event ${action.event} is legacy, which no client in this repo sends`,
      );
  }
  return problems;
}

function performedProblems(actions, catalog) {
  const event = catalog.events.find((candidate) => candidate.name === ACTION_EVENT);
  const field = event?.fields.find((candidate) => candidate.name === 'action');
  if (field === undefined || field.from !== 'actions' || field.required !== true) {
    return [
      `spec/events/catalog.json: ${ACTION_EVENT} must exist with a required "action" enum that takes its values from "actions"`,
    ];
  }
  const ids = [...new Set(actions.map((action) => action.id))];
  const same = ids.length === field.values.length && ids.every((id) => field.values.includes(id));
  return same
    ? []
    : [
        `spec/events/catalog.json: the ${ACTION_EVENT} action values differ from the feature files: ${field.values.join(', ')}`,
      ];
}

let catalog;
try {
  catalog = readEventCatalog(root);
} catch (err) {
  if (!(err instanceof CatalogError)) throw err;
  fatal(`the event catalog is invalid, so nothing was checked:\n${err.message}`);
}
const actions = readActions();
const problems = [...actionProblems(actions, catalog), ...performedProblems(actions, catalog)];
for (const problem of problems) console.error(`actions: ${problem}`);
if (problems.length > 0) process.exit(1);
console.log(`actions: ${actions.length} actions in ${FEATURES_DIR} match the event catalog`);
