import { defineKind, prefixMatch } from '../kind.mjs';
import { presentPlatforms } from '../model.mjs';

const SHOWN_ON = ['web', 'ios'];

function keys(ctx) {
  return ctx.memo('stringKeys', () => {
    const out = new Map();
    for (const path of ctx.files
      .list(ctx.config.sources.strings)
      .filter((file) => file.endsWith('.json'))) {
      for (const [key, value] of Object.entries(ctx.files.readJson(path))) {
        out.set(key, {
          key,
          file: path,
          platforms:
            typeof value === 'object' && Array.isArray(value.platforms)
              ? value.platforms
              : SHOWN_ON,
        });
      }
    }
    return out;
  });
}

const entries = (feature) =>
  (feature.strings ?? []).map((entry) => (typeof entry === 'string' ? { prefix: entry } : entry));

export default defineKind({
  name: 'strings',
  specificity: prefixMatch('.'),
  claimsOf: (feature) => entries(feature).map((entry) => entry.prefix),
  derivedFrom: 'nothing: a string is always claimed by prefix',
  describe: (id) => `the string ${id}`,
  universe: (ctx) => keys(ctx),
  verify: (ctx) => {
    const problems = [];
    const universe = ctx.universes.get('strings');
    for (const [id, owners] of ctx.owners.get('strings')) {
      const feature = ctx.features.get(owners[0]);
      const entry = entries(feature)
        .filter((candidate) => prefixMatch('.')(candidate.prefix, id) >= 0)
        .sort((a, b) => b.prefix.length - a.prefix.length)[0];
      const allowed = entry?.platforms ?? presentPlatforms(feature, ctx.platforms);
      for (const platform of universe.get(id).platforms) {
        if (!allowed.includes(platform))
          problems.push({
            feature: feature.id,
            message: `the string ${id} is shown on ${platform}, which this feature does not have; drop ${platform} from the key's platforms, or build the feature there`,
          });
      }
    }
    return problems;
  },
});
