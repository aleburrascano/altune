import { valueProblem } from './events.mjs';

const IDENTIFIER = /^[a-z][a-z0-9_]*$/;
const RANGE = /^(\d+)-(\d+)$/;
const COMPARABLE = ['boolean', 'integer', 'number', 'enum'];
const ORDERED = ['integer', 'number'];
const ALIAS = { start: 's', end: 'e', otherwise: 'e' };

function snake(stem) {
  return stem.replace(/[A-Z]/g, (c) => `_${c.toLowerCase()}`).replace(/^_/, '');
}

const FORMS = [
  [/^(.+)WithinMs$/, '<=', (stem) => `${snake(stem)}_ms`],
  [/^max([A-Z].*)$/, '<=', snake],
  [/^(.+)AtMost$/, '<=', snake],
  [/^(.+)Max$/, '<=', snake],
  [/^(.+)Min$/, '>=', snake],
  [/^not([A-Z].*)$/, '<>', snake],
];

function candidates(key) {
  if (key === 'endWithinMs') return [{ field: 'elapsed_ms', op: '<=', role: 'end' }];
  const found = [];
  for (const [pattern, op, toField] of FORMS) {
    const match = pattern.exec(key);
    if (match !== null) found.push({ field: toField(match[1]), op });
  }
  found.push({ field: snake(key), op: '=' });
  return found;
}

function operatorHint(key) {
  const stem = key.endsWith('Ms') ? `${key.slice(0, -2)}WithinMs` : `${key}Max`;
  return `${stem} (<=), ${key}Min (>=) or a range string such as '1-5'`;
}

function typed(where, key, field, op, role, value, idKinds, problems) {
  if (!COMPARABLE.includes(field.type)) {
    problems.push(
      `${where}: ${field.name} is of type ${field.type}; only boolean, integer, number and enum fields can be compared`,
    );
    return undefined;
  }
  if (Array.isArray(value)) return typedList(where, key, field, op, role, value, idKinds, problems);
  if (op === '=' && typeof value === 'string' && field.type === 'integer' && RANGE.test(value)) {
    const [low, high] = value.split('-').map(Number);
    const problem =
      low > high
        ? 'the range starts above its end'
        : (valueProblem(field, idKinds, low) ?? valueProblem(field, idKinds, high));
    if (problem !== undefined) problems.push(`${where}: ${problem}`);
    return problem === undefined
      ? { key, role, field, op: 'between', value: [low, high] }
      : undefined;
  }
  if (op === '=' && ORDERED.includes(field.type)) {
    problems.push(
      `${where}: the numeric field ${field.name} needs an operator in the key; rename it ${operatorHint(key)}`,
    );
    return undefined;
  }
  if (op !== '=' && op !== '<>' && !ORDERED.includes(field.type)) {
    problems.push(`${where}: ${field.name} is of type ${field.type}, so ${op} does not apply`);
    return undefined;
  }
  const problem = valueProblem(field, idKinds, value);
  if (problem !== undefined) {
    problems.push(`${where}: ${field.name} ${problem}`);
    return undefined;
  }
  return { key, role, field, op, value };
}

function listProblem(field, op, values, idKinds) {
  if (field.type !== 'enum' || (op !== '=' && op !== '<>'))
    return `${field.name} is of type ${field.type}; only an enum field takes a list, as a value or after not`;
  if (values.length === 0) return `${field.name}: a list needs at least one value`;
  if (new Set(values).size !== values.length) return `${field.name}: a list names each value once`;
  const wrong = values.map((v) => valueProblem(field, idKinds, v)).find((p) => p !== undefined);
  return wrong === undefined ? undefined : `${field.name} ${wrong}`;
}

function typedList(where, key, field, op, role, values, idKinds, problems) {
  const problem = listProblem(field, op, values, idKinds);
  if (problem !== undefined) {
    problems.push(`${where}: ${problem}`);
    return undefined;
  }
  return { key, role, field, op: op === '=' ? 'IN' : 'NOT IN', value: values };
}

function resolveKey(where, key, value, sides, idKinds, problems) {
  const tried = [];
  for (const candidate of candidates(key)) {
    tried.push(candidate.field);
    for (const side of sides.filter(
      (s) => candidate.role === undefined || s.role === candidate.role,
    )) {
      const field = side.event.fields.find((f) => f.name === candidate.field);
      if (field !== undefined)
        return typed(
          `${where}.${key}`,
          key,
          field,
          candidate.op,
          side.role,
          value,
          idKinds,
          problems,
        );
    }
  }
  problems.push(
    `${where}.${key}: no field ${tried.join(' or ')} on ${sides.map((s) => s.event.name).join(' or ')}`,
  );
  return undefined;
}

export function resolvePredicates(where, entries, sides, idKinds, problems) {
  const resolved = entries.map(({ key, value }) =>
    resolveKey(where, key, value, sides, idKinds, problems),
  );
  return resolved.filter((p) => p !== undefined);
}

function expression(predicate, alias) {
  const { field, role } = predicate;
  if (!IDENTIFIER.test(field.name))
    throw new Error(`field name ${JSON.stringify(field.name)} is not a safe SQL identifier`);
  const text = `${alias ?? ALIAS[role]}.payload->>'${field.name}'`;
  if (field.type === 'integer') return `(${text})::bigint`;
  if (field.type === 'number') return `(${text})::double precision`;
  if (field.type === 'boolean') return `(${text})::boolean`;
  return text;
}

function literal(field, value) {
  if (field.type === 'enum') return `'${value.replaceAll("'", "''")}'`;
  return String(value);
}

function conditionOf(predicate, alias) {
  const { field, op, value } = predicate;
  if (op === 'between')
    return `(${expression(predicate, alias)} BETWEEN ${value[0]} AND ${value[1]})`;
  if (op === 'IN' || op === 'NOT IN')
    return `(${expression(predicate, alias)} ${op} (${value.map((v) => literal(field, v)).join(', ')}))`;
  return `(${expression(predicate, alias)} ${op} ${literal(field, value)})`;
}

export function predicatesSql(predicates, alias) {
  return predicates.length === 0
    ? 'TRUE'
    : predicates.map((predicate) => conditionOf(predicate, alias)).join(' AND ');
}

export function holds(predicate, value) {
  switch (predicate.op) {
    case '<=':
      return value <= predicate.value;
    case '>=':
      return value >= predicate.value;
    case '<>':
      return value !== predicate.value;
    case 'between':
      return value >= predicate.value[0] && value <= predicate.value[1];
    case 'IN':
      return predicate.value.includes(value);
    case 'NOT IN':
      return !predicate.value.includes(value);
    default:
      return value === predicate.value;
  }
}
