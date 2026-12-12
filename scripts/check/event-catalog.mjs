#!/usr/bin/env node
import { existsSync, readdirSync, readFileSync } from 'node:fs';
import { join, relative } from 'node:path';
import {
  CatalogError,
  EXPO,
  IMPLICIT_FIELDS,
  isServerSent,
  readEventCatalog,
  transportOn,
  valueProblem,
} from '../spec/events.mjs';
import { pascal, swiftCase } from '../spec/iosEvents.mjs';

const usage =
  "usage: event-catalog.mjs [root]   holds the event catalog, spec/events/catalog.json, to the code and the shared cases: an event with the outbox transport is sent only by a generated build<Name> call; an event with the api transport is sent only by a file that also types its request with the generated API client (web: build<Name> and the schema type ['<Channel>EventRequest']; iOS: _type: .name and <Channel>EventRequest); a live event is sent by every platform it lists, in the transport it lists, and by no other; an event whose sender is the server is named, in quotes, by Go code under apps/api/download/internal outside tests and generated files, and needs no shared case; a planned or legacy event is sent by no web or iOS code, and a planned event that lists expo as a sender is named in the Expo source while apps/expo exists; no code inside the iOS AltuneTelemetry module builds a ClientEvent by hand (outside that module, and in web code, the compiler refuses it: ClientEvent's initializer is internal, and the web outbox takes only the BuiltEvent that a generated builder returns); every live event is named in the expect of a spec/cases/telemetry case; every payload a case expects for a live event holds only declared fields, each of the declared type and bounds; exit 0 pass, 1 a rule is broken, 2 usage or unreadable tree";

if (process.argv.length > 3) {
  console.error(usage);
  process.exit(2);
}
const root = process.argv[2] ?? process.cwd();

