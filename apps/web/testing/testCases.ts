import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import type { Fields } from '@shared/apiClient';
import { fieldsOf, listOf, textOf } from '@shared/apiClient';

export function loadCases(folder: string, file: string): Fields {
  const path = resolve(process.cwd(), '../../spec/cases', folder, file);
  const parsed: unknown = JSON.parse(readFileSync(path, 'utf8'));
  return fieldsOf(parsed, file);
}

export function namedRows(cases: Fields, key: string): (readonly [string, Fields])[] {
  return listOf(cases[key], key, fieldsOf).map((row) => [textOf(row.name, 'name'), row] as const);
}
