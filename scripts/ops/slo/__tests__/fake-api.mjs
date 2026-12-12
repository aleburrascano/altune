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

const endOf = new Map(
  journeys.map((s) => [s.name, { good: s.good.at(-1).event_type, bad: s.bad.at(-1).event_type }]),
);
const pending = new Set(
  journeys
    .filter((s) => [...s.good, ...s.bad].some((e) => !live.has(e.event_type)))
    .map((s) => s.name),
);
const hidden = new Map(journeys.map((s) => [s.name, { good: 0, total: 0 }]));
let visible = structuredClone(Object.fromEntries(hidden));
let lastRollup = 0;
const flags = {};
const received = [];

function reply(res, code, body) {
  res.writeHead(code, { 'Content-Type': 'application/json' });
  res.end(body === undefined ? undefined : JSON.stringify(body));
}

function tokenOf(req) {
  return (req.headers.authorization ?? '').replace(/^Bearer /, '');
}

function count(body) {
  const m = /^p\d+-(.+)-(good|bad)$/.exec(body.correlation_id ?? '');
  if (m === null || endOf.get(m[1])?.[m[2]] !== body.type) return;
  const cell = hidden.get(m[1]);
  cell.total += 1;
  if (m[2] === 'good') cell.good += 1;
}

function record(req, res, table, body) {
  if (tokenOf(req) !== 'tok-sender@x') return reply(res, 401, { code: 'auth.token_invalid' });
  if (flags.refuse === '1') return reply(res, 500, { code: 'internal' });
  if (req.headers['x-altune-platform'] !== 'synthetic')
    return reply(res, 400, { code: 'wrong platform header' });
  if (!live.has(body.type)) return reply(res, 400, { code: 'discovery.invalid_event_type' });
  if (table === 'search_events' && !UUID.test(body.event_id ?? ''))
    return reply(res, 400, { code: 'discovery.invalid_event' });
  received.push({ table, type: body.type, correlation_id: body.correlation_id });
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
    return reply(res, 404, { code: 'not_found' });
  });
}).listen(0, '127.0.0.1', function () {
  console.log(this.address().port);
});
