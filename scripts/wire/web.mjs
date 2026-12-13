import {
  isGeneratedPath,
  isTestPath,
  loadProgram,
  propertyDeclarations,
  resolveSymbol,
  walk,
} from './program.mjs';
import { schemaProps as schemaPropsOf } from './spec.mjs';

const DECODER_PATH = /(^|\/)adapters\/http\//;
const MIN_EXPLAINED = 0.5;

function globToRegExp(glob) {
  return new RegExp(`^${glob.replaceAll(/[.+?^${}()|[\]\\]/g, '\\$&').replaceAll('*', '.*')}$`);
}

export function webStatuses(root, fields, readers, routes) {
  const schemaProps = schemaPropsOf(fields);
  const { ts, checker, files } = loadProgram(root, 'web');
  const sources = files.filter(
    ({ rel }) => rel.startsWith('src/') && !isTestPath(rel) && !isGeneratedPath(rel),
  );

  const referencesTo = new Map();
  for (const { file } of sources) {
    walk(ts, file, (node) => {
      if (!ts.isIdentifier(node) || isImportName(ts, node)) return;
      const symbol = resolveSymbol(ts, checker, node);
      if (!symbol) return;
      if (!referencesTo.has(symbol)) referencesTo.set(symbol, []);
      referencesTo.get(symbol).push(node);
    });
  }

  const declared = new Set();
  for (const { file } of sources) {
    walk(ts, file, (node) => {
      for (const declaration of declarationsRead(ts, checker, node)) declared.add(declaration);
    });
  }

  const readMembers = new Map();
  for (const declaration of declared) {
    if (!isInterfaceMember(declaration)) continue;
    const name = declaration.name.text;
    if (!readMembers.has(name)) readMembers.set(name, []);
    readMembers.get(name).push(declaration);
  }
  const viaSupertype = new Map();
  const isUsed = (declaration) => {
    if (declared.has(declaration)) return true;
    if (!isInterfaceMember(declaration)) return false;
    if (!viaSupertype.has(declaration)) {
      const owner = interfaceType(declaration.parent);
      viaSupertype.set(
        declaration,
        (readMembers.get(declaration.name.text) ?? []).some(
          (read) =>
            read.parent !== declaration.parent &&
            sameMembers(read.parent, declaration.parent) &&
            checker.isTypeAssignableTo(owner, interfaceType(read.parent)),
        ),
      );
    }
    return viaSupertype.get(declaration);
  };

  const bridges = Object.entries(readers).map(([typeName, glob]) => bridgeOf(typeName, glob));

  const reads = [];
  for (const { file, rel } of sources) {
    walk(ts, file, (node) => {
      const read = fieldsRead(node);
      const helper = read && ts.isCallExpression(read.node);
      if (read && (DECODER_PATH.test(rel) || helper || payloadOwners(read.group) !== undefined)) {
        reads.push({ ...read, rel });
      }
    });
  }

  const routeCallCache = new Map();
  const outcomes = new Map();
  for (const read of reads) {
    const trace = { terminal: false, targets: new Set(), seen: new Set() };
    follow(read.node, trace);
    outcomes.set(read, trace.terminal || [...trace.targets].some(isUsed));
  }

  const groups = new Map();
  for (const read of reads) {
    if (!groups.has(read.group)) groups.set(read.group, []);
    groups.get(read.group).push(read);
  }

  const status = new Map();
  const mark = (key, used) => {
    status.set(key, status.get(key) === 'used' || used ? 'used' : 'decoded-unused');
  };
  const readsByNode = new Map(reads.map((read) => [read.node, read]));
  const ownerCache = new Map();
  const ownersOfGroup = (base) => {
    if (!ownerCache.has(base)) {
      ownerCache.set(base, []);
      const members = groups.get(base);
      const names = new Set(members.map((read) => read.name));
      ownerCache.set(
        base,
        payloadOwners(base) ??
          ownersByRoute(names, nestedSchemasOf(members), schemaProps) ??
          ownersByRoute(names, routeSchemasOf(members), schemaProps) ??
          ownersOf(names, schemaProps),
      );
    }
    return ownerCache.get(base);
  };
  for (const [base, members] of groups) {
    for (const schema of ownersOfGroup(base)) {
      for (const read of members) {
        if (schemaProps.get(schema).has(read.name))
          mark(`${schema}.${read.name}`, outcomes.get(read));
      }
    }
  }
  for (const bridge of bridges) {
    for (const [name, declaration] of bridge.properties) {
      for (const schema of bridge.schemas) {
        if (schemaProps.get(schema).has(name)) mark(`${schema}.${name}`, isUsed(declaration));
      }
    }
  }
  return { status };

  function isInterfaceMember(declaration) {
    return (
      ts.isPropertySignature(declaration) &&
      ts.isIdentifier(declaration.name) &&
      ts.isInterfaceDeclaration(declaration.parent)
    );
  }

  function sameMembers(left, right) {
    const names = (declaration) =>
      declaration.members
        .map((member) => member.name?.text)
        .sort()
        .join(',');
    return names(left) === names(right);
  }

  function interfaceType(declaration) {
    return checker.getDeclaredTypeOfSymbol(checker.getSymbolAtLocation(declaration.name));
  }

  function bridgeOf(typeName, glob) {
    const pattern = globToRegExp(glob);
    const schemas = [...schemaProps.keys()].filter((name) => pattern.test(name));
    let found;
    for (const { file } of sources) {
      walk(ts, file, (node) => {
        if (ts.isInterfaceDeclaration(node) && node.name.text === typeName) found = node;
      });
    }
    if (!found)
      throw new Error(
        `spec/wire/readers.json names ${typeName}, which apps/web does not declare as an interface`,
      );
    if (schemas.length === 0) throw new Error(`spec/wire/readers.json: no schema matches ${glob}`);
    const properties = new Map();
    for (const member of found.members) {
      if (ts.isPropertySignature(member) && ts.isIdentifier(member.name)) {
        properties.set(member.name.text, member);
      }
    }
    return { schemas, properties };
  }

  function nestedSchemasOf(members) {
    const found = new Set();
    for (const fn of new Set(members.map((read) => enclosingFunction(ts, read.node)))) {
      const name = functionName(ts, fn);
      const symbol = name && resolveSymbol(ts, checker, name);
      const feeds = [];
      for (const use of referencesTo.get(symbol) ?? []) {
        const call = use.parent;
        if (use === name || !ts.isCallExpression(call)) continue;
        if (call.expression === use) feeds.push(call.arguments[0]);
        else feeds.push(...call.arguments.filter((argument) => argument !== use));
      }
      if (
        !name &&
        ts.isCallExpression(fn.parent) &&
        ts.isPropertyAccessExpression(fn.parent.expression)
      ) {
        feeds.push(fn.parent.expression.expression);
      }
      for (const argument of feeds) {
        for (const parent of readsFeeding(argument, new Set())) {
          if (parent.group === members[0].group) continue;
          for (const schema of ownersOfGroup(parent.group)) {
            const definition = fields.get(`${schema}.${parent.name}`)?.definition;
            const target = definition?.$ref ?? definition?.items?.$ref;
            if (target) found.add(target.split('/').pop());
          }
        }
      }
    }
    return found;
  }

  function readsFeeding(argument, seen) {
    if (!argument) return [];
    if (readsByNode.has(argument)) return [readsByNode.get(argument)];
    if (!ts.isIdentifier(argument)) return [];
    const parameter = resolveSymbol(ts, checker, argument)?.declarations?.find(ts.isParameter);
    const fn = parameter?.parent;
    if (!fn || seen.has(fn)) return [];
    seen.add(fn);
    const name = functionName(ts, fn);
    const symbol = name && resolveSymbol(ts, checker, name);
    const index = fn.parameters.indexOf(parameter);
    return (referencesTo.get(symbol) ?? []).flatMap((use) =>
      use !== name && ts.isCallExpression(use.parent) && use.parent.expression === use
        ? readsFeeding(use.parent.arguments[index], seen)
        : [],
    );
  }

  function routeSchemasOf(members) {
    const found = new Set();
    for (const read of members) {
      for (const schema of schemasAround(read.node, new Set())) found.add(schema);
    }
    return found;
  }

  function schemasAround(start, seen) {
    for (let node = start; node; node = node.parent) {
      const calls = routeCallsIn(node);
      if (calls.length > 0) return new Set(calls.flatMap(schemasOfRouteCall));
      const symbol = nameOfFunction(node);
      if (symbol && node !== start) return schemasCalling(node, symbol, seen);
    }
    return new Set();
  }

  function schemasCalling(fn, symbol, seen) {
    const found = new Set();
    if (seen.has(fn)) return found;
    seen.add(fn);
    for (const ref of referencesTo.get(symbol) ?? []) {
      if (ref.parent === fn || ts.isVariableDeclaration(ref.parent)) continue;
      for (const schema of schemasAround(ref, seen)) found.add(schema);
    }
    return found;
  }

  function nameOfFunction(node) {
    if (ts.isFunctionDeclaration(node) && node.name) return resolveSymbol(ts, checker, node.name);
    if (
      (ts.isArrowFunction(node) || ts.isFunctionExpression(node)) &&
      ts.isVariableDeclaration(node.parent) &&
      ts.isIdentifier(node.parent.name)
    ) {
      return resolveSymbol(ts, checker, node.parent.name);
    }
    return undefined;
  }

  function routeCallsIn(root) {
    if (routeCallCache.has(root)) return routeCallCache.get(root);
    const calls = [];
    walk(ts, root, (node) => {
      if (
        ts.isCallExpression(node) &&
        ts.isIdentifier(node.expression) &&
        node.expression.text === 'route' &&
        node.arguments.length > 0 &&
        ts.isStringLiteralLike(node.arguments[0])
      ) {
        calls.push({ path: node.arguments[0].text, method: methodOf(node) });
      }
    });
    routeCallCache.set(root, calls);
    return calls;
  }

  function methodOf(routeCall) {
    const call = routeCall.parent;
    if (!ts.isCallExpression(call) || !ts.isPropertyAccessExpression(call.expression)) {
      return undefined;
    }
    const verb = call.expression.name.text;
    if (verb === 'get') return 'GET';
    if (verb === 'send' && call.arguments[0] && ts.isStringLiteralLike(call.arguments[0])) {
      return call.arguments[0].text.toUpperCase();
    }
    return undefined;
  }

  function schemasOfRouteCall({ path, method }) {
    const found = [];
    for (const [id, schemas] of routes) {
      const [verb, routePath] = id.split(' ');
      if (routePath === path && (method === undefined || verb === method)) found.push(...schemas);
    }
    return found;
  }

  function payloadOwners(base) {
    const declarations = typeof base === 'object' && base.declarations ? base.declarations : [];
    const owners = new Set();
    for (const bridge of bridges) {
      for (const [name, declaration] of bridge.properties) {
        if (!declarations.includes(declaration)) continue;
        for (const schema of bridge.schemas) {
          const ref = fields.get(`${schema}.${name}`)?.definition.$ref;
          if (ref) owners.add(ref.split('/').pop());
        }
      }
    }
    return owners.size > 0 ? [...owners].filter((schema) => schemaProps.has(schema)) : undefined;
  }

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
        return followAssignment(parent.left, trace);
      }
      if (ts.isNewExpression(parent) && parent.arguments?.includes(current)) {
        return followConstructor(parent, parent.arguments.indexOf(current), trace);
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

  function followAssignment(left, trace) {
    if (ts.isIdentifier(left)) return followRefs(resolveSymbol(ts, checker, left), left, trace);
    const declarations = ts.isPropertyAccessExpression(left)
      ? (checker.getSymbolAtLocation(left.name)?.declarations ?? [])
      : [];
    if (declarations.length === 0) return settle(trace);
    for (const declaration of declarations) trace.targets.add(declaration);
  }

  function followConstructor(call, index, trace) {
    const declaration = checker.getResolvedSignature(call)?.declaration;
    const parameter = declaration?.body ? declaration.parameters[index] : undefined;
    if (!parameter || !ts.isIdentifier(parameter.name)) return settle(trace);
    if (parameter.modifiers?.length > 0) trace.targets.add(parameter);
    followRefs(resolveSymbol(ts, checker, parameter.name), parameter.name, trace);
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

  function isOpen(type) {
    return checker
      .getIndexInfosOfType(type)
      .some(
        (info) =>
          info.keyType.flags & ts.TypeFlags.String &&
          info.type.flags & (ts.TypeFlags.Unknown | ts.TypeFlags.Any),
      );
  }

  function baseOf(expression) {
    if (ts.isIdentifier(expression)) return resolveSymbol(ts, checker, expression);
    if (ts.isPropertyAccessExpression(expression))
      return checker.getSymbolAtLocation(expression.name);
    return undefined;
  }

  function fieldsRead(node) {
    let name;
    let from;
    if (ts.isPropertyAccessExpression(node)) {
      name = node.name.text;
      from = node.expression;
    } else if (
      ts.isElementAccessExpression(node) &&
      ts.isStringLiteralLike(node.argumentExpression)
    ) {
      name = node.argumentExpression.text;
      from = node.expression;
    } else if (
      ts.isCallExpression(node) &&
      node.arguments.length >= 2 &&
      ts.isStringLiteralLike(node.arguments[1])
    ) {
      name = node.arguments[1].text;
      from = node.arguments[0];
    } else return undefined;
    const type = checker.getTypeAtLocation(from);
    if (!ts.isCallExpression(node) && checker.getPropertyOfType(type, name)) return undefined;
    if (!isOpen(type)) return undefined;
    return { node, name, group: baseOf(from) ?? from };
  }

  function isFieldsBase(parent, current) {
    if (ts.isCallExpression(parent))
      return parent.arguments[0] === current && fieldsRead(parent) !== undefined;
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

function ownersByRoute(names, candidates, schemaProps) {
  const owners = [...candidates].filter((schema) => {
    const props = schemaProps.get(schema);
    if (!props) return false;
    let overlap = 0;
    for (const name of names) if (props.has(name)) overlap += 1;
    return overlap / names.size >= MIN_EXPLAINED;
  });
  return owners.length > 0 ? owners : undefined;
}

function ownersOf(names, schemaProps) {
  let best = [0, 0];
  let owners = [];
  const touched = [];
  for (const [schema, props] of schemaProps) {
    let overlap = 0;
    for (const name of names) if (props.has(name)) overlap += 1;
    if (overlap === 0) continue;
    touched.push(schema);
    const score = [overlap / names.size, overlap / (names.size + props.size - overlap)];
    const order = score[0] - best[0] || score[1] - best[1];
    if (order > 1e-9) {
      best = score;
      owners = [schema];
    } else if (Math.abs(order) <= 1e-9) owners.push(schema);
  }
  return best[0] < MIN_EXPLAINED ? touched : owners;
}

function isImportName(ts, identifier) {
  return (
    ts.isImportSpecifier(identifier.parent) ||
    ts.isImportClause(identifier.parent) ||
    ts.isNamespaceImport(identifier.parent) ||
    ts.isExportSpecifier(identifier.parent)
  );
}

function isWrite(ts, identifier) {
  const access = identifier.parent;
  if (!ts.isPropertyAccessExpression(access) || access.name !== identifier) return false;
  const assignment = access.parent;
  return (
    ts.isBinaryExpression(assignment) && isAssignment(ts, assignment) && assignment.left === access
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
    if (isWrite(ts, node)) return [];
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
