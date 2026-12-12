#!/usr/bin/env node
import { execFileSync } from 'node:child_process';
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { CatalogError, readEventCatalog } from './events.mjs';
import { SLO_GO, sloDefinitionsGo } from './sloGo.mjs';
import { buildSloModel } from './sloModel.mjs';
import { readSloSpecs, SloSpecError } from './sloSpec.mjs';
import { synthModel } from './sloSynth.mjs';

const SYNTH_JSON =
  'apps/api/platform/monitoring/internal/adapters/persistence/testdata/slo_synth.generated.json';

const usage =
  'usage: genslo.mjs [--check | --synth] [root]   writes the SLO definitions Go file and the synthetic journeys JSON from spec/slo and the event catalog; --check writes nothing and fails when either file differs from a fresh generation; --synth prints, as JSON, one good and one bad journey per SLO; exit 0 ok, 1 an SLO does not resolve against the catalog or the file is stale, 2 usage or a missing tool';

function gofmt(source) {
  try {
    return execFileSync('gofmt', [], { input: source, encoding: 'utf8' });
  } catch (err) {
    if (err.code === 'ENOENT') {
      console.error(
        'genslo: gofmt is not installed, so the Go file cannot be generated or checked',
      );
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
    console.error(
      `genslo: ${err.problems.length} problem(s), so nothing was generated:\n${err.message}`,
    );
    process.exit(1);
  }
}

function synthJson(model) {
  const result = synthModel(model);
  if (result.problems.length > 0) {
    console.error(
      `genslo: ${result.problems.length} SLO(s) cannot be synthesised:\n${result.problems.join('\n')}`,
    );
    process.exit(1);
  }
  return `${JSON.stringify({ slos: result.slos }, null, 2)}\n`;
}

function currentOf(root, path) {
  const full = join(root, path);
  return existsSync(full) ? readFileSync(full, 'utf8') : undefined;
}

function check(root, model, outputs) {
  const stale = outputs.filter((o) => currentOf(root, o.path) !== o.content);
  for (const o of stale)
    console.error(
      `genslo: ${o.path} differs from a fresh generation; run node scripts/spec/genslo.mjs`,
    );
  if (stale.length > 0) process.exit(1);
  console.log(
    `genslo: ${model.slos.length} SLOs and ${model.queries.length} queries match ${outputs.map((o) => o.path).join(' and ')}`,
  );
}

function write(root, outputs) {
  for (const o of outputs) {
    if (currentOf(root, o.path) === o.content) {
      console.log(`genslo: ${o.path} was already current`);
      continue;
    }
    mkdirSync(dirname(join(root, o.path)), { recursive: true });
    writeFileSync(join(root, o.path), o.content);
    console.log(`genslo: wrote ${o.path}`);
  }
}

function main(args) {
  const mode = args[0]?.startsWith('--') ? args[0] : undefined;
  const rest = mode === undefined ? args : args.slice(1);
  if (
    rest.length > 1 ||
    (mode !== undefined && mode !== '--check' && mode !== '--synth') ||
    rest[0]?.startsWith('-')
  ) {
    console.error(usage);
    process.exit(2);
  }
  const root = rest[0] ?? join(dirname(fileURLToPath(import.meta.url)), '..', '..');
  const model = modelOf(root);
  const journeys = synthJson(model);
  if (mode === '--synth') {
    process.stdout.write(journeys);
    return;
  }
  const outputs = [
    { path: SLO_GO, content: gofmt(sloDefinitionsGo(model)) },
    { path: SYNTH_JSON, content: journeys },
  ];
  if (mode === '--check') check(root, model, outputs);
  else write(root, outputs);
}

main(process.argv.slice(2));
