#!/usr/bin/env node
import { createHash, randomUUID } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..');
const DEFAULT_JOURNEYS = join(
  ROOT,
  'apps/api/platform/monitoring/internal/adapters/persistence/testdata/slo_synth.generated.json',
);
const DEFAULT_CATALOG = join(ROOT, 'spec/events/catalog.json');
const OPEN_TABLE = 'open_client_events';
const ROUTES = {
  client_events: '/v1/telemetry/events',
  search_events: '/v1/discovery/events',
  [OPEN_TABLE]: '/v1/public/telemetry/events',
};
const PROBES = {
  client_events: { name: 'screen_view' },
  [OPEN_TABLE]: { name: 'screen_view', payload: { route: '/sign-in', screen: 'sign_in' } },
};
const PLATFORM = 'synthetic';
const OPEN_PLATFORM = 'web';
const OPEN_APP_VERSION = 'synthetic';
const RUN_HEX_DIGITS = 8;
const TAIL_HEX_DIGITS = 22;
const CHANNEL_LIMITS = {
  client_events: { perWindow: 250, burst: 250 },
  search_events: { perWindow: 250, burst: 250 },
  [OPEN_TABLE]: { perWindow: 25, burst: 15 },
};
const DEFAULT_BUDGET_WINDOW_MS = 60000;
const ATTEMPTS = 3;
const RETRYABLE = new Set([502, 503, 504]);
const TOO_MANY = 429;
const MAX_RETRY_AFTER_SECONDS = 70;
const MAX_RATE_WAITS = 6;

const usage =
  "usage: synthetic-sender.mjs plan | send <api-base-url>   plan prints which SLOs have every event live (driven), which wait on a planned event (pending) and which a live event only the server sends feeds (server, never sent); send posts one good and one bad journey per driven SLO, plus one probe event for a channel with a probe, to the tier's real event routes as the platform 'synthetic', and prints the run as JSON; the sender paces each channel to its own budget per SLO_PROOF_BUDGET_WINDOW_MS (default 60000), below the route's limit: 250 a minute on client_events and search_events, 25 a minute with a burst of 15 on open_client_events (the route allows 30 and 20); SLO_PROOF_CHANNEL_BUDGET, when set, lowers every channel's budget and burst to at most that; env SLO_PROOF_SENDER_TOKEN (send only), SLO_PROOF_JOURNEYS and SLO_PROOF_CATALOG override the generated journeys file and the event catalog; exit 0 ok, 1 an event was refused or a channel got no accepted event, 2 usage or a missing input";

function die(code, message) {
  console.error(`synthetic-sender: ${message}`);
  process.exit(code);
}

function readJson(path, what) {
  try {
    return JSON.parse(readFileSync(path, 'utf8'));
  } catch (err) {
    return die(2, `cannot read ${what} at ${path}: ${err.message}`);
  }
}

function inputs() {
  const journeys = readJson(
    process.env.SLO_PROOF_JOURNEYS ?? DEFAULT_JOURNEYS,
    'the generated journeys (run node scripts/spec/genslo.mjs)',
  );
  const catalog = readJson(process.env.SLO_PROOF_CATALOG ?? DEFAULT_CATALOG, 'the event catalog');
  const live = new Set(catalog.events.filter((e) => e.status === 'live').map((e) => e.name));
  const serverSent = new Set(
    catalog.events.filter((e) => e.status === 'live' && serverOnly(e.senders)).map((e) => e.name),
  );
  return { slos: journeys.slos, live, serverSent, catalog };
}

function serverOnly(senders) {
  const names = Object.keys(senders ?? {});
  return names.length > 0 && names.every((name) => name === 'server');
}

function split({ slos, live, serverSent }) {
  const driven = [];
  const pending = [];
  const server = [];
  for (const slo of slos) {
    const types = [...slo.good, ...slo.bad].map((e) => e.event_type);
    if (slo.held === true || !types.every((t) => live.has(t))) pending.push(slo);
    else if (types.some((t) => serverSent.has(t))) server.push(slo);
    else driven.push(slo);
  }
  return { driven, pending, server };
}

function describe(slo) {
  return { name: slo.name, tables: [...new Set(slo.good.map((e) => e.table))] };
}

function plan(data) {
  const { driven, pending, server } = split(data);
  console.log(
    JSON.stringify({
      driven: driven.map(describe),
      pending: pending.map((s) => s.name),
      server: server.map((s) => s.name),
    }),
  );
}

function correlationOf(run, journeyId) {
  const tail = createHash('sha1').update(journeyId).digest('hex').slice(0, TAIL_HEX_DIGITS);
  const head = run.toString(16).padStart(RUN_HEX_DIGITS, '0').slice(-RUN_HEX_DIGITS);
  return `${head}-${tail.slice(0, 4)}-4${tail.slice(4, 7)}-8${tail.slice(7, 10)}-${tail.slice(10)}`;
}

function requestsOf(slo, run, startMs) {
  const requests = [];
  for (const [outcome, events] of [
    ['good', slo.good],
    ['bad', slo.bad],
  ]) {
    for (const event of events) {
      const correlation = correlationOf(run, event.correlation_id);
      requests.push({
        slo: slo.name,
        outcome,
        table: event.table,
        body: {
          type: event.event_type,
          event_id: randomUUID(),
          correlation_id: correlation,
          client_occurred_at: new Date(startMs + event.offset_ms).toISOString(),
          payload: event.payload,
        },
      });
    }
  }
  return requests;
}

