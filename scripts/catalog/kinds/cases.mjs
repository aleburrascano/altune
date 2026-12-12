import { defineKind, prefixMatch } from '../kind.mjs';

const casePaths = (ctx) =>
  ctx.memo(
    'casePaths',
    () =>
      new Map(
        [ctx.config.sources.cases]
          .flat()
          .flatMap((dir) => ctx.files.list(dir))
          .filter((path) => path.endsWith('.json'))
          .map((path) => [path, { path }]),
      ),
  );

export default defineKind({
  name: 'cases',
  specificity: prefixMatch('/'),
  derivedFrom: 'nothing: a case is always claimed',
  describe: (id) => `the case file ${id}`,
  universe: (ctx) => casePaths(ctx),
  verify: (ctx) => {
    const problems = [];
    const swiftOnly = ctx.config.roots.ios.onlyCases;
    for (const [id, owners] of ctx.owners.get('cases')) {
      const feature = ctx.features.get(owners[0]);
      if (id.startsWith(`${swiftOnly}/`) && !('web' in feature.absent)) {
        problems.push({
          feature: feature.id,
          message: `the case ${id} is loaded by Swift tests only, so web has nothing to run it; declare web absent with a reason`,
        });
      }
    }
    return problems;
  },
});
