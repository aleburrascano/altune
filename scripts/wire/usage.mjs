#!/usr/bin/env node
import { writeFileSync } from 'node:fs';
import { expoStatuses } from './expo.mjs';
import { iosStatuses } from './ios.mjs';
import { CATALOG, CLIENTS, checkUsage, countStatuses, readCatalog } from './rules.mjs';
import { responseFields, schemaProps } from './spec.mjs';
import { webStatuses } from './web.mjs';

const usage = `usage: usage.mjs [--root <dir>] [--triage <file>]   holds every response field of apps/api/openapi.json to ${CATALOG}: each client uses it or declares it absent with a reason; --triage writes the field, web, expo and ios status and what the spec says the field is, as a TSV, and still checks; exit 0 pass, 1 a rule is broken, 2 usage or unreadable tree`;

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

function writeTriage(path, fields, status) {
  const rows = ['field\tweb\texpo\tios\tnote'];
  for (const [key, field] of fields) {
    rows.push(
      [key, ...CLIENTS.map((client) => status[client].get(key)), describe(field)].join('\t'),
    );
  }
  writeFileSync(path, `${rows.join('\n')}\n`);
}

function report(failures, counts, total, seconds) {
  for (const line of failures) console.log(`wire-usage: ${line}`);
  console.log(`wire-usage: ${total} response fields`);
  for (const client of CLIENTS) {
    const cells = Object.entries(counts[client]).map(([state, count]) => `${state} ${count}`);
    console.log(`wire-usage: ${client}: ${cells.join(', ')}`);
  }
  console.log(`wire-usage: ${failures.length} problem(s) in ${seconds.toFixed(1)}s`);
}

const options = parseArgs(process.argv.slice(2));
const started = performance.now();
try {
  const fields = responseFields(options.root);
  const props = schemaProps(fields);
  const status = {
    web: complete(fields, webStatuses(options.root, props).status, 'not-decoded'),
    expo: complete(fields, expoStatuses(options.root, props).status, 'unused'),
    ios: complete(fields, iosStatuses(options.root, props).status, 'unused'),
  };
  if (options.triage) writeTriage(options.triage, fields, status);
  const failures = checkUsage({ fields, status, catalog: readCatalog(options.root) });
  report(
    failures,
    countStatuses(fields, status),
    fields.size,
    (performance.now() - started) / 1000,
  );
  process.exit(failures.length === 0 ? 0 : 1);
} catch (error) {
  console.error(`wire-usage: ${error.message}`);
  process.exit(2);
}
