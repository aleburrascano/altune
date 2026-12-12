import yaml from 'js-yaml';
import { Unreadable } from '../files.mjs';
import { isObject } from '../model.mjs';

const GLOBAL = '_global.yaml';

export function sloDocs(ctx) {
  return ctx.memo('slos', () => {
    const dir = ctx.config.sources.slos;
    const slos = [];
    for (const path of ctx.files.list(dir)) {
      if (!path.endsWith('.yaml') || path.endsWith(`/${GLOBAL}`)) continue;
      let docs;
      try {
        docs = yaml.loadAll(ctx.files.read(path));
      } catch (err) {
        if (err instanceof Unreadable) throw err;
        throw new Unreadable(
          `${path} is not valid YAML, so nothing was checked: ${err.message.split('\n')[0]}`,
        );
      }
      for (const doc of docs) {
        if (!isObject(doc) || doc.kind !== 'SLO' || !isObject(doc.metadata)) continue;
        const annotations = isObject(doc.metadata.annotations) ? doc.metadata.annotations : {};
        const labels = isObject(doc.metadata.labels) ? doc.metadata.labels : {};
        slos.push({
          name: doc.metadata.name,
          file: path,
          feature: typeof labels.feature === 'string' ? labels.feature : undefined,
          events: [annotations['altune.app/start'], annotations['altune.app/end']].filter(
            (name) => typeof name === 'string',
          ),
        });
      }
    }
    return slos;
  });
}