const SKIP_DIRS = new Set([
  'node_modules',
  '.build',
  '.git',
  'dist',
  '__tests__',
  'generated',
  'Generated',
  'AltuneTelemetryTesting',
]);
const CASES_DIR = 'spec/cases/telemetry';
const EXPO_SOURCE = 'apps/expo/src';
const SERVER_SOURCE = 'apps/api/download/internal';
const IOS_TELEMETRY_MODULE = 'AltuneKit/Sources/AltuneTelemetry/';
const HAND_BUILT_IOS = /\bClientEvent(\.init)?\s*\(\s*type:|(^|[^\w])\.init\(\s*type:/;
const REQUEST_SCHEMA = { discovery: 'DiscoveryEventRequest', operational: 'ClientEventRequest' };

function fatal(message) {
  console.error(`event-catalog: ${message}`);
  process.exit(2);
}

function walk(dir, keep, out = []) {
  let entries;
  try {
    entries = readdirSync(dir, { withFileTypes: true });
  } catch (err) {
    fatal(`cannot read ${dir}, so nothing was checked: ${err.message}`);
  }
  for (const entry of entries) {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) {
      if (!SKIP_DIRS.has(entry.name)) walk(path, keep, out);
    } else if (entry.isFile() && keep(entry.name)) {
      out.push(path);
    }
  }
  return out;
}

function sources(dirs, keep) {
  return dirs
    .flatMap((dir) => walk(join(root, dir), keep))
    .map((path) => ({ path: relative(root, path), text: readFileSync(path, 'utf8') }));
}

const isWebSource = (name) => /\.tsx?$/.test(name) && !/\.(test|generated)\.tsx?$/.test(name);
const isSwiftSource = (name) => name.endsWith('.swift') && !name.endsWith('.generated.swift');
const isGoSource = (name) => name.endsWith('.go') && !/(_test|\.generated)\.go$/.test(name);

const PLATFORMS = {
  web: {
    builds: (files, event) =>
      files.filter((f) =>
        new RegExp(`\\b(build|begin|end|continue)${pascal(event.name)}\\b`).test(f.text),
      ),
    apiTyped: (file, event) => file.text.includes(`['${REQUEST_SCHEMA[event.channel]}']`),
    apiSends: (files, event) =>
      PLATFORMS.web.builds(files, event).filter((f) => PLATFORMS.web.apiTyped(f, event)),
  },
  ios: {
    builds: (files, event) =>
      files.filter((f) =>
        new RegExp(`\\b(build|begin|end|continue)${pascal(event.name)}\\b`).test(f.text),
      ),
    apiSends: (files, event) =>
      files.filter(
        (f) =>
          new RegExp(`\\b_type:\\s*\\.${swiftCase(event.name)}\\b`).test(f.text) &&
          f.text.includes(REQUEST_SCHEMA[event.channel]),
      ),
  },
};

function namesInExpect(value, inside, out) {
  if (typeof value === 'string') {
    if (inside) out.add(value);
  } else if (Array.isArray(value)) {
    for (const item of value) namesInExpect(item, inside, out);
  } else if (value !== null && typeof value === 'object') {
    for (const [key, item] of Object.entries(value))
      namesInExpect(item, inside || key === 'expect', out);
  }
}

function payloadProblems(catalog, value, where, out) {
  if (Array.isArray(value)) {
    for (const [index, item] of value.entries()) {
      payloadProblems(catalog, item, `${where}[${index}]`, out);
    }
  } else if (value !== null && typeof value === 'object') {
    const event =
      typeof value.type === 'string'
        ? catalog.events.find((e) => e.name === value.type && e.status === 'live')
        : undefined;
    if (
      event !== undefined &&
      value.payload !== null &&
      typeof value.payload === 'object' &&
      !Array.isArray(value.payload)
    ) {
      const declared = new Map(event.fields.map((field) => [field.name, field]));
      for (const [key, item] of Object.entries(value.payload)) {
        const field = declared.get(key);
        if (field === undefined) {
          if (!IMPLICIT_FIELDS.includes(key))
            out.push(
              `${where} ${event.name} payload holds "${key}", which the catalog does not declare`,
            );
          continue;
        }
        const problem =
          item === null && !field.required ? undefined : valueProblem(field, catalog.idKinds, item);
        if (problem !== undefined) out.push(`${where} ${event.name} payload.${key} ${problem}`);
      }
    }
    for (const [key, item] of Object.entries(value))
      payloadProblems(catalog, item, `${where}.${key}`, out);
  }
}

function readCases(catalog) {
  const names = new Set();
  const problems = [];
  const dir = join(root, CASES_DIR);
  const files = walk(dir, (name) => name.endsWith('.json'));
  if (files.length === 0)
    fatal(
      `${CASES_DIR} holds no .json file, so no live event can be matched to a case; the folder moved or the root is wrong`,
    );
  for (const file of files) {
    let parsed;
    try {
      parsed = JSON.parse(readFileSync(file, 'utf8'));
    } catch (err) {
      fatal(`${file} is not valid JSON, so nothing was checked: ${err.message}`);
    }
    namesInExpect(parsed, false, names);
    payloadProblems(catalog, parsed, file.slice(root.length + 1), problems);
  }
  return { names, problems };
}

function sendProblems(event, platform, files) {
  const code = PLATFORMS[platform];
  const transport = transportOn(event, platform);
  const out = [];
  const anySend = code.builds(files, event).length > 0 || code.apiSends(files, event).length > 0;
  if (event.status !== 'live') {
    if (anySend)
      out.push(
        `${event.name} is ${event.status}, but ${platform} code sends it; ${event.status === 'planned' ? 'make it live' : 'a legacy event has no web or iOS sender'}`,
      );
    return out;
  }
  if (transport === undefined) {
    if (anySend)
      out.push(
        `${event.name} does not list ${platform} as a sender, but ${platform} code sends it; add ${platform} to senders or stop sending it`,
      );
    return out;
  }
  if (transport === 'outbox' && code.builds(files, event).length === 0) {
    out.push(
      `${event.name} is live with the outbox transport on ${platform}, but ${platform} code never calls its generated builder; send it, or drop ${platform} from senders with a senderReason`,
    );
  }
  if (transport === 'api' && code.apiSends(files, event).length === 0) {
    out.push(
      `${event.name} has the api transport on ${platform}, but no ${platform} file sends it through the generated API client with ${REQUEST_SCHEMA[event.channel]}; send it that way, or change its transport`,
    );
  }
  return out;
}

function serverProblems(event, files) {
  if (!isServerSent(event)) return [];
  const quoted = `"${event.name}"`;
  if (files.some((f) => f.text.includes(quoted))) return [];
  return [
    `${event.name} lists the server as its sender, but no Go code under ${SERVER_SOURCE} names it; record it from the acquisition pipeline, or make it planned`,
  ];
}

function expoProblems(event, files) {
  if (event.status !== 'planned' || !(EXPO in event.senders)) return [];
  const quoted = [`'${event.name}'`, `"${event.name}"`];
  if (files.some((f) => quoted.some((q) => f.text.includes(q)))) return [];
  return [
    `${event.name} is planned and lists expo as a sender, but no Expo source names it; Expo lists are for events Expo sends today, so drop expo from senders`,
  ];
}

function main() {
  let catalog;
  try {
    catalog = readEventCatalog(root);
  } catch (err) {
    if (err instanceof CatalogError)
      fatal(`spec/events/catalog.json is not valid, so nothing was checked: ${err.message}`);
    throw err;
  }
  const files = {
    web: sources(['apps/web/src'], isWebSource),
    ios: sources(['apps/ios/Altune', 'apps/ios/AltuneKit/Sources'], isSwiftSource),
  };
  const expo = existsSync(join(root, EXPO_SOURCE))
    ? sources([EXPO_SOURCE], isWebSource)
    : undefined;
  const server = existsSync(join(root, SERVER_SOURCE)) ? sources([SERVER_SOURCE], isGoSource) : [];
  const { names: cased, problems: caseProblems } = readCases(catalog);
  const problems = [...caseProblems];

  for (const file of files.ios.filter(
    (f) => f.path.includes(IOS_TELEMETRY_MODULE) && HAND_BUILT_IOS.test(f.text),
  )) {
    problems.push(
      `${file.path} builds a ClientEvent by hand; use its generated build<Name> builder`,
    );
  }

  for (const event of catalog.events) {
    for (const platform of Object.keys(PLATFORMS))
      problems.push(...sendProblems(event, platform, files[platform]));
    if (expo !== undefined) problems.push(...expoProblems(event, expo));
    problems.push(...serverProblems(event, server));
    if (event.status === 'live' && !isServerSent(event) && !cased.has(event.name))
      problems.push(
        `${event.name} is live but no expect in ${CASES_DIR} names it; add a shared case that shows it`,
      );
  }

  if (problems.length > 0) {
    for (const problem of problems) console.error(`event-catalog: ${problem}`);
    console.error(`event-catalog: ${problems.length} rule violation(s)`);
    process.exit(1);
  }
  console.log(
    `event-catalog: ${catalog.events.length} events match the web and iOS senders and the shared cases`,
  );
}

main();
