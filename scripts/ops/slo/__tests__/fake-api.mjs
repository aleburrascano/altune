import { createHash } from 'node:crypto';
import { readFileSync } from 'node:fs';
import { createServer } from 'node:http';

const [journeysPath, catalogPath] = process.argv.slice(2);
const journeys = JSON.parse(readFileSync(journeysPath, 'utf8')).slos;
const live = new Set(
  JSON.parse(readFileSync(catalogPath, 'utf8'))
    .events.filter((e) => e.status === 'live')
    .map((e) => e.name),
);
const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;
const PASSWORD = 'pw';

const catalog = JSON.parse(readFileSync(catalogPath, 'utf8')).events;
const OPEN_MARKERS = new Set(
  catalog
    .filter((e) => typeof e.session === 'string' && e.session !== 'required')
    .map((e) => e.name),
);
const OPEN_PROBE_SCREEN = 'sign_in';
const TAIL_HEX_DIGITS = 22;

function tailOf(journeyId) {
  return createHash('sha1').update(journeyId).digest('hex').slice(0, TAIL_HEX_DIGITS);
}

function tailOfCorrelation(correlation) {
  const parts = correlation.split('-');
  return `${parts[1]}${parts[2].slice(1)}${parts[3].slice(1)}${parts[4]}`;
}

const journeyOf = new Map(
  journeys.flatMap((s) =>
    [
      ['good', s.good],
      ['bad', s.bad],
    ].map(([outcome, events]) => [tailOf(events[0].correlation_id), { slo: s.name, outcome }]),
  ),
);

const endOf = new Map(
  journeys.map((s) => [s.name, { good: s.good.at(-1).event_type, bad: s.bad.at(-1).event_type }]),
);
const pending = new Set(
  journeys
    .filter((s) => s.held === true || [...s.good, ...s.bad].some((e) => !live.has(e.event_type)))
    .map((s) => s.name),
);
const hidden = new Map(journeys.map((s) => [s.name, { good: 0, total: 0 }]));
let visible = structuredClone(Object.fromEntries(hidden));
let lastRollup = 0;
const flags = {};
const received = [];
let limited = 0;

function reply(res, code, body) {
  res.writeHead(code, { 'Content-Type': 'application/json' });
  res.end(body === undefined ? undefined : JSON.stringify(body));
}

function tokenOf(req) {
  return (req.headers.authorization ?? '').replace(/^Bearer /, '');
}

function count(body) {
  const correlation = body.correlation_id ?? '';
  if (!UUID.test(correlation)) return;
  const found = journeyOf.get(tailOfCorrelation(correlation));
  if (found === undefined || endOf.get(found.slo)?.[found.outcome] !== body.type) return;
  const cell = hidden.get(found.slo);
  cell.total += 1;
  if (found.outcome === 'good') cell.good += 1;
}

const SERVER_ONLY = new Set(
  catalog
    .filter((e) => Object.keys(e.senders ?? {}).length > 0)
    .filter((e) => Object.keys(e.senders).every((name) => name === 'server'))
    .map((e) => e.name),
);

const CONDITIONAL_OPEN = new Map(
  catalog
    .filter((e) => e.session?.none_when !== undefined)
    .map((e) => [e.name, e.session.none_when]),
);

function signedOutByPayload(body) {
  const when = CONDITIONAL_OPEN.get(body.type);
  return when !== undefined && (when.values ?? []).includes(body.payload?.[when.field]);
}

function opensWithoutSession(body) {
  return (
    OPEN_MARKERS.has(body.type) ||
    signedOutByPayload(body) ||
    (body.type === 'screen_view' && body.payload?.screen === OPEN_PROBE_SCREEN)
  );
}

function checkOpen(req, body) {
  if (req.headers.authorization !== undefined) return 'an open event must carry no token';
  if (req.headers['x-altune-platform'] !== 'web') return 'platform header must be web or ios';
  if (!req.headers['x-altune-app-version']) return 'app version header is missing';
  if (!opensWithoutSession(body)) return 'this event needs a session';
  if (!UUID.test(body.event_id ?? '')) return 'event_id must be a UUID';
  if (body.correlation_id !== '' && !UUID.test(body.correlation_id ?? ''))
    return 'correlation_id must be a UUID';
  return undefined;
}

