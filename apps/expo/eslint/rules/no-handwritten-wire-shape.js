const SNAKE_CASE_KEY = /^[a-z0-9]+(_[a-z0-9]+)+$/;
const CODEGEN_DECLARATION = /^(paths|components|SharedShape\d+)$/;

function snakeCaseKeyOf(property) {
  if (property.computed) return null;
  const { key } = property;
  if (key.type === 'Identifier') return SNAKE_CASE_KEY.test(key.name) ? key.name : null;
  if (key.type === 'Literal' && typeof key.value === 'string') {
    return SNAKE_CASE_KEY.test(key.value) ? key.value : null;
  }
  return null;
}

function outermostDeclaration(node) {
  let declaration = null;
  for (let ancestor = node.parent; ancestor; ancestor = ancestor.parent) {
    if (ancestor.type === 'TSInterfaceDeclaration' || ancestor.type === 'TSTypeAliasDeclaration') {
      declaration = ancestor;
    }
  }
  return declaration;
}

module.exports = {
  meta: {
    type: 'problem',
    messages: {
      handWritten:
        'Do not write the server field `{{name}}` by hand: take the shape from `WireSchemas` in `@shared/wire`, and derive a client type with `Override`, `Present`, `Optional` or `Pick`. See apps/expo/src/shared/wire/README.md.',
    },
    schema: [],
  },
  create(context) {
    return {
      TSPropertySignature(node) {
        const name = snakeCaseKeyOf(node);
        if (name === null) return;
        const declaration = outermostDeclaration(node);
        if (declaration !== null && CODEGEN_DECLARATION.test(declaration.id.name)) return;
        context.report({ node, messageId: 'handWritten', data: { name } });
      },
    };
  },
};
