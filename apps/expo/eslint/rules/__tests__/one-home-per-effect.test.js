const { RuleTester } = require('eslint');
const { describe, it } = require('node:test');
const tsParser = require('@typescript-eslint/parser');
const rule = require('../one-home-per-effect');

RuleTester.describe = describe;
RuleTester.it = it;
RuleTester.itOnly = it.only;

const ruleTester = new RuleTester({ languageOptions: { parser: tsParser } });

const HOMES = {
  clock: ['src/shared/timing/core/wallClock.ts'],
  http: ['src/shared/apiClient/adapters/http.ts'],
  console: ['src/shared/log/shell/log.ts'],
  secureStore: ['src/shared/auth/adapters/storage/authStorage.ts'],
  webStorage: ['src/shared/files/adapters/storage/browserStorage.ts'],
  asyncStorage: [],
};
const elsewhere = 'apps/expo/src/features/library/view/Screen.tsx';
const inHome = (effect) => ({
  filename: `apps/expo/${HOMES[effect][0]}`,
  options: [{ homes: HOMES }],
});
const outside = { filename: elsewhere, options: [{ homes: HOMES }] };

const clock = [{ messageId: 'clock' }];
const http = [{ messageId: 'http' }];
const consoleUse = [{ messageId: 'console' }];
const secureStore = [{ messageId: 'secureStore' }];
const webStorage = [{ messageId: 'webStorage' }];
const asyncStorage = [{ messageId: 'asyncStorage' }];

