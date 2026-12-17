import { globSync, readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';

const ADAPTER_EXPORT =
  /export (?:type )?(?:\{([^}]*)\}|\*(?: as \w+)?) from '[^']*\/adapters\/[^']*'/g;
const EXPORTED_NAME = /(\w+)\s*$/;

function adapterNamesIn(door) {
  return [...door.matchAll(ADAPTER_EXPORT)].flatMap(([text, names]) => {
    if (names === undefined) throw new Error(`Name each adapter a door exports: ${text}`);
    return names.split(',').flatMap((name) => EXPORTED_NAME.exec(name)?.[1] ?? []);
  });
}

export function adaptersBehindDoors(app) {
  return globSync('src/{features,shared}/*/index.ts', { cwd: app })
    .map((door) => ({
      name: `@${dirname(door).slice('src/'.length)}`,
      importNames: adapterNamesIn(readFileSync(join(app, door), 'utf8')),
    }))
    .filter(({ importNames }) => importNames.length > 0);
}
