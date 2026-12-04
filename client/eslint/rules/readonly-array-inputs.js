const TRANSPARENT_PARENTS = new Set(['TSUnionType', 'TSIntersectionType', 'TSParenthesizedType']);

function isReadonlyOperator(node) {
  return node.type === 'TSTypeOperator' && node.operator === 'readonly';
}

function annotationOwner(arrayType) {
  let current = arrayType;
  while (TRANSPARENT_PARENTS.has(current.parent.type)) current = current.parent;
  const annotation = current.parent;
  if (annotation.type !== 'TSTypeAnnotation' || annotation.typeAnnotation !== current) return null;
  return annotation.parent;
}

const PARAMETER_HOLDERS = new Set(['Identifier', 'RestElement', 'ObjectPattern', 'ArrayPattern']);

function holdsData(owner) {
  if (owner === null) return false;
  if (owner.type === 'TSPropertySignature') return true;
  return PARAMETER_HOLDERS.has(owner.type) && isParameter(owner);
}

const FUNCTION_TYPES = new Set([
  'FunctionDeclaration',
  'FunctionExpression',
  'ArrowFunctionExpression',
  'TSDeclareFunction',
  'TSFunctionType',
  'TSMethodSignature',
  'TSEmptyBodyFunctionExpression',
  'TSConstructSignatureDeclaration',
  'TSCallSignatureDeclaration',
  'TSConstructorType',
]);

function isParameter(node) {
  let current = node;
  if (current.parent.type === 'AssignmentPattern' && current.parent.left === current) {
    current = current.parent;
  }
  const holder = current.parent;
  if (holder.type === 'TSParameterProperty') return true;
  return FUNCTION_TYPES.has(holder.type) && (holder.params ?? []).includes(current);
}

module.exports = {
  meta: {
    type: 'suggestion',
    fixable: 'code',
    messages: {
      readonlyArray:
        "An array that comes in as a parameter or a property is data to read, not a list to change: write `readonly {{element}}[]` so the callee cannot mutate its caller's array. Copy it first when you need to sort or edit it.",
    },
    schema: [],
  },
  create(context) {
    return {
      TSArrayType(node) {
        if (isReadonlyOperator(node.parent)) return;
        if (!holdsData(annotationOwner(node))) return;
        const element = context.sourceCode.getText(node.elementType);
        context.report({
          node,
          messageId: 'readonlyArray',
          data: { element },
          fix: (fixer) => fixer.insertTextBefore(node, 'readonly '),
        });
      },
    };
  },
};
