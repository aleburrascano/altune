import type { Session } from '@supabase/supabase-js';
import { parseTrackKey, type TrackId, type TrackKey } from '@shared/catalog';

export function rawSession(raw: object): Session {
  const session: Session = JSON.parse(JSON.stringify(raw));
  return session;
}

export function rawUser(raw: object): Session['user'] {
  const user: Session['user'] = JSON.parse(JSON.stringify(raw));
  return user;
}

export function fakeOf<T extends object>(double: object): T {
  return new Proxy(Object.create(null), {
    get: (_target, key) => Reflect.get(double, key),
    set: (_target, key, value) => Reflect.set(double, key, value),
    has: (_target, key) => Reflect.has(double, key),
    deleteProperty: (_target, key) => Reflect.deleteProperty(double, key),
    ownKeys: () => Reflect.ownKeys(double),
    getOwnPropertyDescriptor: (_target, key) => {
      const descriptor = Reflect.getOwnPropertyDescriptor(double, key);
      return descriptor === undefined ? undefined : { ...descriptor, configurable: true };
    },
  });
}

export function mockOf(fn: unknown): jest.Mock {
  if (jest.isMockFunction(fn)) return fn;
  throw new Error('expected a jest mock function');
}

type RecordedHttpRequest = {
  method: string;
  path: string;
  query: string;
  headers: Record<string, string>;
  body: string;
  signal: AbortSignal;
};

export function recordedRequests<T = RecordedHttpRequest>(): T[] {
  const requests: T[] = require('./doubles/fetch.js').__http.requests;
  return requests;
}

export function requestWhere<T = RecordedHttpRequest>(matches: (request: T) => boolean): T {
  return presentOrFail(recordedRequests<T>().find(matches));
}

export function lastRequest<T = RecordedHttpRequest>(): T {
  const request: T = require('./doubles/fetch.js').__http.last();
  return request;
}

export function heldAnswer(route: string, reply: object): () => void {
  const answer: () => void = require('./doubles/fetch.js').__http.hold(route, reply);
  return answer;
}

export function presentOrFail<T>(value: T | null | undefined): T {
  if (value === null || value === undefined) throw new Error('expected a value, got none');
  return value;
}

export function trackKeyOf(raw: string): TrackKey {
  const key = parseTrackKey(raw);
  if (key === null) throw new Error(`not a track key: ${raw}`);
  return key;
}

export function partialOf<T>(raw: unknown): T {
  const holder: { raw: any } = { raw };
  const value: T = holder.raw;
  return value;
}

export function parseJson<T>(text: string): T {
  const value: T = JSON.parse(text);
  return value;
}

export function installFetch(impl: (url: string, init?: RequestInit) => Promise<Response>): void {
  Reflect.set(globalThis, 'fetch', impl);
}

export function fieldOf(value: unknown, name: string): unknown {
  return typeof value === 'object' && value !== null ? Reflect.get(value, name) : undefined;
}

export type PushedHref = { pathname: string; params: { handoff: string; where?: string } };

export function pushedHref(push: jest.Mock, call = 0): PushedHref {
  const href: unknown = push.mock.calls[call]?.[0];
  const params = fieldOf(href, 'params');
  const pathname = fieldOf(href, 'pathname');
  const handoff = fieldOf(params, 'handoff');
  const where = fieldOf(params, 'where');
  if (typeof pathname !== 'string' || typeof handoff !== 'string') {
    throw new Error(`push call ${call} was not a detail href`);
  }
  return typeof where === 'string'
    ? { pathname, params: { handoff, where } }
    : { pathname, params: { handoff } };
}

export function callArg(mock: jest.Mock, call: number, arg: number): unknown {
  const args: unknown = mock.mock.calls[call];
  const found: unknown = Array.isArray(args) ? args[arg] : undefined;
  return found;
}

export function mockMember(host: unknown, name: string): jest.Mock {
  return mockOf(fieldOf(host, name));
}

export function mocksOf(host: object, names: readonly string[]): Record<string, jest.Mock> {
  return Object.fromEntries(names.map((name) => [name, mockOf(Reflect.get(host, name))]));
}

export function instanceOrFail<T>(value: unknown, type: abstract new (...args: never[]) => T): T {
  if (value instanceof type) return value;
  throw new Error(`expected an instance of ${type.name}`);
}

export function unvalidatedTrackId(raw: string): TrackId {
  const unchecked: TrackId = JSON.parse(JSON.stringify(raw));
  return unchecked;
}

export function setGlobal(name: string, value: unknown): void {
  Reflect.set(globalThis, name, value);
}

export function readGlobal(name: string): unknown {
  return Reflect.get(globalThis, name);
}
