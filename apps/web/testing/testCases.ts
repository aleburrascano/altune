import { existsSync, readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import type { Fields } from '@shared/apiClient';
import { fieldsOf, listOf, textOf } from '@shared/apiClient';

const CASES_DIR = 'spec/cases';

function casesRoot(from: string): string {
  const here = resolve(from, CASES_DIR);
  if (existsSync(here)) return here;
  const parent = dirname(from);
  if (parent === from) throw new Error(`no ${CASES_DIR} folder above ${process.cwd()}`);
  return casesRoot(parent);
}

export function loadCases(folder: string, file: string): Fields {
  const path = resolve(casesRoot(process.cwd()), folder, file);
  const parsed: unknown = JSON.parse(readFileSync(path, 'utf8'));
  return fieldsOf(parsed, file);
}

export function namedRows(cases: Fields, key: string): (readonly [string, Fields])[] {
  return listOf(cases[key], key, fieldsOf).map((row) => [textOf(row.name, 'name'), row] as const);
}
