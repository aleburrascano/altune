import { ContractError } from '@shared/failure';

export type Fields = Readonly<Record<string, unknown>>;

export type ParseItem<T> = (item: unknown, at: string) => T;

function isFields(value: unknown): value is Fields {
  return typeof value === 'object' && value !== null && !Array.isArray(value);
}

function wrong(at: string, expected: string): ContractError {
  return new ContractError(at, `expected ${expected}`);
}

export function fieldsOf(value: unknown, at: string): Fields {
  if (!isFields(value)) throw wrong(at, 'an object');
  return value;
}

export function textOf(value: unknown, at: string): string {
  if (typeof value !== 'string') throw wrong(at, 'a string');
  return value;
}

export function numberOf(value: unknown, at: string): number {
  if (typeof value !== 'number' || !Number.isFinite(value)) throw wrong(at, 'a number');
  return value;
}

export function flagOf(value: unknown, at: string): boolean {
  if (typeof value !== 'boolean') throw wrong(at, 'a boolean');
  return value;
}

export function textOrNull(value: unknown, at: string): string | null {
  return value === undefined || value === null ? null : textOf(value, at);
}

export function numberOrNull(value: unknown, at: string): number | null {
  return value === undefined || value === null ? null : numberOf(value, at);
}

export function flagOrNull(value: unknown, at: string): boolean | null {
  return value === undefined || value === null ? null : flagOf(value, at);
}

export function listOf<T>(value: unknown, at: string, parse: ParseItem<T>): T[] {
  if (!Array.isArray(value)) throw wrong(at, 'a list');
  const items: readonly unknown[] = value;
  return items.map((item, index) => parse(item, `${at}[${String(index)}]`));
}

const NO_ITEMS: readonly never[] = [];

export function listOrNone<T>(value: unknown, at: string, parse: ParseItem<T>): readonly T[] {
  return value === undefined || value === null ? NO_ITEMS : listOf(value, at, parse);
}

export function oneOf<T extends string>(value: unknown, allowed: readonly T[], fallback: T): T {
  return allowed.find((candidate) => candidate === value) ?? fallback;
}
