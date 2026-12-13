import { readdirSync, readFileSync } from 'node:fs';
import { join } from 'node:path';

export const FEATURES = 'spec/features';
export const OVERSEER = 'apps/api/overseer';
const APP_CLIENTS = ['web', 'ios'];
const LEGACY_CALLER = 'expo';

function readFeatures(root) {
  const dir = join(root, FEATURES);
  return readdirSync(dir)
    .filter((name) => name.endsWith('.json'))
    .sort()
    .map((name) => {
      try {
        return {
          id: name.replace(/\.json$/, ''),
          ...JSON.parse(readFileSync(join(dir, name), 'utf8')),
        };
      } catch (error) {
        throw new Error(`${FEATURES}/${name} is not valid JSON: ${error.message}`);
      }
    });
}

function ownsOverseer(feature) {
  return (feature.code?.server ?? []).some(
    (dir) => dir === OVERSEER || dir.startsWith(`${OVERSEER}/`),
  );
}

export function routeConsumers(root) {
  const consumers = new Map();
  for (const feature of readFeatures(root)) {
    for (const route of feature.routes ?? []) {
      const clients = consumers.get(route.id) ?? new Set();
      const legacy = (route.callers ?? []).includes(LEGACY_CALLER);
      for (const client of APP_CLIENTS) {
        const present = (feature.code?.[client] ?? []).length > 0;
        const excused = client in (feature.absent ?? {}) || client in (route.absent ?? {});
        if (present && !excused && !legacy) clients.add(client);
      }
      if (ownsOverseer(feature)) clients.add('overseer');
      consumers.set(route.id, clients);
    }
  }
  return consumers;
}

export function fieldConsumers(fields, routes, byRoute) {
  const bySchema = new Map();
  for (const [route, schemas] of routes) {
    for (const schema of schemas) {
      if (!bySchema.has(schema)) bySchema.set(schema, new Set());
      for (const client of byRoute.get(route) ?? []) bySchema.get(schema).add(client);
    }
  }
  const result = new Map();
  for (const [key, { schema }] of fields) result.set(key, bySchema.get(schema) ?? new Set());
  return result;
}
