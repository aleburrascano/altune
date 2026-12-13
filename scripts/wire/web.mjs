import {
  isGeneratedPath,
  isTestPath,
  loadProgram,
  propertyDeclarations,
  resolveSymbol,
  walk,
} from './program.mjs';

const DECODER_PATH = /(^|\/)adapters\/http\//;
const ADAPTER_PATH = /(^|\/)adapters\//;

export function webStatuses(root, schemaProps) {
  const { ts, checker, files } = loadProgram(root, 'web');
  const sources = files.filter(
    ({ rel }) => rel.startsWith('src/') && !isTestPath(rel) && !isGeneratedPath(rel),
  );
  const decoders = sources.filter(({ rel }) => DECODER_PATH.test(rel));
  const consumers = sources.filter(({ rel }) => !ADAPTER_PATH.test(rel));

  const referencesTo = new Map();
  for (const { file } of decoders) {
    walk(ts, file, (node) => {
      if (!ts.isIdentifier(node) || isImportName(ts, node)) return;
      const symbol = resolveSymbol(ts, checker, node);
      if (!symbol) return;
      if (!referencesTo.has(symbol)) referencesTo.set(symbol, []);
      referencesTo.get(symbol).push(node);
    });
  }

  const declared = new Set();
  for (const { file } of consumers) {
    walk(ts, file, (node) => {
      for (const declaration of declarationsRead(ts, checker, node)) declared.add(declaration);
    });
  }

  const reads = [];
  for (const { file, rel } of decoders) {
    walk(ts, file, (node) => {
      const read = fieldsRead(node);
      if (read) reads.push({ ...read, rel });
    });
  }

  const outcomes = new Map();
  for (const read of reads) {
    const trace = { terminal: false, targets: new Set(), seen: new Set() };
    follow(read.node, trace);
    outcomes.set(read, trace.terminal || [...trace.targets].some((target) => declared.has(target)));
  }

  const groups = new Map();
  for (const read of reads) {
    if (!groups.has(read.group)) groups.set(read.group, []);
    groups.get(read.group).push(read);
  }

  const status = new Map();
  for (const members of groups.values()) {
    const names = new Set(members.map((read) => read.name));
    for (const schema of ownersOf(names, schemaProps)) {
      for (const read of members) {
        if (!schemaProps.get(schema).has(read.name)) continue;
        const key = `${schema}.${read.name}`;
        const was = status.get(key);
        status.set(key, was === 'used' || outcomes.get(read) ? 'used' : 'decoded-unused');
      }
    }
  }
  return { status };

  function follow(start, trace) {
    let current = start;
    for (;;) {
      const parent = current.parent;
      if (!parent) return settle(trace);
      if (ts.isPropertyAssignment(parent) && parent.initializer === current)
        return target(parent, trace);
      if (ts.isShorthandPropertyAssignment(parent)) return target(parent, trace);
      if (ts.isVariableDeclaration(parent) && parent.initializer === current) {
        return followVariable(parent.name, trace);
      }
      if (ts.isBinaryExpression(parent) && isAssignment(ts, parent) && parent.right === current) {
        return ts.isIdentifier(parent.left) ? followSymbol(parent.left, trace) : settle(trace);
      }
      if (ts.isReturnStatement(parent)) return followFunction(enclosingFunction(ts, parent), trace);
      if (ts.isArrowFunction(parent) && parent.body === current)
        return followFunction(parent, trace);
      if (isBranch(ts, parent, current) || ts.isExpressionStatement(parent)) {
        return settle(trace);
      }
      if (isFieldsBase(parent, current)) return settle(trace);
      if (!isTransparent(ts, parent, current)) return settle(trace);
      current = parent;
    }
  }

  function followVariable(name, trace) {
    if (!ts.isIdentifier(name)) return settle(trace);
    const symbol = resolveSymbol(ts, checker, name);
    followRefs(symbol, name, trace);
  }

  function followSymbol(identifier, trace) {
    followRefs(resolveSymbol(ts, checker, identifier), identifier, trace);
  }

  function followRefs(symbol, declaredAt, trace) {
    if (!symbol || trace.seen.has(symbol)) return;
    trace.seen.add(symbol);
    for (const reference of referencesTo.get(symbol) ?? []) {
      if (reference !== declaredAt) follow(reference, trace);
    }
  }

  function followFunction(fn, trace) {
    const name = functionName(ts, fn);
    const symbol = name && resolveSymbol(ts, checker, name);
    const refs = symbol ? (referencesTo.get(symbol) ?? []).filter((r) => r !== name) : [];
    if (refs.length === 0) return settle(trace);
    if (trace.seen.has(symbol)) return;
    trace.seen.add(symbol);
    for (const reference of refs) follow(reference, trace);
  }

  function target(assignment, trace) {
    const literal = assignment.parent;
    const type = checker.getContextualType(literal);
    const key = assignment.name;
    const name = ts.isIdentifier(key) || ts.isStringLiteral(key) ? key.text : undefined;
    const found =
      type && name ? propertyDeclarations(checker, type.getNonNullableType(), name) : [];
    if (found.length === 0) {
      trace.terminal = true;
      return;
    }
    for (const declaration of found) trace.targets.add(declaration);
  }

  function fieldsRead(node) {
    let name;
    if (ts.isPropertyAccessExpression(node)) name = node.name.text;
    else if (
      ts.isElementAccessExpression(node) &&
      ts.isStringLiteralLike(node.argumentExpression)
    ) {
      name = node.argumentExpression.text;
    } else return undefined;
    const type = checker.getTypeAtLocation(node.expression);
    if (checker.getPropertyOfType(type, name)) return undefined;
    const open = checker
      .getIndexInfosOfType(type)
      .some(
        (info) =>
          info.keyType.flags & ts.TypeFlags.String &&
          info.type.flags & (ts.TypeFlags.Unknown | ts.TypeFlags.Any),
      );
    if (!open) return undefined;
    const base = ts.isIdentifier(node.expression)
      ? resolveSymbol(ts, checker, node.expression)
      : undefined;
    return { node, name, group: base ?? node.expression };
  }

  function isFieldsBase(parent, current) {
    return (
      (ts.isPropertyAccessExpression(parent) || ts.isElementAccessExpression(parent)) &&
      parent.expression === current &&
      fieldsRead(parent) !== undefined
    );
  }
}

