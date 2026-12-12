import { isTestFile } from '../files.mjs';
import { defineKind, sourceFiles } from '../kind.mjs';

const WEB_IMPORT = /@shared\/icons|\bIconName\b|<Icon\b/;
const IOS_USE = /\bIcon\.(\w+)/g;
const QUOTED = /(['"`])([A-Za-z][A-Za-z0-9]*)\1/g;

function used(ctx, feature, platform, keys) {
  const found = new Set();
  const extensions = platform === 'web' ? ['.ts', '.tsx'] : ['.swift'];
  for (const path of sourceFiles(ctx, feature.code[platform] ?? [], extensions)) {
    if (isTestFile(path)) continue;
    const text = ctx.files.read(path);
    if (platform === 'ios') {
      for (const match of text.matchAll(IOS_USE)) if (keys.has(match[1])) found.add(match[1]);
    } else if (WEB_IMPORT.test(text)) {
      for (const match of text.matchAll(QUOTED)) if (keys.has(match[2])) found.add(match[2]);
    }
  }
  return found;
}

export default defineKind({
  name: 'icons',
  field: null,
  shared: true,
  derivedFrom: 'the icons the code of that feature draws',
  describe: (id) => `the icon ${id}`,
  universe: (ctx) =>
    new Map(Object.keys(ctx.files.readJson(ctx.config.sources.icons)).map((key) => [key, { key }])),
  derive: (ctx, universe) => {
    const keys = new Set(universe.keys());
    const derived = new Map();
    for (const feature of ctx.features.values()) {
      for (const platform of ['web', 'ios']) {
        for (const key of used(ctx, feature, platform, keys))
          derived.set(key, new Set([...(derived.get(key) ?? []), feature.id]));
      }
    }
    return derived;
  },
});