ruleTester.run('one-home-per-effect', rule, {
  valid: [
    { code: 'const at = wallNow();', ...outside },
    { code: 'const d = new Date(1000);', ...outside },
    { code: 'const d = new Date(value);', ...outside },
    { code: 'const Date = { now: () => 1 }; Date.now();', ...outside },
    { code: 'const client = { fetch: () => 1 }; client.fetch();', ...outside },
    { code: 'function run(fetch) { return fetch("/x"); }', ...outside },
    { code: 'const t = performance.now();', ...outside },
    { code: 'const at = Date.now();', ...inHome('clock') },
    { code: 'const d = new Date();', ...inHome('clock') },
    { code: 'const at = globalThis.Date.now();', ...inHome('clock') },
    { code: 'await fetch("/x");', ...inHome('http') },
    { code: 'const f = window.fetch;', ...inHome('http') },
    { code: 'const r = new XMLHttpRequest();', ...inHome('http') },
    { code: 'const s = new globalThis.EventSource(u);', ...inHome('http') },
    { code: 'const s = new self.WebSocket(u);', ...inHome('http') },
    { code: 'function open(): XMLHttpRequest { return make(); }', ...outside },
    { code: 'type Open = () => WebSocket;', ...outside },
    { code: 'let es: EventSource | null = null;', ...outside },
    { code: 'interface P extends EventSource {}', ...outside },
    { code: 'class C implements EventTarget {}', ...outside },
    { code: 'interface P extends globalThis.EventSource {}', ...outside },
    { code: 'class C implements globalThis.window.WebSocket {}', ...outside },
    { code: 'const WebSocket = makeSocket(); new WebSocket(u);', ...outside },
    { code: 'function f(EventSource) { return new EventSource(u); }', ...outside },
    { code: 'const o = { WebSocket: 1 }; o.WebSocket;', ...outside },
    { code: 'const sink = console;', ...outside },
    { code: 'function f(sink = console) { return sink; }', ...outside },
    { code: 'console.warn("x");', ...inHome('console') },
    {
      code: 'console.warn("x");',
      filename: `/repo/apps/expo/${HOMES.console[0]}`,
      options: [{ homes: HOMES }],
    },
    { code: 'const local = { localStorageKey: 1 };', ...outside },
    { code: 'const o = { localStorage: 1 }; void o.localStorage;', ...outside },
    { code: 'function f(localStorage) { return localStorage.getItem("k"); }', ...outside },
    { code: 'const store = createAuthStorage();', ...outside },
    { code: 'import * as SecureStore from "expo-secure-store";', ...inHome('secureStore') },
    { code: 'localStorage.clear();', ...inHome('webStorage') },
    { code: 'const x = window.localStorage;', ...inHome('webStorage') },
    { code: 'import { x } from "expo-secure-store-like";', ...outside },
    { code: 'import type { SecureStoreOptions } from "expo-secure-store";', ...outside },
    { code: 'export type { SecureStoreOptions } from "expo-secure-store";', ...outside },
    { code: 'const { log } = logger;', ...outside },
    { code: 'type Config = { fetch: (x: number) => Promise<number> };', ...outside },
    { code: 'interface Port { fetch(x: number): number; }', ...outside },
    { code: 'type Args = Parameters<typeof fetch>[0];', ...outside },
    { code: 'import { fetch as f2 } from "./api";', ...outside },
    { code: 'export { fetch } from "./api";', ...outside },
    { code: 'export { fetch as get } from "./api";', ...outside },
    {
      code: 'abstract class Port { abstract fetch(): void; abstract localStorage: number; }',
      ...outside,
    },
    { code: 'enum Verb { fetch, localStorage }', ...outside },
    { code: 'import { type SecureStoreOptions } from "expo-secure-store";', ...outside },
    { code: 'const { a, ...rest } = globalThis;', ...outside },
    { code: 'function g({ fetch }) { return fetch; }', ...outside },
    { code: '(() => 1)(); (0, run)();', ...outside },
    { code: 'const x = 1; export { x as fetch };', ...outside },
    { code: 'const localStorage = 1; export { localStorage };', ...outside },
  ],
  invalid: [
    { code: 'const at = Date.now();', ...outside, errors: clock },
    { code: 'const at = new Date();', ...outside, errors: clock },
    { code: 'const stamp = new Date().toISOString();', ...outside, errors: clock },
    { code: 'const read = { now: Date.now };', ...outside, errors: clock },
    { code: 'function f(now = Date.now()) { return now; }', ...outside, errors: clock },
    { code: 'const at = globalThis.Date.now();', ...outside, errors: clock },
    { code: 'const at = new globalThis.Date();', ...outside, errors: clock },
    { code: 'await fetch("/x");', ...outside, errors: http },
    { code: 'const send = () => fetch(url, init);', ...outside, errors: http },
    { code: 'await globalThis.fetch("/x");', ...outside, errors: http },
    { code: 'await window.fetch("/x");', ...outside, errors: http },
    { code: 'const f = self.fetch;', ...outside, errors: http },
    { code: 'await window["fetch"]("/x");', ...outside, errors: http },
    { code: 'await window[`fetch`]("/x");', ...outside, errors: http },
    { code: 'const f = fetch;', ...outside, errors: http },
    { code: 'const { fetch: f } = globalThis;', ...outside, errors: http },
    { code: 'console.log("x");', ...outside, errors: consoleUse },
    { code: 'console.error("x", err);', ...outside, errors: consoleUse },
    { code: 'globalThis.console.warn("x");', ...outside, errors: consoleUse },
    { code: 'const { log } = console;', ...outside, errors: consoleUse },
    {
      code: 'console.log("x");',
      filename: 'apps/expo/src/x/log.ts',
      options: [{ homes: HOMES }],
      errors: consoleUse,
    },
    { code: 'import * as SecureStore from "expo-secure-store";', ...outside, errors: secureStore },
    {
      code: 'import type { X } from "x"; import * as S from "expo-secure-store";',
      ...outside,
      errors: secureStore,
    },
    { code: 'const SecureStore = require("expo-secure-store");', ...outside, errors: secureStore },
    { code: 'export * from "expo-secure-store";', ...outside, errors: secureStore },
    { code: 'export { getItemAsync } from "expo-secure-store";', ...outside, errors: secureStore },
    {
      code: 'const SecureStore = await import("expo-secure-store");',
      ...outside,
      errors: secureStore,
    },
    {
      code: 'import AsyncStorage from "@react-native-async-storage/async-storage";',
      ...outside,
      errors: asyncStorage,
    },
    { code: 'localStorage.getItem("k");', ...outside, errors: webStorage },
    { code: 'sessionStorage.clear();', ...outside, errors: webStorage },
    { code: 'const x = window.localStorage.getItem("k");', ...outside, errors: webStorage },
    { code: 'const x = globalThis.sessionStorage;', ...outside, errors: webStorage },
    { code: 'const { localStorage } = window;', ...outside, errors: webStorage },
    { code: 'localStorage.getItem("k");', filename: 'src/a.web.ts', errors: webStorage },
    { code: 'const x = window.localStorage;', ...inHome('clock'), errors: webStorage },
    { code: 'const x = window.localStorage;', ...inHome('secureStore'), errors: webStorage },
    { code: 'Date();', ...outside, errors: clock },
    { code: 'Date(5);', ...outside, errors: clock },
    { code: 'export { fetch };', ...outside, errors: http },
    { code: 'export { localStorage as store };', ...outside, errors: webStorage },
    { code: 'await globalThis.window.fetch("u");', ...outside, errors: http },
    { code: '({ fetch: f } = globalThis);', ...outside, errors: http },
    { code: 'function g({ fetch } = globalThis) { return 1; }', ...outside, errors: http },
    { code: 'const r = new XMLHttpRequest();', ...outside, errors: http },
    { code: 'const r = new globalThis.XMLHttpRequest();', ...outside, errors: http },
    { code: 'const r = new window.XMLHttpRequest();', ...outside, errors: http },
    { code: 'const r = new self["XMLHttpRequest"]();', ...outside, errors: http },
    { code: 'const s = new EventSource(url);', ...outside, errors: http },
    { code: 'const s = new globalThis.EventSource(url);', ...outside, errors: http },
    { code: 'const s = new window.EventSource(url);', ...outside, errors: http },
    { code: 'const s = new WebSocket(url);', ...outside, errors: http },
    { code: 'const s = new globalThis.WebSocket(url);', ...outside, errors: http },
    { code: 'const s = new self.WebSocket(url);', ...outside, errors: http },
    { code: 'const Open = WebSocket;', ...outside, errors: http },
    { code: 'const { WebSocket: Socket } = globalThis;', ...outside, errors: http },
    { code: 'class Socket extends WebSocket {}', ...outside, errors: http },
    { code: 'export { XMLHttpRequest };', ...outside, errors: http },
  ],
});
