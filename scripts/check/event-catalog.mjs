#!/usr/bin/env node
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import { CatalogError, readEventCatalog } from "../spec/events.mjs";
import { swiftCase } from "../spec/iosEvents.mjs";

const usage = "usage: event-catalog.mjs [root]   holds the event catalog, spec/events/catalog.json, to the code and the shared cases: a live event is sent by every sender it lists (web: a build<Name> call; iOS: a build<Name> call, a ClientEvent(type: .name) or an OpenAPI _type: .name); no code of a platform sends an event that does not list it; a planned or legacy event is sent by nobody; every live event is named in the expect of a spec/cases/telemetry case; exit 0 pass, 1 a rule is broken, 2 usage or unreadable tree";

if (process.argv.length > 3) {
  console.error(usage);
  process.exit(2);
}
const root = process.argv[2] ?? process.cwd();

const SKIP_DIRS = new Set(["node_modules", ".build", ".git", "dist", "__tests__", "generated", "Generated", "AltuneTelemetryTesting"]);
const CASES_DIR = "spec/cases/telemetry";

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

function sourceText(dirs, keep) {
  return dirs
    .flatMap((dir) => walk(join(root, dir), keep))
    .map((path) => readFileSync(path, "utf8"))
    .join("\n");
}

const isWebSource = (name) => /\.tsx?$/.test(name) && !/\.(test|generated)\.tsx?$/.test(name);
const isSwiftSource = (name) => name.endsWith(".swift") && !name.endsWith(".generated.swift");

function pascal(name) {
  const camel = swiftCase(name);
  return camel[0].toUpperCase() + camel.slice(1);
}

function sentByWeb(text, event) {
  return new RegExp(`\\bbuild${pascal(event.name)}\\b`).test(text);
}

function sentByIos(text, event) {
  const swift = swiftCase(event.name);
  const patterns = [`\\bbuild${pascal(event.name)}\\b`, `\\bClientEvent\\(\\s*type:\\s*\\.${swift}\\b`, `\\b_type:\\s*\\.${swift}\\b`];
  return patterns.some((pattern) => new RegExp(pattern).test(text));
}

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

function main() {
  let catalog;
  try {
    catalog = readEventCatalog(root);
  } catch (err) {
    if (err instanceof CatalogError) fatal(`spec/events/catalog.json is not valid, so nothing was checked: ${err.message}`);
    throw err;
  }
  const web = sourceText(["apps/web/src"], isWebSource);
  const ios = sourceText(["apps/ios/Altune", "apps/ios/AltuneKit/Sources"], isSwiftSource);
  const cased = casedNames();
  const senders = { web: (event) => sentByWeb(web, event), ios: (event) => sentByIos(ios, event) };
  const problems = [];

  for (const event of catalog.events) {
    for (const [platform, sends] of Object.entries(senders)) {
      const listed = event.senders.includes(platform);
      const found = sends(event);
      if (event.status === "live" && listed && !found) problems.push(`${event.name} is live and lists ${platform} as a sender, but ${platform} code never sends it; send it, or drop ${platform} from senders with a senderReason`);
      if (found && event.status !== "live") problems.push(`${event.name} is ${event.status}, but ${platform} code sends it; ${event.status === "planned" ? "make it live" : "a legacy event has no web or iOS sender"}`);
      if (found && event.status === "live" && !listed) problems.push(`${event.name} does not list ${platform} as a sender, but ${platform} code sends it; add ${platform} to senders or stop sending it`);
    }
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
