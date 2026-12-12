import { defineKind } from '../kind.mjs';
import { sloDocs } from './sloDocs.mjs';

export default defineKind({
  name: 'slos',
  field: null,
  derivedFrom: 'the feature label of the SLO',
  describe: (id) => `the SLO ${id}`,
  universe: (ctx) => new Map(sloDocs(ctx).map((slo) => [slo.name, slo])),
  derive: (ctx) =>
    new Map(
      sloDocs(ctx)
        .filter((slo) => slo.feature !== undefined)
        .map((slo) => [slo.name, new Set([slo.feature])]),
    ),
});
