#!/usr/bin/env node
import { execFileSync } from "node:child_process";
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { CatalogError, readEventCatalog } from "./events.mjs";

const usage = "usage: genspec.mjs [--check] [root]   writes the files generated from spec/ (the event catalog, spec/events/catalog.json); with --check it writes nothing and fails when a file differs from a fresh generation; exit 0 pass, 1 differs or the catalog is invalid, 2 usage or a missing tool";

const MONITORING_GO = "apps/api/platform/monitoring/internal/domain/event_types.generated.go";
const SEARCH_GO = "apps/api/search/internal/domain/event_types.generated.go";

function pascal(name) {
  return name
    .split("_")
    .map((word) => word[0].toUpperCase() + word.slice(1))
    .join("");
}

function goString(text) {
  return JSON.stringify(text);
}

function operationalConsts(catalog) {
  const events = catalog.events.filter((event) => event.channel === "operational");
  const lastAliased = events.findLastIndex((event) => event.aliases.length > 0);
  const consts = [];
  events.forEach((event, index) => {
    consts.push({ identifier: `ClientEvent${pascal(event.name)}`, wire: event.name, canonical: event.name, requiresId: event.requiresEventId });
    if (index !== lastAliased) return;
    for (const aliased of events) {
      for (const alias of aliased.aliases) {
        consts.push({ identifier: `ClientEventLegacy${pascal(alias)}`, wire: alias, canonical: aliased.name, requiresId: aliased.requiresEventId });
      }
    }
  });
  return consts;
}

function monitoringGo(catalog) {
  const consts = operationalConsts(catalog);
  const lines = ["package domain", "", "type ClientEventType string", "", "const ("];
  for (const c of consts) lines.push(`${c.identifier} ClientEventType = ${goString(c.wire)}`);
  lines.push(")", "", "var clientEventTypes = map[string]ClientEventType{");
  for (const c of consts) {
    const target = consts.find((other) => other.wire === c.canonical);
    lines.push(`string(${c.identifier}): ${target.identifier},`);
  }
  lines.push("}", "", "func (t ClientEventType) RequiresEventID() bool {", "switch t {");
  for (const required of [true, false]) {
    const names = consts.filter((c) => c.requiresId === required).map((c) => c.identifier);
    if (names.length > 0) lines.push(`case ${names.join(", ")}:`, `return ${required}`);
  }
  lines.push("}", "return false", "}", "");
  return lines.join("\n");
}

function searchGo(catalog) {
  const names = catalog.events.map((event) => event.name).sort();
  const aliases = catalog.events.flatMap((event) => event.aliases.map((alias) => [alias, event.name])).sort();
  const requiring = catalog.events.filter((event) => event.requiresEventId).map((event) => event.name).sort();
  const lines = ["package domain", "", "var clientEventNames = map[string]bool{"];
  for (const name of names) lines.push(`${goString(name)}: true,`);
  lines.push("}", "", "var legacyEventNames = map[string]string{");
  for (const [alias, name] of aliases) lines.push(`${goString(alias)}: ${goString(name)},`);
  lines.push("}", "", "var eventNamesRequiringID = map[string]bool{");
  for (const name of requiring) lines.push(`${goString(name)}: true,`);
  lines.push("}", "");
  return lines.join("\n");
}

function gofmt(source) {
  try {
    return execFileSync("gofmt", [], { input: source, encoding: "utf8" });
  } catch (err) {
    if (err.code === "ENOENT") {
      console.error("genspec: gofmt is not installed, so no Go file can be generated or checked");
      process.exit(2);
    }
    throw new Error(`gofmt rejected the generated Go: ${err.stderr || err.message}`);
  }
}

export function outputsOf(events) {
  return [
    { path: MONITORING_GO, content: gofmt(monitoringGo(events)) },
    { path: SEARCH_GO, content: gofmt(searchGo(events)) },
  ];
}

function currentContent(path) {
  return existsSync(path) ? readFileSync(path, "utf8") : undefined;
}

function main(args) {
  const check = args[0] === "--check";
  const rest = check ? args.slice(1) : args;
  if (rest.length > 1 || rest[0]?.startsWith("-")) {
    console.error(usage);
    process.exit(2);
  }
  const root = rest[0] ?? process.cwd();
  let outputs;
  try {
    outputs = outputsOf(readEventCatalog(root));
  } catch (err) {
    if (!(err instanceof CatalogError)) throw err;
    console.error(`genspec: the catalog is invalid, so nothing was generated:\n${err.message}`);
    process.exit(1);
  }
  const stale = outputs.filter((o) => currentContent(join(root, o.path)) !== o.content);
  if (check) {
    for (const o of stale) console.error(`genspec: ${o.path} differs from a fresh generation; run node scripts/spec/genspec.mjs`);
    if (stale.length > 0) process.exit(1);
    console.log(`genspec: ${outputs.length} generated files match spec/`);
    return;
  }
  for (const o of stale) {
    mkdirSync(dirname(join(root, o.path)), { recursive: true });
    writeFileSync(join(root, o.path), o.content);
    console.log(`genspec: wrote ${o.path}`);
  }
  console.log(`genspec: ${outputs.length - stale.length} of ${outputs.length} generated files were already current`);
}

main(process.argv.slice(2));
