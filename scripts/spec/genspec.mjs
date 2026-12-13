#!/usr/bin/env node
import { execFileSync } from 'node:child_process';
import { existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { ErrorCatalogError, readErrorCatalog } from './errors.mjs';
import {
  CatalogError,
  EVENTS_FILE,
  isClientSent,
  isServerSent,
  readEventCatalog,
} from './events.mjs';
import { eventFieldsGo, FIELDS_GO } from './fieldsGo.mjs';
import { IOS_ERRORS_SWIFT, iosErrorsSwift } from './iosErrors.mjs';
import { IOS_EVENTS_DIR, iosEventFiles } from './iosEvents.mjs';
import { readJourneys } from './journeys.mjs';
import { readSloSpecs, SloSpecError } from './sloSpec.mjs';
import { UNDECLARED_SQL, undeclaredFieldsSql } from './undeclaredSql.mjs';
import { WEB_ERRORS_TS, webErrorsTs } from './webErrors.mjs';
import { WEB_EVENTS_TS, webEventsTs } from './webEvents.mjs';

const usage =
  'usage: genspec.mjs [--check] [root] | genspec.mjs --uses <event> [root]   writes the files generated from spec/ (the event catalog, spec/events/catalog.json, and the error catalog, spec/errors/codes.json); with --check it writes nothing and fails when a file differs from a fresh generation; with --uses it prints, one per line, each SLO in spec/slo that names the event as its start or end; exit 0 pass, 1 differs, a catalog is invalid or the event is unknown, 2 usage or a missing tool';

const MONITORING_GO = 'apps/api/platform/monitoring/internal/domain/event_types.generated.go';
const OPEN_EVENTS_GO = 'apps/api/platform/monitoring/internal/domain/open_events.generated.go';
const SEARCH_GO = 'apps/api/search/internal/domain/event_types.generated.go';
const CODES_GO = 'apps/api/shared/apierror/codes.generated.go';
const KIND_STATUS_GO = 'apps/api/shared/httpserver/kind_status.generated.go';
const AUTH_KINDS_GO = 'apps/api/auth/internal/domain/kinds.generated.go';
const AUTH_STATUS_GO = 'apps/api/auth/internal/adapters/handler/kind_status.generated.go';

const GO_STATUS_NAMES = new Map([
  [400, 'StatusBadRequest'],
  [401, 'StatusUnauthorized'],
  [403, 'StatusForbidden'],
  [404, 'StatusNotFound'],
  [409, 'StatusConflict'],
  [413, 'StatusRequestEntityTooLarge'],
  [422, 'StatusUnprocessableEntity'],
  [429, 'StatusTooManyRequests'],
  [500, 'StatusInternalServerError'],
  [502, 'StatusBadGateway'],
  [503, 'StatusServiceUnavailable'],
  [504, 'StatusGatewayTimeout'],
]);

function pascal(name) {
  return name
    .split('_')
    .map((word) => word[0].toUpperCase() + word.slice(1))
    .join('');
}

function goString(text) {
  return JSON.stringify(text);
}

function operationalConsts(catalog) {
  const events = catalog.events.filter(
    (event) => event.channel === 'operational' && isClientSent(event),
  );
  const lastAliased = events.findLastIndex((event) => event.aliases.length > 0);
  const consts = [];
  events.forEach((event, index) => {
    consts.push({
      identifier: `ClientEvent${pascal(event.name)}`,
      wire: event.name,
      canonical: event.name,
    });
    if (index !== lastAliased) return;
    for (const aliased of events) {
      for (const alias of aliased.aliases) {
        consts.push({
          identifier: `ClientEventLegacy${pascal(alias)}`,
          wire: alias,
          canonical: aliased.name,
        });
      }
    }
  });
  return consts;
}

function monitoringGo(catalog) {
  const consts = operationalConsts(catalog);
  const lines = ['package domain', '', 'type ClientEventType string', '', 'const ('];
  for (const c of consts) lines.push(`${c.identifier} ClientEventType = ${goString(c.wire)}`);
  lines.push(')', '', 'var clientEventTypes = map[string]ClientEventType{');
  for (const c of consts) {
    const target = consts.find((other) => other.wire === c.canonical);
    lines.push(`string(${c.identifier}): ${target.identifier},`);
  }
  lines.push('}', '');
  const server = catalog.events.filter(
    (event) => event.channel === 'operational' && isServerSent(event),
  );
  lines.push('type ServerEventType string', '', 'const (');
  for (const event of server) {
    lines.push(`ServerEvent${pascal(event.name)} ServerEventType = ${goString(event.name)}`);
  }
  lines.push(')', '', 'var serverEventTypes = map[string]ServerEventType{');
  for (const event of server) {
    lines.push(`${goString(event.name)}: ServerEvent${pascal(event.name)},`);
  }
  lines.push('}', '');
  return lines.join('\n');
}

function searchGo(catalog) {
  const sent = catalog.events.filter(isClientSent);
  const names = sent.map((event) => event.name).sort();
  const aliases = sent.flatMap((event) => event.aliases.map((alias) => [alias, event.name])).sort();
  const lines = ['package domain', '', 'var clientEventNames = map[string]bool{'];
  for (const name of names) lines.push(`${goString(name)}: true,`);
  lines.push('}', '', 'var legacyEventNames = map[string]string{');
  for (const [alias, name] of aliases) lines.push(`${goString(alias)}: ${goString(name)},`);
  lines.push('}', '');
  return lines.join('\n');
}

function openEventsGo(catalog) {
  const accepted = catalog.events.filter(
    (event) => event.channel === 'operational' && event.session !== 'required',
  );
  const sessionless = accepted.filter((event) => event.session === 'none');
  const conditional = accepted.filter((event) => typeof event.session === 'object');
  const signedOut = (catalog.screens ?? []).filter((screen) => screen.access === 'signed_out');
  const identifier = (event) => `OpenEvent${pascal(event.name)}`;
  const lines = ['package domain', '', 'type OpenEventType string', '', 'const ('];
  for (const event of accepted)
    lines.push(`${identifier(event)} OpenEventType = ${goString(event.name)}`);
  lines.push(')', '', 'var openEventTypes = map[string]OpenEventType{');
  for (const event of accepted) lines.push(`${goString(event.name)}: ${identifier(event)},`);
  lines.push('}', '', 'var sessionlessEventTypes = map[string]bool{');
  for (const event of sessionless) lines.push(`${goString(event.name)}: true,`);
  lines.push('}', '', 'var sessionConditions = map[string]sessionCondition{');
  for (const event of conditional) {
    const { field, values } = event.session.noneWhen;
    lines.push(`${goString(event.name)}: {field: ${goString(field)}, values: map[string]bool{`);
    for (const value of values) lines.push(`${goString(value)}: true,`);
    lines.push('}},');
  }
  lines.push('}', '', 'var openScreenRoutes = map[string]string{');
  for (const screen of signedOut)
    lines.push(`${goString(screen.name)}: ${goString(screen.route)},`);
  lines.push('}', '');
  return lines.join('\n');
}

function kindIdentifier(name) {
  return `Kind${pascal(name)}`;
}

function goCodeLiteral(code) {
  const successor = code.legacy === undefined ? '' : `, successor: ${goString(code.code)}`;
  const name = code.legacy ?? code.code;
  return `Code{name: ${goString(name)}${successor}, kind: ${kindIdentifier(code.kind)}, title: ${goString(code.title)}}`;
}

function apierrorGo(catalog) {
  const problems = catalog.codes.filter((c) => c.surface === 'problem');
  const lines = ['package apierror', '', 'import "strconv"', '', 'type Kind int', '', 'const ('];
  catalog.kinds.forEach((kind, index) => {
    lines.push(
      index === 0 ? `${kindIdentifier(kind.name)} Kind = iota` : kindIdentifier(kind.name),
    );
  });
  lines.push(')', '', 'var kindNames = map[Kind]string{');
  for (const kind of catalog.kinds)
    lines.push(`${kindIdentifier(kind.name)}: ${goString(kind.name)},`);
  lines.push(
    '}',
    '',
    'func (k Kind) String() string {',
    'if name, ok := kindNames[k]; ok {',
    'return name',
    '}',
    'return "kind(" + strconv.Itoa(int(k)) + ")"',
    '}',
    '',
    'var (',
  );
  for (const code of problems) lines.push(`${code.go} = ${goCodeLiteral(code)}`);
  lines.push(')', '', 'func Catalog() []Code {', 'return []Code{');
  for (const code of problems) lines.push(`${code.go},`);
  lines.push('}', '}', '');
  return lines.join('\n');
}

function kindStatusGo(catalog) {
  const lines = [
    'package httpserver',
    '',
    'import (',
    '"altune/api/shared/apierror"',
    '"net/http"',
    ')',
    '',
    'var kindStatus = map[apierror.Kind]int{',
  ];
  for (const kind of catalog.kinds) {
    lines.push(
      `apierror.${kindIdentifier(kind.name)}: http.${statusName(catalog, kind.name, `kinds.${kind.name}`)},`,
    );
  }
  lines.push('}', '');
  return lines.join('\n');
}

function authCodes(catalog) {
  return catalog.codes.filter((c) => c.surface === 'auth');
}

function authKindsGo(catalog) {
  const kinds = authCodes(catalog);
  const lines = [
    'package domain',
    '',
    'type Kind struct{ name string }',
    '',
    'func (k Kind) String() string { return k.name }',
    '',
    'var (',
  ];
  for (const kind of kinds) lines.push(`${kind.go} = Kind{name: ${goString(kind.code)}}`);
  lines.push(')', '', 'func Kinds() []Kind {', 'return []Kind{');
  for (const kind of kinds) lines.push(`${kind.go},`);
  lines.push('}', '}', '');
  return lines.join('\n');
}

function statusName(catalog, kindName, where) {
  const kind = catalog.kinds.find((k) => k.name === kindName);
  const status = GO_STATUS_NAMES.get(kind.status);
  if (status === undefined)
    throw new ErrorCatalogError([
      `${where}: status ${kind.status} has no net/http constant; add it to GO_STATUS_NAMES in scripts/spec/genspec.mjs`,
    ]);
  return status;
}

function authStatusGo(catalog) {
  const lines = [
    'package handler',
    '',
    'import (',
    '"altune/api/auth/internal/domain"',
    '"net/http"',
    ')',
    '',
    'var statusByKind = map[domain.Kind]int{',
  ];
  for (const kind of authCodes(catalog))
    lines.push(`domain.${kind.go}: http.${statusName(catalog, kind.kind, kind.code)},`);
  lines.push('}', '');
  return lines.join('\n');
}

function gofmt(source) {
  try {
    return execFileSync('gofmt', [], { input: source, encoding: 'utf8' });
  } catch (err) {
    if (err.code === 'ENOENT') {
      console.error('genspec: gofmt is not installed, so no Go file can be generated or checked');
      process.exit(2);
    }
    throw new Error(`gofmt rejected the generated Go: ${err.stderr || err.message}`);
  }
}

function biomeFormat(source, path) {
  const here = dirname(fileURLToPath(import.meta.url));
  const miseRun = join(here, '..', 'check', 'mise-run.sh');
  try {
    return execFileSync('bash', [miseRun, 'biome', 'format', `--stdin-file-path=${path}`], {
      input: source,
      encoding: 'utf8',
    });
  } catch (err) {
    console.error(
      `genspec: biome could not format ${path}, so it cannot be generated or checked: ${err.stderr || err.message}`,
    );
    process.exit(2);
  }
}

function outputsOf(events, errors, journeys) {
  const clientEvents = { ...events, events: events.events.filter((event) => !isServerSent(event)) };
  return [
    { path: MONITORING_GO, content: gofmt(monitoringGo(events)) },
    { path: OPEN_EVENTS_GO, content: gofmt(openEventsGo(events)) },
    { path: SEARCH_GO, content: gofmt(searchGo(events)) },
    { path: FIELDS_GO, content: gofmt(eventFieldsGo(events)) },
    { path: UNDECLARED_SQL, content: undeclaredFieldsSql(events) },
    {
      path: WEB_EVENTS_TS,
      content: biomeFormat(webEventsTs(clientEvents, journeys), WEB_EVENTS_TS),
    },
    ...iosEventFiles(clientEvents, journeys),
    { path: CODES_GO, content: gofmt(apierrorGo(errors)) },
    { path: KIND_STATUS_GO, content: gofmt(kindStatusGo(errors)) },
    { path: AUTH_KINDS_GO, content: gofmt(authKindsGo(errors)) },
    { path: AUTH_STATUS_GO, content: gofmt(authStatusGo(errors)) },
    { path: WEB_ERRORS_TS, content: biomeFormat(webErrorsTs(errors), WEB_ERRORS_TS) },
    { path: IOS_ERRORS_SWIFT, content: iosErrorsSwift(errors) },
  ];
}

function orphanBuilderFiles(root, outputs) {
  const dir = join(root, IOS_EVENTS_DIR);
  if (!existsSync(dir)) return [];
  const wanted = new Set(outputs.map((o) => o.path));
  return readdirSync(dir)
    .filter((name) => name.startsWith('ClientEvent+') && name.endsWith('.generated.swift'))
    .map((name) => `${IOS_EVENTS_DIR}/${name}`)
    .filter((path) => !wanted.has(path));
}

function currentContent(path) {
  return existsSync(path) ? readFileSync(path, 'utf8') : undefined;
}

function uses(args) {
  const [name, ...rest] = args;
  if (name === undefined || name.startsWith('-') || rest.length > 1 || rest[0]?.startsWith('-')) {
    console.error(usage);
    process.exit(2);
  }
  const root = rest[0] ?? join(dirname(fileURLToPath(import.meta.url)), '..', '..');
  let catalog;
  try {
    catalog = readEventCatalog(root);
  } catch (err) {
    if (!(err instanceof CatalogError)) throw err;
    console.error(
      `genspec: the event catalog is invalid, so no SLO was looked up:\n${err.message}`,
    );
    process.exit(1);
  }
  if (!catalog.events.some((event) => event.name === name)) {
    console.error(`genspec: ${name} is not an event in ${EVENTS_FILE}`);
    process.exit(1);
  }
  let slos;
  try {
    ({ slos } = readSloSpecs(root));
  } catch (err) {
    if (!(err instanceof SloSpecError)) throw err;
    console.error(`genspec: spec/slo is invalid, so no SLO was looked up:\n${err.message}`);
    process.exit(1);
  }
  const found = slos.flatMap((slo) => [
    ...(slo.start === name ? [{ slo: slo.name, role: 'start', file: slo.file }] : []),
    ...(slo.end === name ? [{ slo: slo.name, role: 'end', file: slo.file }] : []),
    ...(slo.otherwise === name ? [{ slo: slo.name, role: 'otherwise', file: slo.file }] : []),
  ]);
  if (found.length === 0) console.log(`genspec: no SLO names ${name}`);
  for (const { slo, file, role } of found) console.log(`${slo}\t${role}\t${file}`);
}

function main(args) {
  if (args[0] === '--uses') {
    uses(args.slice(1));
    return;
  }
  const check = args[0] === '--check';
  const rest = check ? args.slice(1) : args;
  if (rest.length > 1 || rest[0]?.startsWith('-')) {
    console.error(usage);
    process.exit(2);
  }
  const root = rest[0] ?? join(dirname(fileURLToPath(import.meta.url)), '..', '..');
  let outputs;
  try {
    const events = readEventCatalog(root);
    outputs = outputsOf(events, readErrorCatalog(root), readJourneys(root, events));
  } catch (err) {
    if (
      !(
        err instanceof CatalogError ||
        err instanceof ErrorCatalogError ||
        err instanceof SloSpecError
      )
    )
      throw err;
    console.error(`genspec: a catalog is invalid, so nothing was generated:\n${err.message}`);
    process.exit(1);
  }
  const stale = outputs.filter((o) => currentContent(join(root, o.path)) !== o.content);
  const orphans = orphanBuilderFiles(root, outputs);
  if (check) {
    for (const o of stale)
      console.error(
        `genspec: ${o.path} differs from a fresh generation; run node scripts/spec/genspec.mjs`,
      );
    for (const path of orphans)
      console.error(`genspec: ${path} is no longer generated; run node scripts/spec/genspec.mjs`);
    if (stale.length > 0 || orphans.length > 0) process.exit(1);
    console.log(`genspec: ${outputs.length} generated files match spec/`);
    return;
  }
  for (const path of orphans) {
    rmSync(join(root, path));
    console.log(`genspec: removed ${path}`);
  }
  for (const o of stale) {
    mkdirSync(dirname(join(root, o.path)), { recursive: true });
    writeFileSync(join(root, o.path), o.content);
    console.log(`genspec: wrote ${o.path}`);
  }
  console.log(
    `genspec: ${outputs.length - stale.length} of ${outputs.length} generated files were already current`,
  );
}

main(process.argv.slice(2));
