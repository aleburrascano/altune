import { readFileSync } from 'node:fs';

const out = JSON.parse(readFileSync(process.argv[2], 'utf8'));
const bad = [];
const quote = String.fromCharCode(39);

function slo(name) {
  return out.slos.find((s) => s.name === name);
}

const unanswered = new Set(['play-start-answered']);

if (out.slos.length !== 12) bad.push(`want 12 SLOs, got ${out.slos.length}`);
for (const item of out.slos) {
  if (unanswered.has(item.name)) {
    const only = item.bad.length === 1 && item.bad[0].event_type === item.good[0].event_type;
    if (!only)
      bad.push(`${item.name}: the bad journey must be the start alone, an answer that never came`);
    continue;
  }
  if (item.good.length !== item.bad.length) bad.push(`${item.name}: journeys differ in length`);
  let differing = 0;
  item.good.forEach((event, i) => {
    for (const key of new Set([
      ...Object.keys(event.payload),
      ...Object.keys(item.bad[i].payload),
    ])) {
      if (event.payload[key] !== item.bad[i].payload[key]) differing += 1;
    }
  });
  if (differing !== 1)
    bad.push(`${item.name}: ${differing} fields differ between the good and bad journey, want 1`);
  if (item.good[0].correlation_id === item.bad[0].correlation_id)
    bad.push(`${item.name}: both journeys share a correlation id`);
}

const tail = slo('play-start-tail');
const goodEnd = tail.good[1].payload;
const badEnd = tail.bad[1].payload;
if (!(goodEnd.elapsed_ms <= 5000 && goodEnd.source === 'network'))
  bad.push('play-start-tail: the good end does not meet its limit');
if (badEnd.elapsed_ms !== 5001)
  bad.push(`play-start-tail: the bad end should be one over the limit, got ${badEnd.elapsed_ms}`);
if (tail.good[0].event_type !== 'play_requested' || tail.good[1].event_type !== 'audio_audible')
  bad.push('play-start-tail: a timed journey must start with its start event');

const ready = slo('play-ready-cache');
if (ready.good[0].event_type !== 'play_requested' || ready.good[0].payload.offline !== false)
  bad.push('play-ready-cache: the start row does not hold its start-side predicate');

const quirk = slo('search-results-quirk');
if (quirk.good[0].payload.outcome !== `o${quote}k` || quirk.good[0].payload.failed !== false)
  bad.push('search-results-quirk: the good row does not hold its literals');

const few = slo('search-results-few');
const count = few.good[0].payload.count;
if (count < 1 || count > 4 || few.bad[0].payload.count !== 0)
  bad.push('search-results-few: the range is not respected');

const first = slo('search-pick-first');
const goodPick = first.good[0];
const badPick = first.bad[0];
if (first.good.length !== 1 || first.bad.length !== 1)
  bad.push('search-pick-first: a per-search journey must be the one end row');
if (goodPick.event_type !== 'pick_made' || goodPick.payload.position !== 0)
  bad.push('search-pick-first: the good row is not a pick at position 0');
if (badPick.payload.position !== 1)
  bad.push('search-pick-first: the bad row is not a pick one below the top');
if (goodPick.search_id !== goodPick.correlation_id || goodPick.search_id === badPick.search_id)
  bad.push('search-pick-first: each journey must carry its own search id');
if (slo('search-results-ok').good[0].search_id !== undefined)
  bad.push('search-results-ok: a journey that is not per search carries a search id');

if (slo('search-route-token') !== undefined) bad.push('a route SLO was synthesised');

if (bad.length > 0) {
  console.log(bad.join('\n'));
  process.exit(1);
}
