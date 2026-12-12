import { ACTION_EVENT } from '../../spec/events.mjs';
import { pascal } from '../../spec/iosEvents.mjs';
import { isTestFile } from '../files.mjs';
import { defineKind, sourceFiles } from '../kind.mjs';

const EXTENSIONS = { web: ['.ts', '.tsx'], ios: ['.swift'] };

function declared(ctx) {
  return ctx.memo('actions', () => {
    const out = new Map();
    for (const feature of ctx.features.values()) {
      for (const action of feature.actions ?? [])
        out.set(action.id, { ...action, feature: feature.id });
    }
    return out;
  });
}

function files(ctx, feature, platform) {
  return sourceFiles(ctx, feature.code[platform] ?? [], EXTENSIONS[platform]);
}

function caseOf(id) {
  const [first, ...rest] = id.split(/[^a-z0-9]+/);
  return first + rest.map((word) => word[0].toUpperCase() + word.slice(1)).join('');
}

function sends(ctx, feature, platform, action) {
  const pattern =
    action.event === ACTION_EVENT
      ? new RegExp(platform === 'web' ? `['"]${action.id}['"]` : `\\.${caseOf(action.id)}\\b`)
      : new RegExp(`\\b(build|begin)${pascal(action.event)}\\b`);
  return files(ctx, feature, platform).some(
    (path) => !isTestFile(path) && pattern.test(ctx.files.read(path)),
  );
}

function tested(ctx, feature, platform, id) {
  const roots = platform === 'web' ? (feature.code.web ?? []) : ctx.config.roots.ios.tests;
  const tag = `[${id}]`;
  return sourceFiles(ctx, roots, EXTENSIONS[platform]).some(
    (path) => isTestFile(path) && ctx.files.read(path).includes(tag),
  );
}

export default defineKind({
  name: 'actions',
  describe: (id) => `the action ${id}`,
  claimsOf: (feature) => (feature.actions ?? []).map((action) => action.id),
  universe: (ctx) => declared(ctx),
  verify: (ctx) => {
    const problems = [];
    const events = ctx.universes.get('events');
    for (const action of declared(ctx).values()) {
      const checks = [
        ['event', 'events'],
        ['screen', 'screens'],
      ];
      for (const [field, kind] of checks) {
        const owner = ctx.owners.get(kind).get(action[field])?.[0];
        if (!ctx.universes.get(kind).has(action[field]))
          problems.push({
            feature: action.feature,
            message: `action ${action.id}: ${field} ${action[field]} is not in the catalog`,
          });
        else if (field === 'event' && action.event !== ACTION_EVENT && owner !== action.feature)
          problems.push({
            feature: action.feature,
            message: `action ${action.id}: ${field} ${action[field]} is owned by ${owner ?? 'no feature'}, not this feature; claim it here`,
          });
      }
      const event = events.get(action.event);
      if (event !== undefined && event.status !== 'live')
        problems.push({
          feature: action.feature,
          message: `action ${action.id}: the event ${action.event} is ${event.status}; an action needs a live event`,
        });
    }
    return problems;
  },
  wired: (ctx, feature, platform, ids) => {
    if (!(platform in EXTENSIONS)) return [];
    const problems = [];
    for (const id of ids) {
      const action = declared(ctx).get(id);
      if (!sends(ctx, feature, platform, action)) {
        const how =
          action.event === ACTION_EVENT
            ? `names the action ${id} in a wrapper call`
            : `calls build${pascal(action.event)} or begin${pascal(action.event)}`;
        problems.push(
          `action ${id}: no non-test file under the feature's code ${how}; send the event from the action`,
        );
      }
      if (!tested(ctx, feature, platform, id))
        problems.push(
          `action ${id}: no test title carries [${id}]; tag the test that proves the action`,
        );
    }
    return problems;
  },
});
