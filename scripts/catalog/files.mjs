import { existsSync, readdirSync, readFileSync, statSync } from 'node:fs';
import { join } from 'node:path';

export class Unreadable extends Error {
  constructor(message) {
    super(message);
    this.name = 'Unreadable';
  }
}

const SKIP_DIRS = new Set(['node_modules', '.build', '.git', 'dist', 'Generated', 'generated']);

export function createFiles(root) {
  const texts = new Map();
  const listings = new Map();

  const read = (path) => {
    if (!texts.has(path)) {
      try {
        texts.set(path, readFileSync(join(root, path), 'utf8'));
      } catch (err) {
        throw new Unreadable(`cannot read ${path}, so nothing was checked: ${err.message}`);
      }
    }
    return texts.get(path);
  };

  const readJson = (path) => {
    try {
      return JSON.parse(read(path));
    } catch (err) {
      if (err instanceof Unreadable) throw err;
      throw new Unreadable(`${path} is not valid JSON, so nothing was checked: ${err.message}`);
    }
  };

  const list = (dir) => {
    if (!listings.has(dir)) {
      const out = [];
      const visit = (current) => {
        let entries;
        try {
          entries = readdirSync(join(root, current), { withFileTypes: true });
        } catch (err) {
          throw new Unreadable(`cannot read ${current}, so nothing was checked: ${err.message}`);
        }
        for (const entry of entries.sort((a, b) => (a.name < b.name ? -1 : 1))) {
          const path = `${current}/${entry.name}`;
          if (entry.isDirectory()) {
            if (!SKIP_DIRS.has(entry.name)) visit(path);
          } else if (entry.isFile()) {
            out.push(path);
          }
        }
      };
      visit(dir);
      listings.set(dir, out);
    }
    return listings.get(dir);
  };

  const isDirectory = (path) =>
    existsSync(join(root, path)) && statSync(join(root, path)).isDirectory();
  const exists = (path) => existsSync(join(root, path));

  return { root, read, readJson, list, isDirectory, exists };
}

export const isTestFile = (path) =>
  /(^|\/)__tests__\//.test(path) ||
  /\.(test|spec)\.[jt]sx?$/.test(path) ||
  /Tests?(\/|\.swift$)/.test(path) ||
  /_test\.go$/.test(path);
