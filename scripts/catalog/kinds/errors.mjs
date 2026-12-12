import { defineKind, starMatch } from '../kind.mjs';

const namespaceOf = (entry) => entry.namespace ?? entry.code.split('.')[0];

function catalog(ctx) {
  return ctx.memo('errorCatalog', () => ctx.files.readJson(ctx.config.sources.errors));
}

export default defineKind({
  name: 'errors',
  specificity: starMatch,
  derivedFrom: 'the module that owns the error namespace',
  describe: (id) => `the error code ${id}`,
  universe: (ctx) => new Map(catalog(ctx).codes.map((entry) => [entry.code, entry])),
  derive: (ctx, universe) => {
    const { namespaces } = catalog(ctx);
    const derived = new Map();
    for (const [code, entry] of universe) {
      const owner = namespaces[namespaceOf(entry)]?.owner;
      const owners = [...ctx.features.values()]
        .filter((feature) => (feature.code.server ?? []).includes(owner))
        .map((feature) => feature.id);
      derived.set(code, new Set(owners));
    }
    return derived;
  },
  wired: (ctx, feature, platform, ids) => {
    if (platform !== 'server') return [];
    const universe = ctx.universes.get('errors');
    const modules = feature.code.server ?? [];
    return ids
      .filter((id) => !universe.get(id).returnedBy.some((module) => modules.includes(module)))
      .map(
        (id) =>
          `the error code ${id} is returned by ${universe.get(id).returnedBy.join(', ')}, none of this feature's modules; claim it in the feature that owns one of them`,
      );
  },
});
