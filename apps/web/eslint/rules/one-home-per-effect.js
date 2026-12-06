const MESSAGES = {
  clock:
    'Read the wall clock through wallNow() or nowIso() from @shared/timing, so one place owns it and tests control it.',
  http: 'Send HTTP only from the adapters/http home of its module, which owns the timeout, the headers and the failure mapping (see apps/web/src/README.md).',
  console:
    'Log through the logger in @shared/log (warn or error), so one place owns where warnings go and tests can record them.',
  secureStore:
    'Use the keychain through createAuthStorage in @shared/auth, the only module that imports expo-secure-store.',
  webStorage:
    'Use web storage through browserStorage in @shared/files, the only module that reads localStorage or sessionStorage.',
  asyncStorage:
    'This app does not use AsyncStorage: store through createAuthStorage (keychain) or browserStorage (web) instead.',
};

const GLOBAL_HOSTS = new Set(['globalThis', 'window', 'self']);
const HTTP_NAMES = new Set(['fetch', 'XMLHttpRequest', 'EventSource', 'WebSocket']);
const WEB_STORAGE_NAMES = new Set(['localStorage', 'sessionStorage']);
const PACKAGE_EFFECTS = new Map([
  ['expo-secure-store', 'secureStore'],
  ['@react-native-async-storage/async-storage', 'asyncStorage'],
]);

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

function keyName(key, computed) {
  if (!computed && key.type === 'Identifier') return key.name;
  if (key.type === 'Literal') return String(key.value);
  if (key.type === 'TemplateLiteral' && key.expressions.length === 0)
    return key.quasis[0].value.cooked;
  return undefined;
}

function propertyName(member) {
  return keyName(member.property, member.computed);
}

function packageEffect(source) {
  return typeof source === 'string' ? PACKAGE_EFFECTS.get(source) : undefined;
}

function isGlobalHost(context, node) {
  if (node.type === 'MemberExpression') {
    return GLOBAL_HOSTS.has(propertyName(node)) && isGlobalHost(context, node.object);
  }
  return (
    node.type === 'Identifier' && GLOBAL_HOSTS.has(node.name) && isGlobalReference(context, node)
  );
}

function isGlobalConsole(context, node) {
  return node.type === 'Identifier' && node.name === 'console' && isGlobalReference(context, node);
}

function isGlobalDate(context, node) {
  if (node.type === 'Identifier') return node.name === 'Date' && isGlobalReference(context, node);
  if (node.type === 'MemberExpression') {
    return propertyName(node) === 'Date' && isGlobalHost(context, node.object);
  }
  return false;
}

function isDateNow(context, node) {
  return (
    node.type === 'MemberExpression' &&
    propertyName(node) === 'now' &&
    isGlobalDate(context, node.object)
  );
}

const KEYED_NODES = new Set([
  'Property',
  'PropertyDefinition',
  'MethodDefinition',
  'TSAbstractMethodDefinition',
  'TSAbstractPropertyDefinition',
  'TSEnumMember',
  'TSPropertySignature',
  'TSMethodSignature',
]);

function isTypeOnly(node) {
  return node.importKind === 'type' || node.exportKind === 'type';
}

function isTypeOnlyDeclaration(node) {
  return isTypeOnly(node) || (node.specifiers?.length > 0 && node.specifiers.every(isTypeOnly));
}

function isModuleSpecifierName(node) {
  const parent = node.parent;
  if (parent.type === 'ImportSpecifier' || parent.type === 'ImportDefaultSpecifier') return true;
  if (parent.type !== 'ExportSpecifier') return false;
  return parent.parent.source != null || parent.exported === node;
}

function checkPattern(pattern, init, report, context) {
  if (isGlobalConsole(context, init)) {
    for (const property of pattern.properties) report(property, 'console');
    return;
  }
  if (!isGlobalHost(context, init)) return;
  for (const property of pattern.properties) {
    if (property.type !== 'Property') continue;
    const effect = effectOfGlobalName(keyName(property.key, property.computed));
    if (effect !== undefined) report(property, effect);
  }
}