function probesOf(catalog, startMs) {
  return Object.entries(PROBES).map(([table, { name, payload }]) => {
    const event = catalog.events.find((e) => e.name === name && e.status === 'live');
    if (event === undefined) die(1, `the ${table} probe event ${name} is not live in the catalog`);
    return {
      slo: `probe:${name}`,
      outcome: 'probe',
      table,
      body: {
        type: name,
        event_id: randomUUID(),
        correlation_id: '',
        client_occurred_at: new Date(startMs).toISOString(),
        payload: payload ?? event.example,
      },
    };
  });
}

function headersOf(table, token) {
  if (table === OPEN_TABLE)
    return {
      'Content-Type': 'application/json',
      'X-Altune-Platform': OPEN_PLATFORM,
      'X-Altune-App-Version': OPEN_APP_VERSION,
    };
  return {
    'Content-Type': 'application/json',
    Authorization: `Bearer ${token}`,
    'X-Altune-Platform': PLATFORM,
  };
}

function pause(seconds) {
  return new Promise((resolve) => setTimeout(resolve, seconds * 1000));
}

function positiveInteger(name, fallback) {
  const raw = process.env[name];
  if (raw === undefined || raw === '') return fallback;
  if (!/^[1-9][0-9]*$/.test(raw)) die(2, `${name} must be a positive whole number, got '${raw}'`);
  return Number(raw);
}

function pacerOf(tables) {
  const override = positiveInteger('SLO_PROOF_CHANNEL_BUDGET', undefined);
  const windowMs = positiveInteger('SLO_PROOF_BUDGET_WINDOW_MS', DEFAULT_BUDGET_WINDOW_MS);
  const capped = (value) => Math.min(value, override ?? value);
  const limitOf = (table) => ({
    perWindow: capped(CHANNEL_LIMITS[table].perWindow),
    burst: capped(CHANNEL_LIMITS[table].burst),
  });
  const buckets = Object.fromEntries(
    tables.map((t) => [t, { tokens: limitOf(t).burst, at: Date.now() }]),
  );
  return async function take(table) {
    const bucket = buckets[table];
    const { perWindow, burst } = limitOf(table);
    const refill = () => {
      const now = Date.now();
      bucket.tokens = Math.min(burst, bucket.tokens + ((now - bucket.at) * perWindow) / windowMs);
      bucket.at = now;
    };
    refill();
    while (bucket.tokens < 1) {
      await pause(((1 - bucket.tokens) * windowMs) / perWindow / 1000);
      refill();
    }
    bucket.tokens -= 1;
  };
}

function retryAfterSeconds(res) {
  const seconds = Number(res.headers.get('Retry-After'));
  return Number.isFinite(seconds) && seconds > 0 ? Math.min(seconds, MAX_RETRY_AFTER_SECONDS) : 1;
}

async function post(base, token, request) {
  let last = '';
  let waits = 0;
  let attempt = 0;
  while (attempt < ATTEMPTS) {
    attempt += 1;
    try {
      const res = await fetch(`${base}${ROUTES[request.table]}`, {
        method: 'POST',
        headers: headersOf(request.table, token),
        body: JSON.stringify(request.body),
        signal: AbortSignal.timeout(20000),
      });
      if (res.status === 204) return;
      last = `HTTP ${res.status} ${(await res.text()).slice(0, 200)}`;
      if (res.status === TOO_MANY && waits < MAX_RATE_WAITS) {
        waits += 1;
        attempt -= 1;
        await pause(retryAfterSeconds(res));
        continue;
      }
      if (!RETRYABLE.has(res.status)) break;
    } catch (err) {
      last = `network error ${err.message}`;
    }
  }
  die(
    1,
    `${request.table} refused ${request.body.type} (${request.slo}, ${request.outcome}): ${last}`,
  );
}

async function send(base, data) {
  const token = process.env.SLO_PROOF_SENDER_TOKEN;
  if (!token) die(2, 'SLO_PROOF_SENDER_TOKEN is not set');
  const { driven } = split(data);
  const run = Math.floor(Date.now() / 1000);
  const startMs = Date.now();
  const requests = [
    ...driven.flatMap((slo) => requestsOf(slo, run, startMs)),
    ...probesOf(data.catalog, startMs),
  ];
  const perChannel = Object.fromEntries(
    Object.keys(ROUTES).map((t) => [t, requests.filter((r) => r.table === t).length]),
  );
  for (const [table, count] of Object.entries(perChannel)) {
    if (count === 0) die(1, `no event for ${table} would be sent, so that channel is not covered`);
  }
  const take = pacerOf(Object.keys(ROUTES));
  for (const request of requests) {
    await take(request.table);
    await post(base, token, request);
  }
  console.log(
    JSON.stringify({ run, sent_at_ms: startMs, driven: driven.map(describe), sent: perChannel }),
  );
}

async function main(args) {
  const [mode, base, ...rest] = args;
  if (
    rest.length > 0 ||
    (mode === 'plan' && base !== undefined) ||
    (mode === 'send' && !/^https?:\/\/[^/]+$/.test(base ?? '')) ||
    !['plan', 'send'].includes(mode)
  )
    die(2, usage);
  const data = inputs();
  if (mode === 'plan') plan(data);
  else await send(base, data);
}

await main(process.argv.slice(2));
