import { keyName } from '../keyName.js';

const MESSAGES = {
  clock:
    'Read the wall clock through wallNow() or nowIso() from @shared/timing, so one place owns it and tests control it.',
  http: 'Send HTTP only from the adapters/http home of its module, which owns the timeout, the headers and the failure mapping (see apps/web/src/README.md).',
  console:
    'Log through the logger in @shared/log (warn or error), so one place owns where warnings go and tests can record them.',
  retry:
    'Retry a download through the DownloadsPort that src/web fills. Only features/download sends the request, so one song has one retry at a time and its row follows it.',
  webStorage:
    'Keep a device setting through @shared/devicePrefs. Only the storage homes in apps/web/eslint/capabilityHomes.js read localStorage or sessionStorage.',
  credentials:
    'Only @shared/apiClient sets the Authorization header, with the token, correlation id and deadline of every API call: call client.call(...), or client.request(...) for a long-running raw reply (see apps/web/src/shared/apiClient/README.md).',
};

const BEARER_TEXT = /^bearer\s/i;
const AUTHORIZATION_NAME = /^authorization$/i;
const RETRY_PATH = /^(\/v1\/tracks\/.*)?\/retry(\?.*)?$/;

const GLOBAL_HOSTS = new Set(['globalThis', 'window', 'self']);
const HTTP_NAMES = new Set(['fetch', 'XMLHttpRequest', 'EventSource', 'WebSocket']);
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
  return keyName(member.property, member.computed);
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

function setsAuthorizationMember(target) {
  return (
    target.type === 'MemberExpression' &&
    !target.computed &&
    AUTHORIZATION_NAME.test(target.property.name)
  );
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
        if (setsAuthorizationMember(node.left)) report(node.left, 'credentials');
      },
      AssignmentPattern(node) {
        if (node.left.type === 'ObjectPattern')
          checkPattern(node.left, node.right, report, context);
      },
      NewExpression(node) {
        const { callee } = node;
        if (node.arguments.length === 0 && isGlobalDate(context, callee)) report(node, 'clock');
      },
      Literal(node) {
        if (typeof node.value !== 'string') return;
        if (BEARER_TEXT.test(node.value) || AUTHORIZATION_NAME.test(node.value)) {
          report(node, 'credentials');
        }
        if (node.parent.type !== 'TSPropertySignature' && RETRY_PATH.test(node.value)) {
          report(node, 'retry');
        }
      },
      TemplateElement(node) {
        if (RETRY_PATH.test(node.value.cooked ?? '')) report(node, 'retry');
        if (BEARER_TEXT.test(node.value.cooked ?? '')) report(node, 'credentials');
      },
      Property(node) {
        const named = node.key.type === 'Identifier' && AUTHORIZATION_NAME.test(node.key.name);
        if (!node.computed && named) report(node, 'credentials');
      },
    };
  },
};