function checkSigned(req, table, body) {
  if (tokenOf(req) !== 'tok-sender@x') return 401;
  if (req.headers['x-altune-platform'] !== 'synthetic') return 'wrong platform header';
  if (!live.has(body.type) || SERVER_ONLY.has(body.type)) return 'discovery.invalid_event_type';
  if (signedOutByPayload(body)) return 'discovery.invalid_event';
  if (table === 'search_events' && !UUID.test(body.event_id ?? ''))
    return 'discovery.invalid_event';
  return undefined;
}

function rateLimited(res) {
  limited += 1;
  flags.limit = String(Number(flags.limit) - 1);
  res.writeHead(429, flags.retryafter === 'none' ? {} : { 'Retry-After': '1' });
  res.end();
}

const enforce =
  process.env.FAKE_ENFORCE === undefined ? undefined : JSON.parse(process.env.FAKE_ENFORCE);
const buckets = new Map();

function overLimit(table) {
  const limit = enforce?.limits[table];
  if (limit === undefined) return false;
  const now = Date.now();
  const bucket = buckets.get(table) ?? { tokens: limit.burst, at: now };
  bucket.tokens = Math.min(
    limit.burst,
    bucket.tokens + ((now - bucket.at) * limit.perWindow) / enforce.windowMs,
  );
  bucket.at = now;
  buckets.set(table, bucket);
  if (bucket.tokens < 1) return true;
  bucket.tokens -= 1;
  return false;
}

function record(req, res, table, body) {
  const open = table === 'open_client_events';
  if (overLimit(table)) {
    limited += 1;
    res.writeHead(429, { 'Retry-After': '1' });
    return res.end();
  }
  if (open && Number(flags.limit) > 0) return rateLimited(res);
  const refusal = open ? checkOpen(req, body) : checkSigned(req, table, body);
  if (refusal === 401) return reply(res, 401, { code: 'auth.token_invalid' });
  if (flags.refuse === '1') return reply(res, 500, { code: 'internal' });
  if (refusal !== undefined) return reply(res, 400, { code: refusal });
  received.push({
    table,
    type: body.type,
    correlation_id: body.correlation_id,
    platform: req.headers['x-altune-platform'],
    token: req.headers.authorization !== undefined,
  });
  count(body);
  return reply(res, 204);
}

const route = { name: 'route-fixture', good: 0, total: 0, status: 'ok' };

function slos() {
  const fed = Object.entries(visible).map(([name, c]) => ({
    name,
    ...c,
    status: pending.has(name)
      ? flags.pendingok === '1'
        ? 'ok'
        : 'pending-events'
      : flags.stale === name
        ? 'stale'
        : 'ok',
  }));
  return [...fed, route];
}

createServer((req, res) => {
  const url = new URL(req.url, 'http://x');
  let raw = '';
  req.on('data', (chunk) => (raw += chunk));
  req.on('end', () => {
    const body = raw === '' ? {} : JSON.parse(raw);
    if (url.pathname === '/auth/v1/token') {
      if (body.password !== PASSWORD) return reply(res, 400, { code: 'auth.invalid_credentials' });
      return reply(res, 200, { access_token: `tok-${body.email}` });
    }
    if (url.pathname === '/v1/telemetry/events') return record(req, res, 'client_events', body);
    if (url.pathname === '/v1/discovery/events') return record(req, res, 'search_events', body);
    if (url.pathname === '/v1/public/telemetry/events')
      return record(req, res, 'open_client_events', body);
    if (url.pathname === '/observe/slos') {
      if (tokenOf(req) !== 'tok-observe@x')
        return reply(res, 403, { code: 'observe.principal_required' });
      return reply(res, 200, { slos: slos(), last_rollup_ms: lastRollup });
    }
    if (url.pathname === '/__rollup') {
      visible = structuredClone(Object.fromEntries(hidden));
      lastRollup = Date.now();
      return reply(res, 204);
    }
    if (url.pathname === '/__copy') {
      const cell = hidden.get(url.searchParams.get('slo'));
      cell.total += 1;
      cell.good += 1;
      return reply(res, 204);
    }
    if (url.pathname === '/__route') {
      route.total += 5;
      route.good += 5;
      return reply(res, 204);
    }
    if (url.pathname === '/__flag') {
      flags[url.searchParams.get('key')] = url.searchParams.get('value');
      return reply(res, 204);
    }
    if (url.pathname === '/__received') return reply(res, 200, received);
    if (url.pathname === '/__limited') return reply(res, 200, { limited });
    return reply(res, 404, { code: 'not_found' });
  });
}).listen(0, '127.0.0.1', function () {
  console.log(this.address().port);
});
