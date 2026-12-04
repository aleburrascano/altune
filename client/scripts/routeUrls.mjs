import { readdirSync } from 'node:fs';
import { join, relative, sep } from 'node:path';
import { fileURLToPath, pathToFileURL } from 'node:url';

const CLIENT_ROOT = fileURLToPath(new URL('..', import.meta.url));
const ROUTE_FILE = /\.(tsx?|jsx?)$/;
const GROUP = /^\(.*\)$/;
const USAGE = 'usage: routeUrls.mjs [app-dir]   prints one URL per route file, sorted';

function routeFiles(dir) {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const full = join(dir, entry.name);
    if (entry.isDirectory()) return routeFiles(full);
    return ROUTE_FILE.test(entry.name) ? [full] : [];
  });
}

export function urlOf(relativePath) {
  const segments = relativePath
    .replace(ROUTE_FILE, '')
    .split(sep)
    .filter((segment) => !GROUP.test(segment));
  if (segments.at(-1) === 'index') segments.pop();
  return `/${segments.join('/')}`;
}

export function routeUrls(appDir) {
  return routeFiles(appDir)
    .map((file) => relative(appDir, file))
    .filter((file) => file.split(sep).at(-1)?.replace(ROUTE_FILE, '') !== '_layout')
    .map(urlOf)
    .sort();
}

if (process.argv[1] !== undefined && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const [dir, ...extra] = process.argv.slice(2);
  if (extra.length > 0) {
    console.error(USAGE);
    process.exit(2);
  }
  try {
    console.log(routeUrls(dir ?? join(CLIENT_ROOT, 'src', 'app')).join('\n'));
  } catch (error) {
    console.error(`routeUrls: ${error.message}`);
    process.exit(1);
  }
}
