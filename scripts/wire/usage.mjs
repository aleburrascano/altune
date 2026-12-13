#!/usr/bin/env node
import { writeFileSync } from 'node:fs';
import { fieldConsumers, routeConsumers } from './consumers.mjs';
import { iosStatuses } from './ios.mjs';
import { opsRoutes, opsStatuses } from './ops.mjs';
import { overseerStatuses } from './overseer.mjs';
import { readReaders } from './readers.mjs';
import { ALL_CLIENTS, CATALOG, CLIENTS, checkUsage, countStatuses, readCatalog } from './rules.mjs';
import { readSpec, responseFields, schemaProps } from './spec.mjs';
import { webStatuses } from './web.mjs';

const usage = `usage: usage.mjs [--root <dir>] [--triage <file>]   holds every response field of apps/api/openapi.json to ${CATALOG}: each client that consumes a route returning the field (spec/features says which) uses it or declares it absent with a reason; --triage writes the field, its consumers, their statuses and what the spec says the field is, as a TSV, and still checks; exit 0 pass, 1 a rule is broken, 2 usage or unreadable tree`;

function parseArgs(argv) {
  const options = { root: process.cwd(), triage: undefined };
  for (let index = 0; index < argv.length; index += 1) {
    const flag = argv[index];
    const value = argv[index + 1];
    if ((flag === '--root' || flag === '--triage') && value !== undefined) {
      options[flag.slice(2)] = value;
      index += 1;
    } else {
      console.error(usage);
      process.exit(2);
    }
  }
  return options;
}

function complete(fields, found, fallback) {
  const status = new Map();
  for (const key of fields.keys()) status.set(key, found.get(key) ?? fallback);
  return status;
}

function describe({ definition, target, optional }) {
  const parts = [];
  const type = Array.isArray(definition.type) ? definition.type.join('|') : definition.type;
  const named = definition.$ref?.split('/').pop() ?? definition.items?.$ref?.split('/').pop();
  const shape = target?.type ?? type ?? (named ? 'object' : 'any');
  parts.push([shape, definition.format, named && `(${named})`].filter(Boolean).join(' '));
  parts.push(optional ? 'optional' : 'always sent');
  const values = definition.enum ?? target?.enum;
  if (values) parts.push(`one of ${values.join(', ')}`);
  const description = definition.description ?? target?.description;
  if (description) parts.push(description);
  return parts.join('; ').replaceAll(/\s+/g, ' ');
}

function writeTriage(path, fields, consumers, status) {
  const rows = ['field\tconsumers\tweb\tios\toverseer\tops\tnote'];
  for (const [key, field] of fields) {
    const who = consumers.get(key);
    const cells = ALL_CLIENTS.map((client) => (who.has(client) ? status[client].get(key) : 'n/a'));
    const names = ALL_CLIENTS.filter((client) => who.has(client)).join(',') || 'none';
    rows.push([key, names, ...cells, describe(field)].join('\t'));
  }
  writeFileSync(path, `${rows.join('\n')}\n`);
}

function report(failures, counts, total, uncovered) {
  for (const line of failures) console.log(`wire-usage: ${line}`);
  console.log(
    `wire-usage: ${total} response fields, ${uncovered} of them on routes no client consumes`,
  );
  for (const client of ALL_CLIENTS) {
    const { consumed, ...states } = counts[client];
    const cells = Object.entries(states).map(([state, count]) => `${state} ${count}`);
    console.log(`wire-usage: ${client}: ${consumed} fields it consumes: ${cells.join(', ')}`);
  }
  const cpu = process.cpuUsage();
  const seconds = (cpu.user + cpu.system) / 1e6;
  console.log(
    `wire-usage: ${failures.length} problem(s) in ${(performance.now() / 1000).toFixed(1)}s, ${seconds.toFixed(1)}s of CPU`,
  );
}

const options = parseArgs(process.argv.slice(2));
try {
  const read = readSpec(options.root);
  const fields = responseFields(read);
  const props = schemaProps(fields);
  const byRoute = routeConsumers(options.root);
  const scripts = opsRoutes(options.root, read.routes);
  for (const id of scripts.keys()) byRoute.set(id, new Set([...(byRoute.get(id) ?? []), 'ops']));
  const consumers = fieldConsumers(fields, read.routes, byRoute);
  const readers = readReaders(options.root);
  const status = {
    web: complete(
      fields,
      webStatuses(options.root, fields, readers.web, read.routes).status,
      'not-decoded',
    ),
    ios: complete(fields, iosStatuses(options.root, props, readers.ios).status, 'unused'),
    overseer: complete(fields, overseerStatuses(options.root, props).status, 'unused'),
    ops: complete(fields, opsStatuses(fields, read.routes, scripts), 'unused'),
  };
  if (options.triage) writeTriage(options.triage, fields, consumers, status);
  const failures = checkUsage({ fields, consumers, status, catalog: readCatalog(options.root) });
  const uncovered = [...consumers.values()].filter(
    (who) => !CLIENTS.some((client) => who.has(client)),
  ).length;
  report(failures, countStatuses(fields, consumers, status), fields.size, uncovered);
  process.exit(failures.length === 0 ? 0 : 1);
} catch (error) {
  console.error(`wire-usage: ${error.message}`);
  process.exit(2);
}
