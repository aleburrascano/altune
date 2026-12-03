const MESSAGES = {
  clock:
    'Read the wall clock through wallNow() or nowIso() from @shared/timing, so one place owns it and tests control it.',
  http: 'Send HTTP through the API client in @shared/apiClient, which owns the timeout, the headers and the failure mapping.',
};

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

function isDateNow(callee) {
  return (
    callee.type === 'MemberExpression' &&
    callee.object.type === 'Identifier' &&
    callee.object.name === 'Date' &&
    !callee.computed &&
    callee.property.name === 'now'
  );
}

module.exports = {
  meta: {
    type: 'problem',
    messages: MESSAGES,
    schema: [],
  },
  create(context) {
    return {
      CallExpression(node) {
        const { callee } = node;
        if (isDateNow(callee) && isGlobalReference(context, callee.object)) {
          context.report({ node, messageId: 'clock' });
        }
        if (
          callee.type === 'Identifier' &&
          callee.name === 'fetch' &&
          isGlobalReference(context, callee)
        ) {
          context.report({ node, messageId: 'http' });
        }
      },
      MemberExpression(node) {
        const parent = node.parent;
        const isCallee = parent.type === 'CallExpression' && parent.callee === node;
        if (isCallee || !isDateNow(node)) return;
        if (isGlobalReference(context, node.object)) {
          context.report({ node, messageId: 'clock' });
        }
      },
      NewExpression(node) {
        const { callee } = node;
        if (
          callee.type === 'Identifier' &&
          callee.name === 'Date' &&
          node.arguments.length === 0 &&
          isGlobalReference(context, callee)
        ) {
          context.report({ node, messageId: 'clock' });
        }
      },
    };
  },
};
