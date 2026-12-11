#!/usr/bin/env node
import { execFileSync } from "node:child_process";
import { existsSync, mkdirSync, readFileSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { CatalogError, readEventCatalog } from "./events.mjs";
import { SLO_GO, sloDefinitionsGo } from "./sloGo.mjs";
import { buildSloModel } from "./sloModel.mjs";
import { SloSpecError, readSloSpecs } from "./sloSpec.mjs";
import { synthModel } from "./sloSynth.mjs";

const usage = "usage: genslo.mjs [--check | --synth] [root]   writes the SLO definitions Go file from spec/slo and the event catalog; --check writes nothing and fails when the file differs from a fresh generation; --synth prints, as JSON, one good and one bad journey per SLO; exit 0 ok, 1 an SLO does not resolve against the catalog or the file is stale, 2 usage or a missing tool";

function gofmt(source) {
  try {
    return execFileSync("gofmt", [], { input: source, encoding: "utf8" });
  } catch (err) {
    if (err.code === "ENOENT") {
      console.error("genslo: gofmt is not installed, so the Go file cannot be generated or checked");
      process.exit(2);
    }
    throw new Error(`gofmt rejected the generated Go: ${err.stderr || err.message}`);
  }
}

function modelOf(root) {
  try {
    return buildSloModel(readEventCatalog(root), readSloSpecs(root));
  } catch (err) {
    if (!(err instanceof CatalogError || err instanceof SloSpecError)) throw err;
    console.error(`genslo: ${err.problems.length} problem(s), so nothing was generated:\n${err.message}`);
    process.exit(1);
  }
}

function synth(model) {
  const result = synthModel(model);
  if (result.problems.length > 0) {
    console.error(`genslo: ${result.problems.length} SLO(s) cannot be synthesised:\n${result.problems.join("\n")}`);
    process.exit(1);
  }
  console.log(JSON.stringify({ slos: result.slos }, null, 2));
}

function main(args) {
  const mode = args[0]?.startsWith("--") ? args[0] : undefined;
  const rest = mode === undefined ? args : args.slice(1);
  if (rest.length > 1 || (mode !== undefined && mode !== "--check" && mode !== "--synth") || rest[0]?.startsWith("-")) {
    console.error(usage);
    process.exit(2);
  }
  const root = rest[0] ?? join(dirname(fileURLToPath(import.meta.url)), "..", "..");
  const model = modelOf(root);
  if (mode === "--synth") {
    synth(model);
    return;
  }
  const content = gofmt(sloDefinitionsGo(model));
  const path = join(root, SLO_GO);
  const current = existsSync(path) ? readFileSync(path, "utf8") : undefined;
  if (mode === "--check") {
    if (current !== content) {
      console.error(`genslo: ${SLO_GO} differs from a fresh generation; run node scripts/spec/genslo.mjs`);
      process.exit(1);
    }
    console.log(`genslo: ${model.slos.length} SLOs and ${model.queries.length} queries match ${SLO_GO}`);
    return;
  }
  if (current === content) {
    console.log(`genslo: ${SLO_GO} was already current`);
    return;
  }
  mkdirSync(dirname(path), { recursive: true });
  writeFileSync(path, content);
  console.log(`genslo: wrote ${SLO_GO}`);
}

main(process.argv.slice(2));
