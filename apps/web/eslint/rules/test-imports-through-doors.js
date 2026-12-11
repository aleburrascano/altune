import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { importSourceVisitors, stringLiteralValue } from '../importSources.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const CLIENT_ROOT = path.resolve(__dirname, '..', '..');
const MODULE_FILE = /^src\/(?:(features|shared)\/([^/]+)|(web))(?:\/(.*))?$/;
const DOOR_REST = /^(index(\.tsx?)?)?$/;
const ALIAS_TARGETS = [
  ['@features/', 'src/features/'],
  ['@shared/', 'src/shared/'],
  ['@generated/', 'src/generated/'],
  ['@/', 'src/'],
];
const DOORS_A_ROLE_MAY_IMPORT = {
  features: new Set(['shared']),
  shared: new Set(['shared']),
  web: new Set(['features', 'shared']),
};
const GENERATED_DIR = 'src/generated/';
const JEST_MODULE_CALLS = ['requireActual', 'requireMock'];

const moduleOf = (file) => {
  const match = MODULE_FILE.exec(file);
  if (!match) return null;
  const [, role, name, web, rest = ''] = match;
  return web
    ? { role: 'web', name: 'web', door: '@/web', rest }
    : { role, name, door: `${role === 'features' ? '@features' : '@shared'}/${name}`, rest };
};

const targetFile = (importPath, importer) => {
  if (importPath.startsWith('.')) return path.posix.join(path.posix.dirname(importer), importPath);
  const alias = ALIAS_TARGETS.find(([prefix]) => importPath.startsWith(prefix));
  return alias ? path.posix.normalize(alias[1] + importPath.slice(alias[0].length)) : null;
};

const isAllowed = (own, target) => {
  if (target.role === own.role && target.name === own.name) return true;
  return DOOR_REST.test(target.rest) && DOORS_A_ROLE_MAY_IMPORT[own.role].has(target.role);
};

export default {
  meta: {
    type: 'problem',
    messages: {
      behindDoor:
        "A test in {{module}} must not import '{{path}}'. It reaches the parts of {{module}} directly, other modules only through the doors {{module}} may import ({{door}} is {{module}}'s own door), and helpers through @testing/. Read apps/web/src/README.md.",
    },
    schema: [],
  },
  create(context) {
    const importer = path.relative(CLIENT_ROOT, context.filename).split(path.sep).join('/');
    const own = moduleOf(importer);
    if (!own) return {};
    const check = (specifier) => {
      const importPath = stringLiteralValue(specifier);
      const file = importPath && targetFile(importPath, importer);
      const target = file && moduleOf(file);
      if (!file?.startsWith('src/') || file.startsWith(GENERATED_DIR)) return;
      if (target && isAllowed(own, target)) return;
      context.report({
        node: specifier,
        messageId: 'behindDoor',
        data: { module: own.name, path: importPath, door: own.door },
      });
    };
    return importSourceVisitors(check, JEST_MODULE_CALLS);
  },
};
