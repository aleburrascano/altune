#!/usr/bin/env node
import { readdirSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";
import { CatalogError, readEventCatalog, transportOn } from "../spec/events.mjs";
import { pascal, swiftCase } from "../spec/iosEvents.mjs";

const usage = "usage: event-catalog.mjs [root]   holds the event catalog, spec/events/catalog.json, to the code and the shared cases: an event with the outbox transport is sent only by a generated build<Name> call; an event with the api transport is sent only by a file that also types its request with the generated API client (web: build<Name> and the schema type ['<Channel>EventRequest']; iOS: _type: .name and <Channel>EventRequest); a live event is sent by every platform it lists, in the transport it lists, and by no other; a planned or legacy event is sent by nobody; no iOS code builds a ClientEvent by hand and no web code writes the type of an event with a two-word name as a literal; every live event is named in the expect of a spec/cases/telemetry case; exit 0 pass, 1 a rule is broken, 2 usage or unreadable tree";

if (process.argv.length > 3) {
  console.error(usage);
  process.exit(2);
}
const root = process.argv[2] ?? process.cwd();

const SKIP_DIRS = new Set(["node_modules", ".build", ".git", "dist", "__tests__", "generated", "Generated", "AltuneTelemetryTesting"]);
const CASES_DIR = "spec/cases/telemetry";
const REQUEST_SCHEMA = { discovery: "DiscoveryEventRequest", operational: "ClientEventRequest" };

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
    .map((path) => ({ path: relative(root, path), text: readFileSync(path, "utf8") }));
}

const isWebSource = (name) => /\.tsx?$/.test(name) && !/\.(test|generated)\.tsx?$/.test(name);
const isSwiftSource = (name) => name.endsWith(".swift") && !name.endsWith(".generated.swift");

const PLATFORMS = {
  web: {
    builds: (files, event) => files.filter((f) => new RegExp(`\\bbuild${pascal(event.name)}\\b`).test(f.text)),
    apiTyped: (file, event) => file.text.includes(`['${REQUEST_SCHEMA[event.channel]}']`),
    apiSends: (files, event) => PLATFORMS.web.builds(files, event).filter((f) => PLATFORMS.web.apiTyped(f, event)),
    handBuilt: (files, event) => (event.name.includes("_") ? files.filter((f) => new RegExp(`\\btype:\\s*['"]${event.name}['"]`).test(f.text)) : []),
  },
  ios: {
    builds: (files, event) => files.filter((f) => new RegExp(`\\bbuild${pascal(event.name)}\\b`).test(f.text)),
    apiSends: (files, event) =>
      files.filter((f) => new RegExp(`\\b_type:\\s*\\.${swiftCase(event.name)}\\b`).test(f.text) && f.text.includes(REQUEST_SCHEMA[event.channel])),
    handBuilt: (files) => files.filter((f) => /\bClientEvent(\.init)?\s*\(\s*type:/.test(f.text)),
  },
};

function namesInExpect(value, inside, out) {
  if (typeof value === "string") {
    if (inside) out.add(value);
  } else if (Array.isArray(value)) {
    for (const item of value) namesInExpect(item, inside, out);
  } else if (value !== null && typeof value === "object") {
    for (const [key, item] of Object.entries(value)) namesInExpect(item, inside || key === "expect", out);
  }
}

function casedNames() {
  const out = new Set();
  const dir = join(root, CASES_DIR);
  const files = walk(dir, (name) => name.endsWith(".json"));
  if (files.length === 0) fatal(`${CASES_DIR} holds no .json file, so no live event can be matched to a case; the folder moved or the root is wrong`);
  for (const file of files) {
    try {
      namesInExpect(JSON.parse(readFileSync(file, "utf8")), false, out);
    } catch (err) {
      fatal(`${file} is not valid JSON, so nothing was checked: ${err.message}`);
    }
  }
  return out;
}

function sendProblems(event, platform, files) {
  const code = PLATFORMS[platform];
  const transport = transportOn(event, platform);
  const out = [];
  const anySend = code.builds(files, event).length > 0 || code.apiSends(files, event).length > 0;
  if (event.status !== "live") {
    if (anySend) out.push(`${event.name} is ${event.status}, but ${platform} code sends it; ${event.status === "planned" ? "make it live" : "a legacy event has no web or iOS sender"}`);
    return out;
  }
  if (transport === undefined) {
    if (anySend) out.push(`${event.name} does not list ${platform} as a sender, but ${platform} code sends it; add ${platform} to senders or stop sending it`);
    return out;
  }
  if (transport === "outbox" && code.builds(files, event).length === 0) {
    out.push(`${event.name} is live with the outbox transport on ${platform}, but ${platform} code never calls its generated builder; send it, or drop ${platform} from senders with a senderReason`);
  }
  if (transport === "api" && code.apiSends(files, event).length === 0) {
    out.push(`${event.name} has the api transport on ${platform}, but no ${platform} file sends it through the generated API client with ${REQUEST_SCHEMA[event.channel]}; send it that way, or change its transport`);
  }
  return out;
}

function main() {
  let catalog;
  try {
    catalog = readEventCatalog(root);
  } catch (err) {
    if (err instanceof CatalogError) fatal(`spec/events/catalog.json is not valid, so nothing was checked: ${err.message}`);
    throw err;
  }
  const files = {
    web: sources(["apps/web/src"], isWebSource),
    ios: sources(["apps/ios/Altune", "apps/ios/AltuneKit/Sources"], isSwiftSource),
  };
  const cased = casedNames();
  const problems = [];

  for (const platform of Object.keys(PLATFORMS)) {
    const reported = new Set();
    for (const event of catalog.events) {
      for (const file of PLATFORMS[platform].handBuilt(files[platform], event)) {
        const message = `${file.path} builds ${platform === "ios" ? "a ClientEvent" : `the event ${event.name}`} by hand; use its generated build<Name> builder`;
        if (!reported.has(message)) problems.push(message);
        reported.add(message);
      }
    }
  }

  for (const event of catalog.events) {
    for (const platform of Object.keys(PLATFORMS)) problems.push(...sendProblems(event, platform, files[platform]));
    if (event.status === "live" && !cased.has(event.name)) problems.push(`${event.name} is live but no expect in ${CASES_DIR} names it; add a shared case that shows it`);
  }

  if (problems.length > 0) {
    for (const problem of problems) console.error(`event-catalog: ${problem}`);
    console.error(`event-catalog: ${problems.length} rule violation(s)`);
    process.exit(1);
  }
  console.log(`event-catalog: ${catalog.events.length} events match the web and iOS senders and the shared cases`);
}

main();
