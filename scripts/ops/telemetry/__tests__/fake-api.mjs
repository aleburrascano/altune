import { createServer } from 'node:http';

const PASSWORD = 'pw';
const PLATFORMS = ['web', 'ios', 'synthetic', 'server', 'other'];
const CHANNELS = ['client_events', 'search_events', 'open_client_events'];
const REASONS = ['invalid', 'unauthorized', 'too_large', 'rate_limited', 'unavailable', 'rejected'];

const flags = {};
const seen = [];

const events = {
  web: { client_events: [12, 5], search_events: [4, 2], open_client_events: [3, 1] },
  ios: { client_events: [9, 4], search_events: [2, 1], open_client_events: [0, 0] },
  synthetic: { client_events: [20, 8], search_events: [6, 3], open_client_events: [0, 0] },
  server: { client_events: [6, 6], search_events: [0, 0], open_client_events: [0, 0] },
  other: { client_events: [0, 0], search_events: [0, 0], open_client_events: [0, 0] },
};
const refused = {
  web: { invalid: 2, rate_limited: 7 },
  ios: { unauthorized: 1 },
  synthetic: {},
  server: {},
  other: { invalid: 3 },
};

function reply(res, code, body) {
  res.writeHead(code, { 'Content-Type': 'application/json' });
  res.end(body === undefined ? undefined : JSON.stringify(body));
}

function coverage(windowHours) {
  return {
    window_hours: windowHours,
    since: '2026-12-11T10:00:00Z',
    until: '2026-12-12T10:00:00Z',
    query_ms: 17,
    platforms: PLATFORMS.map((platform) => {
      const channels = CHANNELS.map((channel) => ({
        channel,
        events: events[platform][channel][0],
        event_types: events[platform][channel][1],
      }));
      const refusals = Object.fromEntries(
        REASONS.map((reason) => [reason, refused[platform][reason] ?? 0]),
      );
      return {
        platform,
        channels,
        events_total: channels.reduce((sum, c) => sum + c.events, 0),
        refusals_total: Object.values(refusals).reduce((sum, n) => sum + n, 0),
        refusals,
      };
    }),
  };
}

createServer((req, res) => {
  const url = new URL(req.url, 'http://x');
  let raw = '';
  req.on('data', (chunk) => (raw += chunk));
  req.on('end', () => {
    seen.push(`${req.method} ${url.pathname}`);
    if (url.pathname === '/auth/v1/token') {
      const body = JSON.parse(raw);
      if (body.password !== PASSWORD) return reply(res, 400, { code: 'auth.invalid_credentials' });
      return reply(res, 200, { access_token: `tok-${body.email}` });
    }
    if (url.pathname === '/observe/telemetry/coverage') {
      if (req.method !== 'GET') return reply(res, 405, { code: 'method_not_allowed' });
      if ((req.headers.authorization ?? '') !== 'Bearer tok-observe@x')
        return reply(res, 403, { code: 'observe.principal_required' });
      if (flags.status) return reply(res, Number(flags.status), { code: 'internal' });
      if (flags.shape === 'broken') return reply(res, 200, { platforms: [] });
      return reply(res, 200, coverage(Number(url.searchParams.get('window_hours'))));
    }
    if (url.pathname === '/__flag') {
      flags[url.searchParams.get('key')] = url.searchParams.get('value');
      return reply(res, 204);
    }
    if (url.pathname === '/__seen') return reply(res, 200, seen);
    return reply(res, 404, { code: 'not_found' });
  });
}).listen(0, '127.0.0.1', function () {
  console.log(this.address().port);
});
