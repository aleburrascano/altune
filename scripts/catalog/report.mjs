import { NO_OWNER } from './resolve.mjs';

export function groupByFeature(problems) {
  const groups = new Map();
  for (const entry of problems)
    groups.set(entry.feature, [...(groups.get(entry.feature) ?? []), entry]);
  return groups;
}

export function lines(problems) {
  return problems.map((entry) => `features: ${entry.feature}: ${entry.kind}: ${entry.message}`);
}

export function summary(problems, features) {
  const groups = groupByFeature(problems);
  const unowned = groups.get(NO_OWNER)?.length ?? 0;
  const red = [...groups.keys()].filter((id) => features.has(id)).length;
  return `features: ${problems.length} problem(s): ${red} of ${features.size} features red, ${unowned} unowned item(s)`;
}

function kindCounts(entries) {
  const counts = new Map();
  for (const entry of entries) counts.set(entry.kind, (counts.get(entry.kind) ?? 0) + 1);
  return [...counts].map(([kind, count]) => `${kind} ${count}`).join(', ');
}

export function redList(problems, features) {
  const groups = groupByFeature(problems);
  const out = [];
  const ids = [...features.keys()].sort();
  for (const id of [...ids, NO_OWNER]) {
    const entries = groups.get(id) ?? [];
    if (entries.length === 0) {
      if (id !== NO_OWNER) out.push(`${id}: green`);
      continue;
    }
    out.push('', `${id} (${entries.length}: ${kindCounts(entries)})`);
    for (const entry of entries) out.push(`  - ${entry.kind}: ${entry.message}`);
  }
  return out.join('\n');
}

export function todo(problems, id) {
  const entries = problems.filter((entry) => entry.feature === id);
  return entries.map((entry) => `- ${entry.kind}: ${entry.message}`);
}
