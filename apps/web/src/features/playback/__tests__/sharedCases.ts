import { readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { fieldsOf, listOf, numberOf, textOf } from '@shared/apiClient';

const PLAYBACK_DIRECTORY = `${resolve(process.cwd(), '../../packages/test-cases/playback')}/`;
const CASES_DIRECTORY = `${PLAYBACK_DIRECTORY}extras/`;

export type CaseRow = Readonly<Record<string, unknown>>;

export function load(file: string): CaseRow {
  const parsed: unknown = JSON.parse(readFileSync(`${CASES_DIRECTORY}${file}`, 'utf8'));
  return fieldsOf(parsed, file);
}

export function loadPlayback(file: string): CaseRow {
  const parsed: unknown = JSON.parse(readFileSync(`${PLAYBACK_DIRECTORY}${file}`, 'utf8'));
  return fieldsOf(parsed, file);
}

export function namedPlaybackRows(file: string, key: string): (readonly [string, CaseRow])[] {
  return listOf(loadPlayback(file)[key], `${file}.${key}`, fieldsOf).map(
    (row) => [textOf(row['name'], 'name'), row] as const,
  );
}

export function numbers(value: unknown, at: string): number[] {
  return listOf(value, at, numberOf);
}

export function namedRows(file: string, key: string): (readonly [string, CaseRow])[] {
  return listOf(load(file)[key], `${file}.${key}`, fieldsOf).map(
    (row) => [textOf(row['name'], 'name'), row] as const,
  );
}