function isPropertyKey(node) {
  const parent = node.parent;
  if (parent.type === 'MemberExpression') return parent.property === node && !parent.computed;
  return KEYED_NODES.has(parent.type) && parent.key === node && !parent.computed;
}

const TYPE_LEVEL_PARENTS = new Set([
  'TSTypeQuery',
  'TSTypeReference',
  'TSQualifiedName',
  'TSClassImplements',
  'TSInterfaceHeritage',
]);

function isTypeLevel(node) {
  return TYPE_LEVEL_PARENTS.has(node.parent.type);
}

function isTypeHeritage(node) {
  let current = node;
  while (current.parent.type === 'MemberExpression') current = current.parent;
  const { type } = current.parent;
  return type === 'TSInterfaceHeritage' || type === 'TSClassImplements';
}

function isCallee(node) {
  return node.parent.type === 'CallExpression' && node.parent.callee === node;
}

function effectOfGlobalName(name) {
  if (HTTP_NAMES.has(name)) return 'http';
  if (WEB_STORAGE_NAMES.has(name)) return 'webStorage';
  return undefined;
}

function requireSource(node) {
  return (
    node.type === 'CallExpression' &&
    node.callee.type === 'Identifier' &&
    node.callee.name === 'require' &&
    node.arguments[0]?.type === 'Literal'
  );
}

function homeOf(filename, homes) {
  return homes.some((home) => filename === home || filename.endsWith(`/${home}`));
}

export default {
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
    const report = (node, effect) => {
      if (!homeOf(filename, homes[effect] ?? [])) context.report({ node, messageId: effect });
    };
    const reportSource = (node, source) => {
      const effect = packageEffect(source);
      if (effect !== undefined) report(node, effect);
    };

    return {
      CallExpression(node) {
        const { callee } = node;
        if (
          callee.type === 'Identifier' &&
          HTTP_NAMES.has(callee.name) &&
          isGlobalReference(context, callee)
        ) {
          report(node, 'http');
        }
        if (isGlobalDate(context, callee)) report(node, 'clock');
        if (requireSource(node)) reportSource(node, node.arguments[0].value);
      },
      MemberExpression(node) {
        if (isTypeHeritage(node)) return;
        if (isDateNow(context, node)) report(node, 'clock');
        const name = propertyName(node);
        if (HTTP_NAMES.has(name) && isGlobalHost(context, node.object)) report(node, 'http');
        if (WEB_STORAGE_NAMES.has(name) && isGlobalHost(context, node.object)) {
          report(node, 'webStorage');
        }
        if (
          isGlobalConsole(context, node.object) ||
          (name === 'console' && isGlobalHost(context, node.object))
        ) {
          report(node, 'console');
        }
      },
      Identifier(node) {
        if (isPropertyKey(node) || isCallee(node) || isTypeLevel(node)) return;
        if (isModuleSpecifierName(node)) return;
        const effect = effectOfGlobalName(node.name);
        if (effect !== undefined && isGlobalReference(context, node)) report(node, effect);
      },
      VariableDeclarator(node) {
        if (node.id.type === 'ObjectPattern' && node.init != null) {
          checkPattern(node.id, node.init, report, context);
        }
      },
      AssignmentExpression(node) {
        if (node.left.type === 'ObjectPattern')
          checkPattern(node.left, node.right, report, context);
      },
      AssignmentPattern(node) {
        if (node.left.type === 'ObjectPattern')
          checkPattern(node.left, node.right, report, context);
      },
      ImportDeclaration(node) {
        if (!isTypeOnlyDeclaration(node)) reportSource(node, node.source.value);
      },
      ExportNamedDeclaration(node) {
        if (node.source != null && !isTypeOnlyDeclaration(node)) {
          reportSource(node, node.source.value);
        }
      },
      ExportAllDeclaration(node) {
        if (node.exportKind !== 'type') reportSource(node, node.source.value);
      },
      ImportExpression(node) {
        if (node.source.type === 'Literal') reportSource(node, node.source.value);
      },
      NewExpression(node) {
        const { callee } = node;
        if (node.arguments.length === 0 && isGlobalDate(context, callee)) report(node, 'clock');
      },
    };
  },
};
