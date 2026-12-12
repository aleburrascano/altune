import { swiftCase } from '../../spec/iosEvents.mjs';
import { namedScreens } from '../../spec/iosScreens.mjs';
import { isTestFile } from '../files.mjs';
import { defineKind, sourceFiles } from '../kind.mjs';
import { eventCatalog } from './events.mjs';

const SPECIAL = {
  '/': /<Route\s+index\b/,
  '*': /path=["']\*["']/,
};

function webSources(ctx) {
  return ctx.memo('webScreenSources', () =>
    sourceFiles(ctx, [ctx.config.roots.web.source], ['.ts', '.tsx'])
      .filter((path) => !isTestFile(path))
      .map((path) => ctx.files.read(path)),
  );
}

function iosScreens(ctx) {
  return ctx.memo('iosScreens', () => {
    const files = sourceFiles(ctx, [ctx.config.roots.ios.app], ['.swift']);
    return namedScreens(files.map((path) => ({ path, text: ctx.files.read(path) })));
  });
}

function webHasRoute(ctx, route) {
  const texts = webSources(ctx);
  if (route in SPECIAL) return texts.some((text) => SPECIAL[route].test(text));
  return texts.some((text) =>
    ["'", '"', '`'].some((quote) => text.includes(`${quote}${route}${quote}`)),
  );
}

export default defineKind({
  name: 'screens',
  derivedFrom: 'nothing: a screen is always claimed',
  describe: (id) => `the screen ${id}`,
  universe: (ctx) => new Map(eventCatalog(ctx).screens.map((screen) => [screen.name, screen])),
  wired: (ctx, _feature, platform, ids) => {
    if (platform !== 'web' && platform !== 'ios') return [];
    const universe = ctx.universes.get('screens');
    const problems = [];
    for (const id of ids) {
      const screen = universe.get(id);
      if (!screen.platforms.includes(platform)) continue;
      if (platform === 'web' && !webHasRoute(ctx, screen.route)) {
        problems.push(
          `the screen ${id} has route ${screen.route}, which no web source declares; add the route, or drop web from the screen's platforms with a senderReason`,
        );
      }
      if (platform === 'ios' && !iosScreens(ctx).has(swiftCase(id))) {
        problems.push(
          `the screen ${id} is never shown with .screenView(.${swiftCase(id)}) in ${ctx.config.roots.ios.app}; show it, or drop ios from the screen's platforms with a senderReason`,
        );
      }
    }
    return problems;
  },
});
