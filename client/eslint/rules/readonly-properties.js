module.exports = {
  meta: {
    type: 'suggestion',
    fixable: 'code',
    messages: {
      readonlyProperty:
        'Wire data is read, never edited in place: mark `{{name}}` readonly. Build a new object when a value changes.',
    },
    schema: [],
  },
  create(context) {
    return {
      TSPropertySignature(node) {
        if (node.readonly) return;
        context.report({
          node,
          messageId: 'readonlyProperty',
          data: { name: context.sourceCode.getText(node.key) },
          fix: (fixer) => fixer.insertTextBefore(node, 'readonly '),
        });
      },
    };
  },
};
