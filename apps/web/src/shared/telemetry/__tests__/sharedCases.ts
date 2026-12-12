import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { fieldsOf, flagOf, listOf, numberOf, textOf, textOrNull } from '@shared/apiClient';

const CASES_DIRECTORY = `${resolve(process.cwd(), '../../spec/cases/telemetry')}/`;

export type Fields = Readonly<Record<string, unknown>>;

export function load(file: string): Fields {
  const parsed: unknown = JSON.parse(readFileSync(`${CASES_DIRECTORY}${file}`, 'utf8'));
  return fieldsOf(parsed, file);
}

const CATALOG_FILE = resolve(process.cwd(), '../../spec/events/catalog.json');

export function catalogEvents(): Fields[] {
  const parsed: unknown = JSON.parse(readFileSync(CATALOG_FILE, 'utf8'));
  const events = listOf(fieldsOf(parsed, 'catalog').events, 'catalog.events', fieldsOf);
  return events.filter((event) => !('server' in fieldsOf(event.senders, 'catalog.events.senders')));
}

export function casesOf(file: string, key: string): Fields[] {
  return listOf(load(file)[key], `${file}.${key}`, fieldsOf);
}

export function namedCases(file: string, key: string): (readonly [string, Fields])[] {
  return casesOf(file, key).map((row) => [textOf(row.name, 'name'), row] as const);
}

export function numberAt(row: Fields, key: string): number {
  return numberOf(row[key], key);
}

export function textAt(row: Fields, key: string): string {
  return textOf(row[key], key);
}

export function textOrNullAt(row: Fields, key: string): string | null {
  return textOrNull(row[key], key);
}

export function flagAt(row: Fields, key: string): boolean {
  return flagOf(row[key], key);
}

export function fieldsAt(row: Fields, key: string): Fields {
  return fieldsOf(row[key], key);
}

export function listAt(row: Fields, key: string): Fields[] {
  return listOf(row[key], key, fieldsOf);
}

export function textsAt(row: Fields, key: string): string[] {
  return listOf(row[key], key, textOf);
}

function resolveText(value: unknown, at: string): string {
  if (typeof value === 'string') return value;
  const spec = fieldsOf(value, at);
  const suffix = spec.suffix === undefined ? '' : textOf(spec.suffix, `${at}.suffix`);
  return textOf(spec.repeat, `${at}.repeat`).repeat(numberOf(spec.count, `${at}.count`)) + suffix;
}

export function resolvedAt(row: Fields, key: string): string {
  return resolveText(row[key], key);
}

export function resolveRepeats(value: unknown, at = 'value'): unknown {
  if (Array.isArray(value)) {
    return value.map((item: unknown, index) => resolveRepeats(item, `${at}[${String(index)}]`));
  }
  if (typeof value !== 'object' || value === null) return value;
  const fields = fieldsOf(value, at);
  if (fields.repeat !== undefined) return resolveText(fields, at);
  return Object.fromEntries(
    Object.entries(fields).map(([key, inner]) => [key, resolveRepeats(inner, `${at}.${key}`)]),
  );
}
