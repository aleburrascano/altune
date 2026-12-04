module.exports = {
  meta: {
    type: 'suggestion',
    fixable: 'code',
    messages: {
      readonlyProperty:
        'Wire data is read, never edited in place: mark `{{name}}` readonly. Build a new object when a value changes.',
      readonlyIndex:
        'Wire data is read, never edited in place: mark this index signature readonly. Build a new object when a value changes.',
    },
    schema: [],
  },
  create(context) {
    function addReadonly(fixer, node) {
      return fixer.insertTextBefore(node, 'readonly ');
    }
    return {
      TSPropertySignature(node) {
        if (node.readonly) return;
        context.report({
          node,
          messageId: 'readonlyProperty',
          data: { name: context.sourceCode.getText(node.key) },
          fix: (fixer) => addReadonly(fixer, node),
        });
      },
      TSIndexSignature(node) {
        if (node.readonly) return;
        context.report({
          node,
          messageId: 'readonlyIndex',
          fix: (fixer) => addReadonly(fixer, node),
        });
      },
    };
  },
};
