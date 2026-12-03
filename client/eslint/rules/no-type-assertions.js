function isUniqueSymbolDeclaration(statement) {
  return (
    statement.type === 'VariableDeclaration' &&
    statement.declare === true &&
    statement.declarations.every(
      (declarator) =>
        declarator.id.typeAnnotation?.typeAnnotation.type === 'TSTypeOperator' &&
        declarator.id.typeAnnotation.typeAnnotation.operator === 'unique',
    )
  );
}

function declaredNames(statement) {
  return statement.declarations.map((declarator) => declarator.id.name);
}

function unwrap(statement) {
  return statement.type === 'ExportNamedDeclaration' && statement.declaration
    ? statement.declaration
    : statement;
}

function brandKeys(typeNode) {
  const members = typeNode.type === 'TSIntersectionType' ? typeNode.types : [typeNode];
  return members
    .filter((member) => member.type === 'TSTypeLiteral')
    .flatMap((literal) => literal.members)
    .filter((member) => member.type === 'TSPropertySignature' && member.computed)
    .map((member) => member.key)
    .filter((key) => key.type === 'Identifier')
    .map((key) => key.name);
}

function brandsDeclaredIn(program) {
  const statements = program.body.map(unwrap);
  const symbols = new Set(
    statements.filter(isUniqueSymbolDeclaration).flatMap((statement) => declaredNames(statement)),
  );
  return new Set(
    statements
      .filter((statement) => statement.type === 'TSTypeAliasDeclaration')
      .filter((alias) => brandKeys(alias.typeAnnotation).some((key) => symbols.has(key)))
      .map((alias) => alias.id.name),
  );
}

function isConstAssertion(typeNode) {
  return (
    typeNode.type === 'TSTypeReference' &&
    typeNode.typeName.type === 'Identifier' &&
    typeNode.typeName.name === 'const'
  );
}

function isBrandConstruction(typeNode, brands) {
  return (
    typeNode.type === 'TSTypeReference' &&
    typeNode.typeName.type === 'Identifier' &&
    brands.has(typeNode.typeName.name)
  );
}

module.exports = {
  meta: {
    type: 'problem',
    messages: {
      cast: 'A type assertion tells the compiler what it cannot check. Parse the value at its boundary with a decoder from @shared/apiClient, narrow it with a type guard, or type the source. Only `as const` and the construction of a branded type in the file that declares the brand are allowed.',
    },
    schema: [],
  },
  create(context) {
    let brands = new Set();
    function check(node) {
      const typeNode = node.typeAnnotation;
      if (isConstAssertion(typeNode) || isBrandConstruction(typeNode, brands)) return;
      context.report({ node, messageId: 'cast' });
    }
    return {
      Program(node) {
        brands = brandsDeclaredIn(node);
      },
      TSAsExpression: check,
      TSTypeAssertion: check,
    };
  },
};
