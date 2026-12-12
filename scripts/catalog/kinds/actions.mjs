import { ACTION_EVENT } from '../../spec/events.mjs';
import { pascal, swiftName } from '../../spec/iosEvents.mjs';
import { isTestFile } from '../files.mjs';
import { defineKind, sourceFiles } from '../kind.mjs';
import { NO_OWNER } from '../resolve.mjs';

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

function uses(ctx, feature, platform, pattern) {
  return files(ctx, feature, platform).some(
    (path) => !isTestFile(path) && pattern.test(ctx.files.read(path)),
  );
}

function sends(ctx, feature, platform, event) {
  return uses(ctx, feature, platform, new RegExp(`\\b(build|begin|continue)${pascal(event)}\\b`));
}

const WRAPPERS = {
  web: /\b(ActionButton|ActionLink|ActionNavLink|usePerformAction|useJourneyAction)\b/,
  ios: /\b(ActionButton|JourneyActionButton|onActionChange)\b|\btelemetry\.perform\b/,
};
const WEB_USE =
  /\b(?:action=\{?\s*|perform\(\s*|ActionName\s*=\s*)["'`]([a-z][a-z0-9-]*(?:\.[a-z][a-z0-9-]*)+)["'`]/g;
const IOS_USE =
  /\b(?:ActionButton\(|action:\s*|telemetry\.perform\(|onActionChange\(of:[^,]+,\s*)\s*\.(\w+)/g;

function wrapped(ctx, feature, platform, patterns) {
  return files(ctx, feature, platform).some((path) => {
    if (isTestFile(path)) return false;
    const text = ctx.files.read(path);
    return WRAPPERS[platform].test(text) && patterns.every((pattern) => pattern.test(text));
  });
}

function passedToWrapper(ctx, feature, platform, pattern) {
  const code = files(ctx, feature, platform).filter((path) => !isTestFile(path));
  const hasWrapper = code.some((path) => WRAPPERS[platform].test(ctx.files.read(path)));
  return hasWrapper && code.some((path) => pattern.test(ctx.files.read(path)));
}

function named(ctx, feature, platform, id) {
  const pattern =
    platform === 'ios'
      ? new RegExp(`\\.${swiftName(id)}\\b`)
      : new RegExp(`["'\`]${id.replaceAll('.', '\\.')}["'\`]`);
  return passedToWrapper(ctx, feature, platform, pattern);
}

function sentThroughWrapper(ctx, feature, platform, event) {
  return wrapped(ctx, feature, platform, [
    new RegExp(`\\b(build|begin|continue)${pascal(event)}\\b`),
  ]);
}

function wrapperUses(ctx) {
  return ctx.memo('wrapperUses', () => {
    const uses = [];
    for (const [platform, root] of [
      ['web', ctx.config.roots?.web?.source],
      ['ios', ctx.config.roots?.ios?.app],
    ]) {
      if (root === undefined) continue;
      const pattern = platform === 'web' ? WEB_USE : IOS_USE;
      for (const path of sourceFiles(ctx, [root], EXTENSIONS[platform])) {
        if (isTestFile(path)) continue;
        for (const match of ctx.files.read(path).matchAll(pattern))
          uses.push({ platform, path, name: match[1] });
      }
    }
    return uses;
  });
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
    const names = new Set([...declared(ctx).keys()].map((id) => swiftName(id)));
    for (const use of wrapperUses(ctx)) {
      const known = use.platform === 'web' ? declared(ctx).has(use.name) : names.has(use.name);
      if (!known)
        problems.push({
          feature: NO_OWNER,
          message: `${use.path}: the action wrapper names ${use.name}, which no feature declares in its actions; declare it, or fix the name`,
        });
    }
    return problems;
  },
  wired: (ctx, feature, platform, ids) => {
    if (!(platform in EXTENSIONS)) return [];
    const problems = [];
    for (const id of ids) {
      const action = declared(ctx).get(id);
      const own = action.event !== ACTION_EVENT;
      if (!own) {
        if (!named(ctx, feature, platform, id))
          problems.push(
            `action ${id}: no non-test file under the feature's code passes the action to a wrapper; use the action wrapper with "${id}"`,
          );
      } else if (platform === 'ios' && !sentThroughWrapper(ctx, feature, platform, action.event)) {
        problems.push(
          `action ${id}: no non-test file under the feature's code sends ${action.event} next to an action wrapper; start the journey from JourneyActionButton or ActionButton`,
        );
      }
      if (own && platform === 'web' && !sends(ctx, feature, platform, action.event))
        problems.push(
          `action ${id}: no non-test file under the feature's code calls build${pascal(action.event)}, begin${pascal(action.event)} or continue${pascal(action.event)}; send the event from the action`,
        );
      if (!tested(ctx, feature, platform, id))
        problems.push(
          `action ${id}: no test title carries [${id}]; tag the test that proves the action`,
        );
    }
    return problems;
  },
});
