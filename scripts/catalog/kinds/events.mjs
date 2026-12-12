import { isServerSent, parseEventCatalog } from '../../spec/events.mjs';
import { defineKind } from '../kind.mjs';
import { presentPlatforms } from '../model.mjs';
import { sloDocs } from './sloDocs.mjs';

const SENDING = ['web', 'ios'];

export function eventCatalog(ctx) {
  return ctx.memo('eventCatalog', () =>
    parseEventCatalog(ctx.files.read(ctx.config.sources.events)),
  );
}

const isLive = (event) => event.status === 'live';

export default defineKind({
  name: 'events',
  derivedFrom: 'the start and end events the SLOs of that feature name',
  describe: (id) => `the event ${id}`,
  universe: (ctx) => new Map(eventCatalog(ctx).events.map((event) => [event.name, event])),
  derive: (ctx) => {
    const derived = new Map();
    for (const slo of sloDocs(ctx)) {
      if (slo.feature === undefined) continue;
      for (const name of slo.events)
        derived.set(name, new Set([...(derived.get(name) ?? []), slo.feature]));
    }
    return derived;
  },
  wired: (ctx, _feature, platform, ids) => {
    if (!SENDING.includes(platform)) return [];
    const universe = ctx.universes.get('events');
    return ids
      .map((id) => universe.get(id))
      .filter(
        (event) =>
          isLive(event) &&
          !isServerSent(event) &&
          !(platform in event.senders) &&
          event.senderReason === undefined,
      )
      .map(
        (event) =>
          `the event ${event.name} is live but the catalog says ${platform} does not send it; send it there, or give the event a senderReason`,
      );
  },
  verify: (ctx) => {
    const problems = [];
    const universe = ctx.universes.get('events');
    for (const [id, owners] of ctx.owners.get('events')) {
      const event = universe.get(id);
      if (!isLive(event)) continue;
      const feature = ctx.features.get(owners[0]);
      const present = presentPlatforms(feature, ctx.platforms);
      for (const sender of Object.keys(event.senders)) {
        if (SENDING.includes(sender) && !present.includes(sender)) {
          problems.push({
            feature: feature.id,
            message: `the live event ${id} is sent by ${sender}, where this feature is absent; remove ${sender} from its senders, or build the feature there`,
          });
        }
      }
    }
    return problems;
  },
});
