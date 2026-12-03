function isBooleanLiteral(node) {
  return node.type === 'Literal' && typeof node.value === 'boolean';
}

const ABSENT_TYPES = new Set(['TSUndefinedKeyword', 'TSNullKeyword']);

function isBooleanType(typeNode) {
  if (typeNode === undefined) return false;
  if (typeNode.type === 'TSBooleanKeyword') return true;
  if (typeNode.type !== 'TSUnionType') return false;
  const rest = typeNode.types.filter((member) => member.type !== 'TSBooleanKeyword');
  return rest.length < typeNode.types.length && rest.every((m) => ABSENT_TYPES.has(m.type));
}

function isBooleanParameter(param) {
  if (param.type === 'AssignmentPattern') {
    if (param.left.type !== 'Identifier') return false;
    return (
      isBooleanLiteral(param.right) || isBooleanType(param.left.typeAnnotation?.typeAnnotation)
    );
  }
  return param.type === 'Identifier' && isBooleanType(param.typeAnnotation?.typeAnnotation);
}

function parameterName(param) {
  return param.type === 'AssignmentPattern' ? param.left : param;
}

const TESTED_BY = new Set([
  'IfStatement',
  'ConditionalExpression',
  'WhileStatement',
  'DoWhileStatement',
  'ForStatement',
]);

function isNegation(node) {
  return node.type === 'UnaryExpression' && node.operator === '!';
}

const EQUALITY = new Set(['===', '!==', '==', '!=']);

function isComparisonWithBoolean(node) {
  return (
    node.type === 'BinaryExpression' &&
    EQUALITY.has(node.operator) &&
    (isBooleanLiteral(node.left) || isBooleanLiteral(node.right))
  );
}

function continuesCondition(node) {
  return isNegation(node) || node.type === 'LogicalExpression' || isComparisonWithBoolean(node);
}

function conditionAround(identifier) {
  let current = identifier;
  while (continuesCondition(current.parent)) {
    current = current.parent;
  }
  return current;
}

function branchesOn(reference) {
  const condition = conditionAround(reference.identifier);
  return TESTED_BY.has(condition.parent.type) && condition.parent.test === condition;
}

module.exports = {
  meta: {
    type: 'problem',
    messages: {
      flag: "Boolean flag parameter `{{name}}` makes one function do two jobs and `f(x, true)` unreadable. Split it into two named functions, or take a named union such as `'ok' | 'failed'`. A boolean that is only stored or passed on is fine.",
    },
    schema: [],
  },
  create(context) {
    function check(fn) {
      const declared = new Map(
        context.sourceCode.getDeclaredVariables(fn).map((variable) => [variable.name, variable]),
      );
      for (const param of fn.params) {
        if (!isBooleanParameter(param)) continue;
        const identifier = parameterName(param);
        if (!declared.get(identifier.name)?.references.some(branchesOn)) continue;
        context.report({ node: identifier, messageId: 'flag', data: { name: identifier.name } });
      }
    }
    return {
      FunctionDeclaration: check,
      FunctionExpression: check,
      ArrowFunctionExpression: check,
    };
  },
};
