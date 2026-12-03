const MESSAGES = {
  clock:
    'Read the wall clock through wallNow() or nowIso() from @shared/timing, so one place owns it and tests control it.',
  http: 'Send HTTP through the API client in @shared/apiClient, which owns the timeout, the headers and the failure mapping.',
  console:
    'Log through the logger in @shared/log (warn or error), so one place owns where warnings go and tests can record them.',
  storage:
    'Use storage through its adapter: the keychain through createAuthStorage in @shared/auth, web storage through browserStorage in @shared/files. Never reach for a storage package or localStorage or sessionStorage directly.',
};

const GLOBAL_HOSTS = new Set(['globalThis', 'window', 'self']);
const STORAGE_PACKAGES = new Set([
  'expo-secure-store',
  '@react-native-async-storage/async-storage',
]);
const WEB_STORAGE_NAMES = new Set(['localStorage', 'sessionStorage']);

function isGlobalReference(context, node) {
  const scope = context.sourceCode.getScope(node);
  let current = scope;
  while (current != null) {
    const variable = current.set.get(node.name);
    if (variable != null) return variable.defs.length === 0;
    current = current.upper;
  }
  return true;
}

function propertyName(member) {
  if (!member.computed) return member.property.name;
  return member.property.type === 'Literal' ? String(member.property.value) : undefined;
}

function isGlobalHost(context, node) {
  return (
    node.type === 'Identifier' && GLOBAL_HOSTS.has(node.name) && isGlobalReference(context, node)
  );
}

function isDateNow(context, callee) {
  return (
    callee.type === 'MemberExpression' &&
    callee.object.type === 'Identifier' &&
    callee.object.name === 'Date' &&
    propertyName(callee) === 'now' &&
    isGlobalReference(context, callee.object)
  );
}

function isGlobalFetchMember(context, node) {
  return (
    node.type === 'MemberExpression' &&
    propertyName(node) === 'fetch' &&
    isGlobalHost(context, node.object)
  );
}

function isGlobalConsoleMember(context, node) {
  if (node.object.type === 'Identifier' && node.object.name === 'console') {
    return isGlobalReference(context, node.object);
  }
  return propertyName(node) === 'console' && isGlobalHost(context, node.object);
}

function isWebStorageMember(node) {
  return node.type === 'MemberExpression' && WEB_STORAGE_NAMES.has(propertyName(node));
}

function isStorageRequire(node) {
  return (
    node.type === 'CallExpression' &&
    node.callee.type === 'Identifier' &&
    node.callee.name === 'require' &&
    node.arguments[0]?.type === 'Literal' &&
    STORAGE_PACKAGES.has(node.arguments[0].value)
  );
}

function isPropertyKey(node) {
  const parent = node.parent;
  return (
    (parent.type === 'MemberExpression' && parent.property === node && !parent.computed) ||
    (parent.type === 'Property' && parent.key === node && !parent.computed)
  );
}

function homeOf(filename, homes) {
  return homes.some((home) => filename === home || filename.endsWith(`/${home}`));
}

module.exports = {
  meta: {
    type: 'problem',
    messages: MESSAGES,
    schema: [
      {
        type: 'object',
        properties: {
          homes: {
            type: 'object',
            additionalProperties: { type: 'array', items: { type: 'string' } },
          },
        },
        additionalProperties: false,
      },
    ],
  },
  create(context) {
    const homes = context.options[0]?.homes ?? {};
    const filename = context.filename.replace(/\\/g, '/');
    const outside = (effect) => !homeOf(filename, homes[effect] ?? []);
    const report = (node, effect) => {
      if (outside(effect)) context.report({ node, messageId: effect });
    };

    return {
      CallExpression(node) {
        const { callee } = node;
        if (
          callee.type === 'Identifier' &&
          callee.name === 'fetch' &&
          isGlobalReference(context, callee)
        ) {
          report(node, 'http');
        }
        if (isStorageRequire(node)) report(node, 'storage');
      },
      MemberExpression(node) {
        if (isDateNow(context, node)) report(node, 'clock');
        if (isGlobalFetchMember(context, node)) report(node, 'http');
        if (isGlobalConsoleMember(context, node)) report(node, 'console');
        if (isWebStorageMember(node)) report(node, 'storage');
      },
      Identifier(node) {
        if (!WEB_STORAGE_NAMES.has(node.name) || isPropertyKey(node)) return;
        if (isGlobalReference(context, node)) report(node, 'storage');
      },
      ImportDeclaration(node) {
        if (STORAGE_PACKAGES.has(node.source.value)) report(node, 'storage');
      },
      NewExpression(node) {
        const { callee } = node;
        if (
          callee.type === 'Identifier' &&
          callee.name === 'Date' &&
          node.arguments.length === 0 &&
          isGlobalReference(context, callee)
        ) {
          report(node, 'clock');
        }
      },
    };
  },
};
