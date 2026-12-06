module.exports = {
  meta: {
    type: 'problem',
    messages: {
      dropped:
        'A catch block must use the error it caught: log it with warn(), report it, or rethrow it. Dropping it hides the failure.',
    },
    schema: [],
  },
  create(context) {
    return {
      CatchClause(node) {
        if (node.param == null) {
          context.report({ node, messageId: 'dropped' });
          return;
        }
        const variables = context.sourceCode.getDeclaredVariables(node);
        const used = variables.some((variable) => variable.references.length > 0);
        if (!used) context.report({ node, messageId: 'dropped' });
      },
    };
  },
};
