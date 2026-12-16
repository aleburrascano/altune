import { keyName } from '../keyName.js';

const PAGE_HOSTS = new Set(['window', 'self', 'globalThis']);
const MEMBER_HOSTS = new Set(['navigator', 'document']);
const PROJECT_SOURCE = /^(?:\.|@\/|@(?:features|shared|generated|testing|fonts)(?:\/|$)|#)/;
const PACKAGE_NAME = /^(?:@[^/]+\/)?[^/]+/;
const GLOB_TOKENS = /\*\*\/|\*|[.+?^${}()|[\]\\]/g;
const GLOB_MEANINGS = new Map([
  ['**/', '(?:.*/)?'],
  ['*', '[^/]*'],
]);

function patternOf(glob) {
  const body = glob.replace(GLOB_TOKENS, (token) => GLOB_MEANINGS.get(token) ?? `\\${token}`);
  return new RegExp(`(?:^|/)${body}$`);
}

function isInType(node) {
  return node.parent.type === 'TSTypeQuery' || node.parent.type === 'TSQualifiedName';
}

function withoutChain(node) {
  return node.parent.type === 'ChainExpression' || node.parent.type === 'TSNonNullExpression'
    ? withoutChain(node.parent)
    : node;
}

function destructuredNames(node) {
  const { parent } = node;
  const pattern =
    (parent.type === 'VariableDeclarator' && parent.init === node && parent.id) ||
    (parent.type === 'AssignmentExpression' && parent.right === node && parent.left);
  if (pattern?.type !== 'ObjectPattern') return undefined;
  return pattern.properties.map((property) =>
    property.type === 'Property' ? keyName(property.key, property.computed) : undefined,
  );
}

function usesOf(node, name) {
  const held = withoutChain(node);
  const { parent } = held;
  const isHost = PAGE_HOSTS.has(name);
  if (!isHost && !MEMBER_HOSTS.has(name)) return [{ node, name }];
  const nameOf = (member) => {
    if (member === undefined) return isHost ? name : `${name}[computed]`;
    return isHost ? member : `${name}.${member}`;
  };
  if (parent.type === 'MemberExpression' && parent.object === held) {
    const member = keyName(parent.property, parent.computed);
    if (isHost && member !== undefined) return usesOf(parent, member);
    return [{ node: parent, name: nameOf(member) }];
  }
  const members = destructuredNames(held);
  if (members) return members.map((member) => ({ node, name: nameOf(member) }));
  return [{ node, name }];
}

function ambientReferences(scope) {
  const declaredByConfig = scope.variables.filter((variable) => variable.defs.length === 0);
  return [...scope.through, ...declaredByConfig.flatMap((variable) => variable.references)].filter(
    (reference) => reference.isValueReference !== false,
  );
}

export default {
  meta: {
    type: 'problem',
    messages: {
      unlisted:
        "'{{name}}' is new to the app. Give it one home: add it to apps/web/eslint/capabilityHomes.js with the file that owns it, and call that file from everywhere else.",
      elsewhere:
        "'{{name}}' is used only in {{homes}}. Call its home, or move it to a shared module when a second module needs it (apps/web/eslint/capabilityHomes.js).",
    },
    schema: [
      {
        type: 'object',
        properties: {
          language: { type: 'array', items: { type: 'string' } },
          globals: {
            type: 'object',
            additionalProperties: { type: 'array', items: { type: 'string' }, minItems: 1 },
          },
          packages: {
            type: 'object',
            additionalProperties: { type: 'array', items: { type: 'string' }, minItems: 1 },
          },
        },
        required: ['language', 'globals', 'packages'],
        additionalProperties: false,
      },
    ],
  },
  create(context) {
    const [listed] = context.options;
    const language = new Set(listed.language);
    const filename = context.filename.replace(/\\/g, '/');

    function check(node, name, homes) {
      if (homes === undefined) {
        context.report({ node, messageId: 'unlisted', data: { name } });
      } else if (!homes.some((home) => patternOf(home).test(filename))) {
        context.report({ node, messageId: 'elsewhere', data: { name, homes: homes.join(', ') } });
      }
    }

    function checkSource(node) {
      const { source } = node;
      if (source?.type !== 'Literal' || PROJECT_SOURCE.test(source.value)) return;
      const [name] = PACKAGE_NAME.exec(source.value);
      check(source, name, Object.hasOwn(listed.packages, name) ? listed.packages[name] : undefined);
    }

    return {
      'Program:exit'(program) {
        for (const { identifier } of ambientReferences(context.sourceCode.getScope(program))) {
          if (isInType(identifier)) continue;
          for (const { node, name } of usesOf(identifier, identifier.name)) {
            if (language.has(name)) continue;
            check(
              node,
              name,
              Object.hasOwn(listed.globals, name) ? listed.globals[name] : undefined,
            );
          }
        }
      },
      ImportDeclaration: checkSource,
      ImportExpression: checkSource,
      ExportNamedDeclaration: checkSource,
      ExportAllDeclaration: checkSource,
    };
  },
};
