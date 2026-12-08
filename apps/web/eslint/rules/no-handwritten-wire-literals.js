const BUILD_METHODS = new Set(['build', 'buildList', 'create', 'createList']);

function keyName(property) {
  if (property.type !== 'Property') return null;
  if (property.key.type === 'Identifier' && !property.computed) return property.key.name;
  if (property.key.type === 'Literal') return String(property.key.value);
  return null;
}

function isBuilderCall(call, builderNames) {
  return (
    call.type === 'CallExpression' &&
    call.callee.type === 'MemberExpression' &&
    call.callee.object.type === 'Identifier' &&
    builderNames.has(call.callee.object.name) &&
    call.callee.property.type === 'Identifier' &&
    BUILD_METHODS.has(call.callee.property.name)
  );
}

function isFactoryDefinition(call) {
  return (
    call.type === 'CallExpression' &&
    call.callee.type === 'MemberExpression' &&
    call.callee.object.type === 'Identifier' &&
    call.callee.object.name === 'Factory' &&
    call.callee.property.type === 'Identifier' &&
    call.callee.property.name === 'define'
  );
}

function isInsideFactoryDefinition(node) {
  for (let ancestor = node.parent; ancestor; ancestor = ancestor.parent) {
    if (isFactoryDefinition(ancestor)) return true;
  }
  return false;
}

function isMatcherCall(call) {
  return (
    call.type === 'CallExpression' &&
    call.callee.type === 'MemberExpression' &&
    call.callee.property.type === 'Identifier' &&
    /^to[A-Z]/.test(call.callee.property.name)
  );
}

function isInsideExpectation(node) {
  let child = node;
  for (let ancestor = node.parent; ancestor; ancestor = ancestor.parent) {
    if (isMatcherCall(ancestor) && ancestor.arguments.includes(child)) return true;
    child = ancestor;
  }
  return false;
}

function isOverrideOfBuilder(node, builderNames) {
  return isBuilderCall(node.parent, builderNames) && node.parent.arguments.includes(node);
}

const FACTORY_HOME = /(^|[\\/])(testing|jest)[\\/]factories\.ts$/;

export default {
  meta: {
    type: 'problem',
    messages: {
      literal:
        'A hand-written {{type}} drifts from the wire shape. Build it with {{builder}}.build({ only, the, fields, this, test, reads }) from @testing/factories.',
    },
    schema: [
      {
        type: 'object',
        properties: {
          types: {
            type: 'object',
            additionalProperties: {
              type: 'object',
              properties: {
                keys: { type: 'array', items: { type: 'string' }, minItems: 1 },
                builder: { type: 'string' },
              },
              required: ['keys', 'builder'],
              additionalProperties: false,
            },
          },
        },
        required: ['types'],
        additionalProperties: false,
      },
    ],
  },
  create(context) {
    const wireTypes = Object.entries(context.options[0].types).map(([name, spec]) => ({
      name,
      builder: spec.builder,
      keys: spec.keys,
    }));
    const builderNames = new Set(wireTypes.map((wireType) => wireType.builder));
    const inFactoryHome = FACTORY_HOME.test(context.filename);
    return {
      ObjectExpression(node) {
        if (isOverrideOfBuilder(node, builderNames)) return;
        if (inFactoryHome && isInsideFactoryDefinition(node)) return;
        if (isInsideExpectation(node)) return;
        const written = new Set(node.properties.map(keyName));
        const matching = wireTypes.filter((wireType) =>
          wireType.keys.every((key) => written.has(key)),
        );
        if (matching.length === 0) return;
        const [mostSpecific] = matching.sort((a, b) => b.keys.length - a.keys.length);
        context.report({
          node,
          messageId: 'literal',
          data: { type: mostSpecific.name, builder: mostSpecific.builder },
        });
      },
    };
  },
};
