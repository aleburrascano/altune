import { readFileSync } from 'node:fs';
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';
import { createFiles, Unreadable } from './files.mjs';
import { CatalogProblems, parseConfig } from './model.mjs';

export const CONFIG_FILE = 'spec/catalog.config.json';

export function readConfig(file) {
  let text;
  try {
    text = readFileSync(file, 'utf8');
  } catch (err) {
    throw new Unreadable(
      `cannot read the catalog config ${file}, so nothing was checked: ${err.message}`,
    );
  }
  try {
    return parseConfig(text, file);
  } catch (err) {
    if (err instanceof CatalogProblems) throw new Unreadable(err.problems.join('\n'));
    throw err;
  }
}

export async function createContext(root, configFile = join(root, CONFIG_FILE)) {
  const config = readConfig(configFile);
  const kinds = [];
  for (const name of config.kinds) {
    try {
      kinds.push(
        (await import(pathToFileURL(join(import.meta.dirname, 'kinds', `${name}.mjs`)))).default,
      );
    } catch (err) {
      throw new Unreadable(
        `the kind adapter ${name} named in ${configFile} cannot be loaded: ${err.message}`,
      );
    }
  }
  const cache = new Map();
  const memo = (key, build) => {
    if (!cache.has(key)) cache.set(key, build());
    return cache.get(key);
  };
  return { root, config, kinds, files: createFiles(root), memo };
}
