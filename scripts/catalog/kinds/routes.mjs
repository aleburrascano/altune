import { isTestFile, Unreadable } from '../files.mjs';
import { defineKind, sourceFiles } from '../kind.mjs';
import { LEGACY_CALLER } from '../model.mjs';

const METHODS = ['get', 'put', 'post', 'delete', 'patch'];
const FUNC = /public func (\w+)\(/g;

export function iosOperation(method, path) {
  const words = path
    .replace(/[{}]/g, '')
    .split(/[/\-.]/)
    .filter(Boolean);
  return method.toLowerCase() + words.map((word) => word[0].toUpperCase() + word.slice(1)).join('');
}

function operations(ctx) {
  return ctx.memo('operations', () => {
    const spec = ctx.files.readJson(ctx.config.sources.routes);
    const out = new Map();
    for (const [path, item] of Object.entries(spec.paths ?? {})) {
      for (const method of METHODS) {
        if (method in item)
          out.set(`${method.toUpperCase()} ${path}`, { method, path, operation: item[method] });
      }
    }
    return out;
  });
}

function clientFunctions(ctx) {
  return ctx.memo('clientFunctions', () => {
    const names = new Set(
      Array.from(ctx.files.read(ctx.config.roots.ios.client).matchAll(FUNC), (match) => match[1]),
    );
    const derived = new Set(
      [...operations(ctx).values()].map(({ method, path }) => iosOperation(method, path)),
    );
    const stray = [...names].filter((name) => !derived.has(name));
    if (stray.length > 0) {
      throw new Unreadable(
        `${ctx.config.roots.ios.client} has operations the route-name derivation does not produce (${stray.join(', ')}), so no iOS route was checked; fix iosOperation in scripts/catalog/kinds/routes.mjs`,
      );
    }
    return names;
  });
}

function sourcesOf(ctx, feature, platform, extensions) {
  return sourceFiles(ctx, feature.code[platform] ?? [], extensions).filter(
    (path) => !isTestFile(path),
  );
}

function webCalls(ctx, feature, path) {
  return sourcesOf(ctx, feature, 'web', ['.ts', '.tsx']).some((file) =>
    ["'", '"', '`'].some((quote) => ctx.files.read(file).includes(`route(${quote}${path}${quote}`)),
  );
}

function iosCalls(ctx, feature, name) {
  const pattern = new RegExp(`\\b${name}\\b`);
  return sourcesOf(ctx, feature, 'ios', ['.swift']).some((file) =>
    pattern.test(ctx.files.read(file)),
  );
}

export default defineKind({
  name: 'routes',
  derivedFrom: 'nothing: a route is always claimed',
  describe: (id) => `the route ${id}`,
  claimsOf: (feature) => (feature.routes ?? []).map((route) => route.id),
  universe: (ctx) => operations(ctx),
  wired: (ctx, feature, platform, ids) => {
    const problems = [];
    const operationsById = ctx.universes.get('routes');
    for (const id of ids) {
      const declaredRoute = (feature.routes ?? []).find((route) => route.id === id);
      if (platform in (declaredRoute?.absent ?? {})) continue;
      if (platform !== 'server' && (declaredRoute?.callers ?? []).includes(LEGACY_CALLER)) continue;
      const { method, path } = operationsById.get(id);
      if (platform === 'web' && !webCalls(ctx, feature, path)) {
        problems.push(
          `the route ${id} is declared but no web file under ${(feature.code.web ?? []).join(', ') || 'its code'} calls route('${path}', ...); call it through the typed route helper`,
        );
      }
      if (platform === 'ios') {
        const name = iosOperation(method, path);
        if (!clientFunctions(ctx).has(name))
          problems.push(
            `the route ${id} is declared but the iOS client generates no ${name}; add it to the openapi generator filter, or drop the route from this feature`,
          );
        else if (!iosCalls(ctx, feature, name))
          problems.push(
            `the route ${id} is declared but no file under ${(feature.code.ios ?? []).join(', ') || 'its code'} calls ${name}; call it, or add ios to absent with a reason`,
          );
      }
      if (platform === 'server') {
        const declared = (feature.routes ?? []).find((route) => route.id === id);
        for (const key of ['auth', 'rate', 'write']) {
          if (key in declared)
            problems.push(
              `the route ${id} declares ${key}, which openapi.json does not carry yet, so it cannot be checked; remove it until apispec emits it`,
            );
        }
      }
    }
    return problems;
  },
});