function settle(trace) {
  trace.terminal = true;
}

function ownersOf(names, schemaProps) {
  let best = 0;
  let owners = [];
  for (const [schema, props] of schemaProps) {
    let overlap = 0;
    for (const name of names) if (props.has(name)) overlap += 1;
    if (overlap === 0) continue;
    const score = overlap / (names.size + props.size - overlap);
    if (score > best + 1e-9) {
      best = score;
      owners = [schema];
    } else if (Math.abs(score - best) <= 1e-9) owners.push(schema);
  }
  return owners;
}

function isImportName(ts, identifier) {
  return (
    ts.isImportSpecifier(identifier.parent) ||
    ts.isImportClause(identifier.parent) ||
    ts.isNamespaceImport(identifier.parent) ||
    ts.isExportSpecifier(identifier.parent)
  );
}

function isAssignment(ts, binary) {
  return binary.operatorToken.kind === ts.SyntaxKind.EqualsToken;
}

function isBranch(ts, parent, current) {
  return (
    ((ts.isIfStatement(parent) || ts.isSwitchStatement(parent) || ts.isCaseClause(parent)) &&
      parent.expression === current) ||
    ((ts.isWhileStatement(parent) || ts.isDoStatement(parent)) && parent.expression === current) ||
    (ts.isForStatement(parent) && parent.condition === current) ||
    (ts.isConditionalExpression(parent) && parent.condition === current)
  );
}

function isTransparent(ts, parent, current) {
  if (ts.isCallExpression(parent) || ts.isNewExpression(parent)) return true;
  if (ts.isPropertyAccessExpression(parent) || ts.isElementAccessExpression(parent)) {
    return parent.expression === current;
  }
  if (ts.isConditionalExpression(parent)) return true;
  return (
    ts.isParenthesizedExpression(parent) ||
    ts.isAsExpression(parent) ||
    ts.isNonNullExpression(parent) ||
    ts.isSatisfiesExpression(parent) ||
    ts.isTypeAssertionExpression(parent) ||
    ts.isAwaitExpression(parent) ||
    ts.isPrefixUnaryExpression(parent) ||
    ts.isTypeOfExpression(parent) ||
    ts.isBinaryExpression(parent) ||
    ts.isArrayLiteralExpression(parent) ||
    ts.isSpreadElement(parent) ||
    ts.isTemplateSpan(parent) ||
    ts.isTemplateExpression(parent)
  );
}

function enclosingFunction(ts, node) {
  let current = node.parent;
  while (current && !ts.isFunctionLike(current)) current = current.parent;
  return current;
}

function functionName(ts, fn) {
  if (!fn) return undefined;
  if (ts.isFunctionDeclaration(fn)) return fn.name;
  const holder = fn.parent;
  if (holder && ts.isVariableDeclaration(holder) && ts.isIdentifier(holder.name))
    return holder.name;
  return undefined;
}

function declarationsRead(ts, checker, node) {
  if (ts.isIdentifier(node) && !isImportName(ts, node)) {
    const symbol = checker.getSymbolAtLocation(node);
    return (symbol?.declarations ?? []).filter((declaration) => declaration !== node.parent);
  }
  if (ts.isBindingElement(node) && ts.isObjectBindingPattern(node.parent)) {
    const key = node.propertyName ?? node.name;
    if (!ts.isIdentifier(key) && !ts.isStringLiteral(key)) return [];
    const type = checker.getTypeAtLocation(node.parent).getNonNullableType();
    return propertyDeclarations(checker, type, key.text);
  }
  if (ts.isStringLiteral(node) && ts.isElementAccessExpression(node.parent)) {
    return checker.getSymbolAtLocation(node)?.declarations ?? [];
  }
  return [];
}
