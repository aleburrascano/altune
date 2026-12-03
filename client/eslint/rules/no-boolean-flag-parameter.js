function isBooleanLiteral(node) {
  return node.type === 'Literal' && typeof node.value === 'boolean';
}

function isBooleanParameter(param) {
  if (param.type === 'AssignmentPattern') {
    return param.left.type === 'Identifier' && isBooleanLiteral(param.right);
  }
  return (
    param.type === 'Identifier' && param.typeAnnotation?.typeAnnotation.type === 'TSBooleanKeyword'
  );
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

function conditionAround(identifier) {
  let current = identifier;
  while (isNegation(current.parent) || current.parent.type === 'LogicalExpression') {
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
