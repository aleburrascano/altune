import { existsSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

export const READERS = 'spec/wire/readers.json';

export function readReaders(root) {
  const path = join(root, READERS);
  if (!existsSync(path)) return { web: {}, ios: {} };
  let parsed;
  try {
    parsed = JSON.parse(readFileSync(path, 'utf8'));
  } catch (error) {
    throw new Error(`${READERS} is not valid JSON: ${error.message}`);
  }
  for (const [client, types] of Object.entries(parsed)) {
    if (client !== 'web' && client !== 'ios')
      throw new Error(`${READERS}: "${client}" is not a client with readers; only web and ios are`);
    for (const [type, glob] of Object.entries(types)) {
      if (typeof glob !== 'string')
        throw new Error(`${READERS}: ${type} must map to a schema name pattern`);
    }
  }
  return { web: {}, ios: {}, ...parsed };
}
